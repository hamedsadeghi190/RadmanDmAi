import { ChangeDetectionStrategy, Component, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { MatIconModule } from '@angular/material/icon';
import { AppLocale, AppTheme, SettingsService, UserPreferences } from '../../core/settings.service';

@Component({
  selector: 'app-settings',
  standalone: true,
  imports: [FormsModule, MatIconModule, DatePipe],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <section class="page-heading">
      <div><p class="eyebrow">WORKSPACE PREFERENCES</p><h1>Settings</h1><p class="muted">Manage language, appearance and media retention for this workspace.</p></div>
      <button class="icon-button" type="button" (click)="load()" [disabled]="loading()" aria-label="Reload settings"><mat-icon>refresh</mat-icon></button>
    </section>
    @if (error()) { <div class="inline-error" role="alert">{{ error() }}</div> }
    @if (notice()) { <div class="success-notice" role="status">{{ notice() }}</div> }
    <section class="panel settings-panel">
      <div class="settings-section">
        <div class="settings-icon"><mat-icon>translate</mat-icon></div>
        <div class="settings-copy"><h2>Language</h2><p>Choose the preferred language for the workspace interface.</p></div>
        <label class="settings-field"><span>Interface language</span>
          <select [(ngModel)]="locale" [disabled]="loading() || saving()">
            <option value="en">English</option><option value="fa">فارسی</option>
          </select>
        </label>
      </div>
      <div class="settings-section">
        <div class="settings-icon"><mat-icon>palette</mat-icon></div>
        <div class="settings-copy"><h2>Appearance</h2><p>Choose a fixed theme or follow your operating system preference.</p></div>
        <label class="settings-field"><span>Theme</span>
          <select [(ngModel)]="theme" [disabled]="loading() || saving()">
            <option value="system">System</option><option value="light">Light</option><option value="dark">Dark</option>
          </select>
        </label>
      </div>
      <div class="settings-section retention-section">
        <div class="settings-icon"><mat-icon>schedule</mat-icon></div>
        <div class="settings-copy"><h2>Media retention</h2><p>Files older than this period are automatically deleted. Their active download links are revoked first.</p></div>
        <label class="settings-field"><span>Keep media for</span>
          <div class="retention-input"><input type="number" min="1" max="3650" step="1" [(ngModel)]="retentionDays" [disabled]="loading() || saving()"><span>days</span></div>
          <small>Allowed range: 1–3,650 days. Default for new workspaces: 90 days.</small>
        </label>
      </div>
      <div class="settings-actions">
        <span class="settings-updated">{{ updatedAt() ? 'Last saved ' + (updatedAt() | date:'medium') : 'Changes are saved to your account.' }}</span>
        <button class="primary-action" type="button" (click)="save()" [disabled]="loading() || saving() || !valid()"><mat-icon>save</mat-icon>{{ saving() ? 'Saving…' : 'Save changes' }}</button>
      </div>
    </section>
  `,
})
export class SettingsComponent implements OnInit {
  readonly loading = signal(true);
  readonly saving = signal(false);
  readonly error = signal('');
  readonly notice = signal('');
  readonly updatedAt = signal('');
  locale: AppLocale = 'en';
  theme: AppTheme = 'system';
  retentionDays = 90;

  constructor(private readonly settings: SettingsService) {}
  ngOnInit(): void { void this.load(); }
  valid(): boolean {
    return (this.locale === 'en' || this.locale === 'fa') &&
      (this.theme === 'light' || this.theme === 'dark' || this.theme === 'system') &&
      Number.isInteger(this.retentionDays) && this.retentionDays >= 1 && this.retentionDays <= 3650;
  }
  async load(): Promise<void> {
    this.loading.set(true); this.error.set(''); this.notice.set('');
    try {
      const value = await this.settings.get();
      this.apply(value);
    } catch { this.error.set('Could not load workspace settings.'); }
    finally { this.loading.set(false); }
  }
  async save(): Promise<void> {
    if (!this.valid()) { this.error.set('Check the selected language, theme and retention period.'); return; }
    this.saving.set(true); this.error.set(''); this.notice.set('');
    try {
      const value = await this.settings.update({ locale: this.locale, theme: this.theme, mediaRetentionDays: this.retentionDays });
      this.apply(value); this.notice.set('Workspace settings saved successfully.');
    } catch { this.error.set('Could not save settings. Please try again.'); }
    finally { this.saving.set(false); }
  }
  private apply(value: UserPreferences): void {
    this.locale = value.locale; this.theme = value.theme;
    this.retentionDays = value.mediaRetentionDays; this.updatedAt.set(value.updatedAt);
  }
}
