import { ChangeDetectionStrategy, Component } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [MatIconModule],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <section class="page-heading">
      <div>
        <p class="eyebrow">WORKSPACE OVERVIEW</p>
        <h1>Dashboard</h1>
        <p class="muted">Monitor your connected Instagram accounts and media workflow.</p>
      </div>
      <span class="system-status"><span class="status-dot"></span> System operational</span>
    </section>

    <section class="metrics-grid" aria-label="Workspace metrics">
      @for (metric of metrics; track metric.label) {
        <article class="metric-card">
          <div class="metric-top">
            <span class="metric-label">{{ metric.label }}</span>
            <span class="metric-icon"><mat-icon>{{ metric.icon }}</mat-icon></span>
          </div>
          <div class="metric-value">—</div>
          <p class="metric-footnote">{{ metric.description }}</p>
        </article>
      }
    </section>

    <section class="content-grid">
      <article class="panel activity-panel">
        <div class="panel-heading">
          <div><h2>Recent activity</h2><p class="muted">Incoming messages and media processing events</p></div>
          <button class="text-action" type="button" disabled>View all <mat-icon>arrow_forward</mat-icon></button>
        </div>
        <div class="empty-state">
          <div class="empty-icon"><mat-icon>forum</mat-icon></div>
          <h3>No activity yet</h3>
          <p>Once an Instagram account is connected, incoming events and processing activity will appear here.</p>
        </div>
      </article>
      <article class="panel connection-panel">
        <div class="panel-heading"><div><h2>Instagram connections</h2><p class="muted">Account health and permissions</p></div></div>
        <div class="empty-state compact">
          <div class="empty-icon"><mat-icon>link</mat-icon></div>
          <h3>No accounts connected</h3>
          <p>Connect an eligible Instagram Professional account to begin.</p>
          <span class="coming-soon">CONNECTION SETUP IN PROGRESS</span>
        </div>
      </article>
    </section>
  `
})
export class DashboardComponent {
  readonly metrics = [
    { label: 'Connected accounts', icon: 'hub', description: 'Instagram Professional accounts' },
    { label: 'Messages received', icon: 'forum', description: 'Messages ingested by webhooks' },
    { label: 'Media files', icon: 'perm_media', description: 'Authorized media stored' },
    { label: 'Active jobs', icon: 'sync', description: 'Background processing queue' }
  ];
}