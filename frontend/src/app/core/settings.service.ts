import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export type AppLocale = 'en' | 'fa';
export type AppTheme = 'light' | 'dark' | 'system';
export interface UserPreferences {
  locale: AppLocale;
  theme: AppTheme;
  mediaRetentionDays: number;
  updatedAt: string;
}

@Injectable({ providedIn: 'root' })
export class SettingsService {
  private systemThemeQuery: MediaQueryList | null = null;
  private readonly systemThemeListener = (event: MediaQueryListEvent): void => {
    if (this.document.documentElement.dataset['themePreference'] === 'system') {
      this.document.documentElement.dataset['theme'] = event.matches ? 'dark' : 'light';
    }
  };
  constructor(private readonly http: HttpClient) {}
  async get(): Promise<UserPreferences> {
    return firstValueFrom(this.http.get<UserPreferences>('/api/v1/settings'));
  }
  async update(value: Pick<UserPreferences, 'locale' | 'theme' | 'mediaRetentionDays'>): Promise<UserPreferences> {
    const saved = await firstValueFrom(this.http.put<UserPreferences>('/api/v1/settings', value));
    this.apply(saved);
    return saved;
  }
}
