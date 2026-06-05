import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { tap } from 'rxjs';

import { AuthResponse, LoginRequest, RegisterRequest } from '../models/auth';

@Injectable({ providedIn: 'root' })
export class AuthService {
  constructor(private readonly http: HttpClient) {}

  get token(): string | null {
    return localStorage.getItem('authToken');
  }

  get username(): string | null {
    return localStorage.getItem('authUsername');
  }

  register(request: RegisterRequest) {
    return this.http.post<AuthResponse>('/api/auth/register', request);
  }

  login(request: LoginRequest) {
    return this.http.post<AuthResponse>('/api/auth/login', request).pipe(
      tap((response) => {
        if (response.success && response.token && response.username) {
          localStorage.setItem('authToken', response.token);
          localStorage.setItem('authUsername', response.username);
        }
      }),
    );
  }

  logout(): void {
    localStorage.removeItem('authToken');
    localStorage.removeItem('authUsername');
  }
}
