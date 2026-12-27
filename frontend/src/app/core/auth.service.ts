import { HttpClient } from '@angular/common/http';
import { Injectable, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export interface AuthUser { id: string; email: string; displayName: string; }
interface TokenResponse { accessToken: string; tokenType: string; expiresIn: number; user: AuthUser; }

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly tokenState = signal<string | null>(null);
  private readonly userState = signal<AuthUser | null>(null);
  private refreshPromise: Promise<boolean> | null = null;
  readonly accessToken = this.tokenState.asReadonly();
  readonly user = this.userState.asReadonly();

  constructor(private readonly http: HttpClient) {}

  async restoreSession(): Promise<boolean> {
    if (this.tokenState()) return true;
    return this.refreshAccessToken();
  }

  refreshAccessToken(): Promise<boolean> {
    if (this.refreshPromise) return this.refreshPromise;
    this.refreshPromise = firstValueFrom(this.http.post<TokenResponse>('/api/v1/auth/refresh', {}, { withCredentials: true }))
      .then(response => { this.apply(response); return true; })
      .catch(() => { this.clear(); return false; })
      .finally(() => { this.refreshPromise = null; });
    return this.refreshPromise;
  }

  async login(email: string, password: string): Promise<void> {
    const response = await firstValueFrom(this.http.post<TokenResponse>('/api/v1/auth/login', { email, password }, { withCredentials: true }));
    this.apply(response);
  }

  async register(email: string, password: string, displayName: string): Promise<void> {
    const response = await firstValueFrom(this.http.post<TokenResponse>('/api/v1/auth/register', { email, password, displayName }, { withCredentials: true }));
    this.apply(response);
  }

  async logout(): Promise<void> {
    try { await firstValueFrom(this.http.post('/api/v1/auth/logout', {}, { withCredentials: true })); }
    finally { this.clear(); }
  }

  private apply(response: TokenResponse): void {
    this.tokenState.set(response.accessToken);
    this.userState.set(response.user);
  }

  private clear(): void {
    this.tokenState.set(null);
    this.userState.set(null);
  }
}