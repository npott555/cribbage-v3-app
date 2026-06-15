import { Component } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { AuthService } from '../core/services/auth.service';

@Component({
  selector: 'app-auth',
  standalone: true,
  imports: [FormsModule],
  template: `
    <section class="page-panel auth-page">
      <div class="page-heading">
        <div>
          <p class="eyebrow">Player account</p>
          <h1>Login / Register</h1>
        </div>
        <div class="auth-status">
          @if (username) {
            <span>Logged in: {{ username }}</span>
            <button type="button" class="secondary" (click)="logout()">Logout</button>
          } @else {
            <span>Not logged in</span>
          }
        </div>
      </div>

      <div class="auth-grid">
        <form class="auth-form" (ngSubmit)="register()">
          <h2>Register</h2>
          <label>
            Username
            <input
              name="registerUsername"
              type="text"
              [(ngModel)]="registerUsername"
              minlength="3"
              maxlength="50"
              autocomplete="username"
              required
            >
          </label>
          <label>
            Password
            <input
              name="registerPassword"
              type="password"
              [(ngModel)]="registerPassword"
              minlength="8"
              autocomplete="new-password"
              required
            >
          </label>
          <button type="submit" [disabled]="registerLoading">Register</button>
        </form>

        <form class="auth-form" (ngSubmit)="login()">
          <h2>Login</h2>
          <label>
            Username
            <input
              name="loginUsername"
              type="text"
              [(ngModel)]="loginUsername"
              autocomplete="username"
              required
            >
          </label>
          <label>
            Password
            <input
              name="loginPassword"
              type="password"
              [(ngModel)]="loginPassword"
              autocomplete="current-password"
              required
            >
          </label>
          <button type="submit" [disabled]="loginLoading || username">Login</button>
        </form>
      </div>

      @if (message) {
        <p class="auth-message" [class.error]="messageType === 'error'">{{ message }}</p>
      }
    </section>
  `,
})
export class AuthComponent {
  registerUsername = '';
  registerPassword = '';
  loginUsername = '';
  loginPassword = '';
  registerLoading = false;
  loginLoading = false;
  message = '';
  messageType: 'success' | 'error' = 'success';

  constructor(private readonly auth: AuthService) {}

  get username(): string | null {
    return this.auth.username;
  }

  register(): void {
    const validation = this.validate(this.registerUsername, this.registerPassword);
    if (validation) {
      this.showMessage(validation, 'error');
      return;
    }

    this.registerLoading = true;
    this.auth.register({
      username: this.registerUsername.trim(),
      password: this.registerPassword,
    }).subscribe({
      next: (response) => {
        this.showMessage(response.message || 'Account created', 'success');
        this.registerPassword = '';
        this.registerLoading = false;
      },
      error: (error) => {
        this.showMessage(error.error?.message || 'Registration failed', 'error');
        this.registerLoading = false;
      },
    });
  }

  login(): void {
    this.loginLoading = true;
    this.auth.login({
      username: this.loginUsername.trim(),
      password: this.loginPassword,
    }).subscribe({
      next: (response) => {
        this.showMessage(`Logged in as ${response.username}`, 'success');
        this.loginPassword = '';
        this.loginLoading = false;
      },
      error: (error) => {
        this.showMessage(error.error?.message || 'Login failed', 'error');
        this.loginLoading = false;
      },
    });
  }

  logout(): void {
    this.auth.logout();
    this.showMessage('Logged out', 'success');
  }

  private validate(username: string, password: string): string {
    const cleanUsername = username.trim();
    if (cleanUsername.length < 3) {
      return 'Username must be at least 3 characters';
    }
    if (cleanUsername.length > 50) {
      return 'Username must be 50 characters or fewer';
    }
    if (password.length < 8) {
      return 'Password must be at least 8 characters';
    }
    return '';
  }

  private showMessage(message: string, type: 'success' | 'error'): void {
    this.message = message;
    this.messageType = type;
  }
}
