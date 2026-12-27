import { ChangeDetectionStrategy, Component, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { MatIconModule } from '@angular/material/icon';
import { InstagramAccount, InstagramService } from '../../core/instagram.service';

@Component({
  selector: 'app-accounts',
  standalone: true,
  imports: [MatIconModule, DatePipe],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <section class="page-heading">
      <div><p class="eyebrow">CHANNEL MANAGEMENT</p><h1>Instagram accounts</h1><p class="muted">Connect and monitor eligible Instagram Professional accounts.</p></div>
      <button class="primary-action" type="button" (click)="connect()" [disabled]="connecting()"><mat-icon>add</mat-icon> {{ connecting() ? 'Connecting…' : 'Connect account' }}</button>
    </section>
    @if (error()) { <div class="inline-error" role="alert">{{ error() }}</div> }
    <section class="panel accounts-panel">
      <div class="panel-heading"><div><h2>Connected accounts</h2><p class="muted">OAuth-authorized Instagram profiles</p></div><span class="account-count">{{ accounts().length }} accounts</span></div>
      @if (loading()) {
        <div class="account-empty"><mat-icon>sync</mat-icon><p>Loading connected accounts…</p></div>
      } @else if (accounts().length === 0) {
        <div class="account-empty"><div class="empty-icon"><mat-icon>hub</mat-icon></div><h3>No Instagram accounts connected</h3><p>Connect an eligible Business or Creator account through Meta's official authorization flow.</p><button class="primary-action" type="button" (click)="connect()"><mat-icon>add</mat-icon> Connect Instagram</button></div>
      } @else {
        <div class="account-list">
          @for (account of accounts(); track account.id) {
            <article class="account-row">
              <div class="ig-avatar"><mat-icon>photo_camera</mat-icon></div>
              <div class="account-main"><strong>{{ '@' + account.username }}</strong><small>{{ account.accountType || 'Professional account' }} · ID {{ account.instagramUserId }}</small></div>
              <span class="account-status" [class.warning]="account.status !== 'connected'">{{ account.status }}</span>
              <button class="disconnect-action" type="button" (click)="disconnect(account)" [disabled]="busyId() === account.id">{{ busyId() === account.id ? 'Working…' : 'Disconnect' }}</button>
            </article>
          }
        </div>
      }
    </section>
    <p class="integration-note"><mat-icon>info</mat-icon> Meta App Review and the required messaging permissions are needed before connecting customer accounts outside your app roles.</p>
  `
})
export class AccountsComponent implements OnInit {
  readonly accounts = signal<InstagramAccount[]>([]);
  readonly loading = signal(true);
  readonly connecting = signal(false);
  readonly busyId = signal('');
  readonly error = signal('');

  constructor(private readonly instagram: InstagramService) {}
  ngOnInit(): void { void this.load(); }

  async load(): Promise<void> {
    this.loading.set(true);
    try { this.accounts.set(await this.instagram.listAccounts()); }
    catch { this.error.set('Could not load Instagram accounts. Please try again.'); }
    finally { this.loading.set(false); }
  }

  async connect(): Promise<void> {
    this.connecting.set(true); this.error.set('');
    try { await this.instagram.beginConnection(); }
    catch { this.error.set('Instagram connection is not configured. Complete Meta Developer App settings first.'); this.connecting.set(false); }
  }

  async disconnect(account: InstagramAccount): Promise<void> {
    if (!window.confirm(`Disconnect @${account.username}?`)) return;
    this.busyId.set(account.id); this.error.set('');
    try { await this.instagram.disconnect(account.id); await this.load(); }
    catch { this.error.set('Could not disconnect this Instagram account.'); }
    finally { this.busyId.set(''); }
  }
}