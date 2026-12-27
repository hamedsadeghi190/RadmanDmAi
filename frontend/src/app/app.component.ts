import { ChangeDetectionStrategy, Component, OnInit, signal } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { MatIconModule } from '@angular/material/icon';
import { AuthService } from './core/auth.service';
import { SettingsService } from './core/settings.service';

@Component({
 selector:'app-root',standalone:true,imports:[RouterOutlet,RouterLink,RouterLinkActive,MatIconModule],changeDetection:ChangeDetectionStrategy.OnPush,
 template:`
  <div class="app-shell" [class.sidebar-collapsed]="collapsed()">
   <aside class="sidebar">
    <a class="brand" routerLink="/dashboard" aria-label="Radman DM home"><span class="brand-mark">R</span><span class="brand-name">radman<span>dm</span></span></a>
    <div class="workspace-label">WORKSPACE</div>
    <nav class="nav-list" aria-label="Main navigation">
     <a routerLink="/dashboard" routerLinkActive="active" class="nav-item"><mat-icon>grid_view</mat-icon><span>Overview</span></a>
     <a routerLink="/accounts" routerLinkActive="active" class="nav-item"><mat-icon>hub</mat-icon><span>Instagram accounts</span></a>
     <a routerLink="/inbox" routerLinkActive="active" class="nav-item"><mat-icon>inbox</mat-icon><span>Messages inbox</span></a>
     <a routerLink="/media" routerLinkActive="active" class="nav-item"><mat-icon>perm_media</mat-icon><span>Media library</span></a>
     <a routerLink="/jobs" routerLinkActive="active" class="nav-item"><mat-icon>list_alt</mat-icon><span>Processing jobs</span></a>
    </nav>
    <div class="sidebar-bottom"><div class="workspace-label">PREFERENCES</div><a routerLink="/settings" routerLinkActive="active" class="nav-item"><mat-icon>settings</mat-icon><span>Settings</span></a>
     <div class="profile-card"><div class="avatar">RD</div><div><strong>{{auth.user()?.displayName||'Radman Workspace'}}</strong><small>{{auth.user()?.email||'Development environment'}}</small></div><button class="signout-button" type="button" (click)="signOut()" aria-label="Sign out"><mat-icon>logout</mat-icon></button></div>
    </div>
   </aside>
   <main class="main-area"><header class="topbar"><button class="icon-button" type="button" (click)="collapsed.update(v=>!v)" aria-label="Toggle sidebar"><mat-icon>menu</mat-icon></button><div class="breadcrumbs"><span>Workspace</span><mat-icon>chevron_right</mat-icon><strong>Radman DM</strong></div><div class="topbar-actions"><span class="environment-pill"><span></span> DEVELOPMENT</span><button class="icon-button" type="button" aria-label="Notifications"><mat-icon>notifications_none</mat-icon></button></div></header>
    <div class="page-container"><router-outlet /></div><footer class="app-footer"><span>© 2026 Radman DM</span><span>Secure messaging operations</span></footer>
   </main>
  </div>
 `
})
export class AppComponent implements OnInit {
 readonly collapsed=signal(false);
 constructor(readonly auth:AuthService,private readonly router:Router,private readonly settings:SettingsService){}
 ngOnInit():void{void this.restorePreferences();}
 private async restorePreferences():Promise<void>{
  if(!await this.auth.restoreSession())return;
  try{await this.settings.get();}catch{/* Preferences are optional while the API is starting. */}
 }
 async signOut():Promise<void>{await this.auth.logout();await this.router.navigateByUrl('/login');}
}
