ALTER TABLE game_players
ADD CONSTRAINT unique_game_seat
UNIQUE (game_id, seat_index);
