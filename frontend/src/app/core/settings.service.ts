import { DOCUMENT, isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, inject } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export type AppLocale = 'en' | 'fa';
export type AppTheme = 'light' | 'dark' | 'system';
export interface UserPreferences { locale: AppLocale; theme: AppTheme; mediaRetentionDays: number; updatedAt: string; }

@Injectable({ providedIn: 'root' })
export class SettingsService {
  private readonly document = inject(DOCUMENT);
  private readonly platformId = inject(PLATFORM_ID);
  private systemThemeQuery: MediaQueryList | null = null;
  private readonly systemThemeListener = (event: MediaQueryListEvent): void => {
    if (this.document.documentElement.dataset['themePreference'] === 'system') {
      this.document.documentElement.dataset['theme'] = event.matches ? 'dark' : 'light';
    }
  };
  constructor(private readonly http: HttpClient) {}
  async get(): Promise<UserPreferences> {
    const value = await firstValueFrom(this.http.get<UserPreferences>('/api/v1/settings'));
    this.apply(value);
    return value;
  }
  async update(value: Pick<UserPreferences, 'locale' | 'theme' | 'mediaRetentionDays'>): Promise<UserPreferences> {
    const saved = await firstValueFrom(this.http.put<UserPreferences>('/api/v1/settings', value));
    this.apply(saved);
    return saved;
  }
  apply(value: UserPreferences): void {
    const root = this.document.documentElement;
    root.lang = value.locale;
    root.dir = value.locale === 'fa' ? 'rtl' : 'ltr';
    root.dataset['themePreference'] = value.theme;
    if (!isPlatformBrowser(this.platformId)) return;
    this.systemThemeQuery?.removeEventListener('change', this.systemThemeListener);
    this.systemThemeQuery = null;
    if (value.theme === 'system') {
      this.systemThemeQuery = window.matchMedia('(prefers-color-scheme: dark)');
      root.dataset['theme'] = this.systemThemeQuery.matches ? 'dark' : 'light';
      this.systemThemeQuery.addEventListener('change', this.systemThemeListener);
    } else {
      root.dataset['theme'] = value.theme;
    }
  }
}
