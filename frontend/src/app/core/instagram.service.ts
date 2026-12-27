import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export interface InstagramAccount {
  id: string;
  instagramUserId: string;
  username: string;
  accountType: string;
  status: string;
  scopes: string[];
  tokenExpiresAt: string | null;
  connectedAt: string | null;
}

@Injectable({ providedIn: 'root' })
export class InstagramService {
  constructor(private readonly http: HttpClient) {}

  async listAccounts(): Promise<InstagramAccount[]> {
    const result = await firstValueFrom(this.http.get<{ items: InstagramAccount[] }>('/api/v1/instagram/accounts'));
    return result.items;
  }

  async beginConnection(): Promise<void> {
    const result = await firstValueFrom(this.http.get<{ authorizationUrl: string }>('/api/v1/instagram/connect'));
    window.location.assign(result.authorizationUrl);
  }

  async disconnect(id: string): Promise<void> {
    await firstValueFrom(this.http.delete<void>(`/api/v1/instagram/accounts/${encodeURIComponent(id)}`));
  }
}