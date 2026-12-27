import { Routes } from '@angular/router';
import { authGuard } from './core/auth.guard';

export const routes: Routes = [
 { path:'',pathMatch:'full',redirectTo:'dashboard' },
 { path:'login',loadComponent:()=>import('./pages/login/login.component').then(m=>m.LoginComponent) },
 { path:'dashboard',canActivate:[authGuard],loadComponent:()=>import('./pages/dashboard/dashboard.component').then(m=>m.DashboardComponent) },
 { path:'accounts',canActivate:[authGuard],loadComponent:()=>import('./pages/accounts/accounts.component').then(m=>m.AccountsComponent) },
 { path:'inbox',canActivate:[authGuard],loadComponent:()=>import('./pages/inbox/inbox.component').then(m=>m.InboxComponent) },
 { path:'media',canActivate:[authGuard],loadComponent:()=>import('./pages/media-library/media-library.component').then(m=>m.MediaLibraryComponent) },
 { path:'jobs',canActivate:[authGuard],loadComponent:()=>import('./pages/jobs/jobs.component').then(m=>m.JobsComponent) },
 { path:'settings',canActivate:[authGuard],loadComponent:()=>import('./pages/settings/settings.component').then(m=>m.SettingsComponent) },
 { path:'**',redirectTo:'dashboard' }
];
