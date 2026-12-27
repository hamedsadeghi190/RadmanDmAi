import { ChangeDetectionStrategy, Component, computed, OnInit, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { MatIconModule } from '@angular/material/icon';
import { DashboardOverview, DashboardService } from '../../core/dashboard.service';

@Component({
 selector:'app-dashboard',standalone:true,imports:[MatIconModule,RouterLink],changeDetection:ChangeDetectionStrategy.OnPush,
 template:`
  <section class="page-heading">
   <div><p class="eyebrow">WORKSPACE OVERVIEW</p><h1>Dashboard</h1><p class="muted">Monitor your connected Instagram accounts and media workflow.</p></div>
   <span class="system-status"><span class="status-dot"></span> API connected</span>
  </section>
  @if (error()){<div class="inline-error" role="alert">{{error()}}</div>}
  <section class="metrics-grid" aria-label="Workspace metrics">
   @for (metric of metrics(); track metric.label){
    <article class="metric-card"><div class="metric-top"><span class="metric-label">{{metric.label}}</span><span class="metric-icon"><mat-icon>{{metric.icon}}</mat-icon></span></div><div class="metric-value">{{loading()?'…':metric.value}}</div><p class="metric-footnote">{{metric.description}}</p></article>
   }
  </section>
  <section class="content-grid">
   <article class="panel activity-panel">
    <div class="panel-heading"><div><h2>Recent activity</h2><p class="muted">Incoming messages and media processing events</p></div><a class="text-action" routerLink="/inbox">Open inbox <mat-icon>arrow_forward</mat-icon></a></div>
    <div class="empty-state"><div class="empty-icon"><mat-icon>forum</mat-icon></div><h3>No activity yet</h3><p>New incoming DM events will appear here after your account receives messages.</p></div>
   </article>
   <article class="panel connection-panel">
    <div class="panel-heading"><div><h2>Instagram connections</h2><p class="muted">Account health and permissions</p></div></div>
    @if (overview()?.connectedAccounts){
     <div class="connection-summary"><div class="summary-number">{{overview()?.connectedAccounts}}</div><p>Instagram Professional account(s) connected.</p><a class="primary-action" routerLink="/accounts">Manage accounts</a></div>
    } @else{
     <div class="empty-state compact"><div class="empty-icon"><mat-icon>link</mat-icon></div><h3>No accounts connected</h3><p>Connect an eligible Instagram Professional account to begin.</p><a class="primary-action" routerLink="/accounts"><mat-icon>add</mat-icon> Connect Instagram</a></div>
    }
   </article>
  </section>
 `
})
export class DashboardComponent implements OnInit {
 readonly overview=signal<DashboardOverview|null>(null);
 readonly loading=signal(true);
 readonly error=signal('');
 readonly metrics=computed(()=>{
  const d=this.overview();
  return [
   {label:'Connected accounts',icon:'hub',value:d?.connectedAccounts??0,description:'Instagram Professional accounts'},
   {label:'Messages received',icon:'forum',value:d?.messages??0,description:'Messages ingested by webhooks'},
   {label:'Media files',icon:'perm_media',value:d?.mediaFiles??0,description:'Authorized media stored'},
   {label:'Active jobs',icon:'sync',value:d?.activeJobs??0,description:'Background processing queue'}
  ];
 });
 constructor(private readonly dashboard:DashboardService){}
 ngOnInit():void{void this.load();}
 async load():Promise<void>{this.loading.set(true);try{this.overview.set(await this.dashboard.getOverview());}catch{this.error.set('Dashboard metrics could not be loaded.');}finally{this.loading.set(false);}}
}
