package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"cribbage-v3/backend/models"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type contextKey string

const userContextKey contextKey = "authenticatedUser"

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUsernameTaken      = errors.New("username already exists")
	ErrUnauthorized       = errors.New("unauthorized")
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Register(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if err := ValidateUsername(username); err != nil {
		return err
	}
	if err := ValidatePassword(password); err != nil {
		return err
	}

	var exists bool
	row := s.db.QueryRowContext(
		ctx,
		"SELECT EXISTS (SELECT 1 FROM users WHERE username = $1)",
		username,
	)
	err := row.Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return ErrUsernameTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(
		ctx,
		"INSERT INTO users (id, username, password_hash) VALUES ($1, $2, $3)",
		uuid.NewString(),
		username,
		string(hash),
	)
	if isUniqueViolation(err) {
		return ErrUsernameTaken
	}
	return err
}

func (s *Store) Login(ctx context.Context, username, password string) (models.AuthResponse, error) {
	username = strings.TrimSpace(username)
	row := s.db.QueryRowContext(
		ctx,
		"SELECT id, username, password_hash, created_at FROM users WHERE username = $1",
		username,
	)
	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.AuthResponse{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return models.AuthResponse{}, ErrInvalidCredentials
	}

	token, err := generateSessionToken()
	if err != nil {
		return models.AuthResponse{}, err
	}
	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	_, err = s.db.ExecContext(
		ctx,
		"INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)",
		token,
		user.ID,
		expiresAt,
	)
	if err != nil {
		return models.AuthResponse{}, err
	}

	return models.AuthResponse{
		Success:  true,
		Token:    token,
		Username: user.Username,
	}, nil
}

func (s *Store) AuthenticateRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			log.Printf("[AuthenticateRequest] Started")
			// find authorization by a token
			token, ok := bearerToken(r.Header.Get("Authorization"))
			if !ok {
				http.Error(w, ErrUnauthorized.Error(), http.StatusUnauthorized)
				return
			}
			// find associated user from sessions table
			user, err := s.UserBySession(r.Context(), token)
			if err != nil {
				http.Error(w, ErrUnauthorized.Error(), http.StatusUnauthorized)
				return
			}
			// add authenticated user to request object and call Next
			ctx := context.WithValue(r.Context(), userContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
			log.Printf("[AuthenticateRequest] Finished")
		},
	)
}

func (s *Store) UserBySession(ctx context.Context, token string) (models.User, error) {
	var user models.User
	// get user associated with token in request (if not expired)
	row := s.db.QueryRowContext(
		ctx,
		`SELECT u.id, u.username, u.password_hash, u.created_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token = $1 AND s.expires_at > $2`,
		token,
		time.Now().UTC(),
	)
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrUnauthorized
	}
	return user, err
}

func UserFromContext(ctx context.Context) (models.User, bool) {
	user, ok := ctx.Value(userContextKey).(models.User)
	return user, ok
}

func ValidateUsername(username string) error {
	if len(strings.TrimSpace(username)) < 3 {
		return errors.New("username must be at least 3 characters")
	}
	if len(username) > 50 {
		return errors.New("username must be 50 characters or fewer")
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	return nil
}

func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if strings.HasPrefix(header, prefix) {
		header = strings.TrimPrefix(header, prefix)
		token := strings.TrimSpace(header)
		// return extracted (auth token, exists)
		return token, token != ""
	} else {
		return "", false
	}
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
