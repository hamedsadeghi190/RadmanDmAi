import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { MatIconModule } from '@angular/material/icon';
import { AuthService } from '../../core/auth.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [ReactiveFormsModule, MatIconModule],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="auth-screen">
      <div class="auth-card">
        <a class="auth-brand" href="/"><span class="brand-mark">R</span><span>radman<span>dm</span></span></a>
        <div class="auth-heading">
          <p class="eyebrow">SECURE WORKSPACE</p>
          <h1>{{ registerMode() ? 'Create your account' : 'Welcome back' }}</h1>
          <p>{{ registerMode() ? 'Set up your Radman DM workspace.' : 'Sign in to continue to your workspace.' }}</p>
        </div>
        <form [formGroup]="form" (ngSubmit)="submit()">
          @if (registerMode()) {
            <label for="displayName">Full name</label>
            <input id="displayName" type="text" formControlName="displayName" placeholder="Your name" autocomplete="name">
          }
          <label for="email">Email address</label>
          <input id="email" type="email" formControlName="email" placeholder="you@company.com" autocomplete="email">
          <label for="password">Password</label>
          <input id="password" type="password" formControlName="password" placeholder="At least 12 characters" [autocomplete]="registerMode() ? 'new-password' : 'current-password'">
          @if (error()) { <div class="auth-error" role="alert">{{ error() }}</div> }
          <button class="auth-submit" type="submit" [disabled]="form.invalid || loading()">
            {{ loading() ? 'Please wait…' : (registerMode() ? 'Create account' : 'Sign in') }}
            <mat-icon>arrow_forward</mat-icon>
          </button>
        </form>
        <div class="auth-switch">
          {{ registerMode() ? 'Already have an account?' : 'New to Radman DM?' }}
          <button type="button" (click)="toggleMode()">{{ registerMode() ? 'Sign in' : 'Create account' }}</button>
        </div>
        <p class="auth-footnote"><mat-icon>shield</mat-icon> Your session is protected with secure, rotating credentials.</p>
      </div>
    </div>
  `
})
export class LoginComponent {
  readonly registerMode = signal(false);
  readonly loading = signal(false);
  readonly error = signal('');
  readonly form = new FormGroup({
    displayName: new FormControl('', { nonNullable: true }),
    email: new FormControl('', { nonNullable: true, validators: [Validators.required, Validators.email] }),
    password: new FormControl('', { nonNullable: true, validators: [Validators.required, Validators.minLength(12)] })
  });

  constructor(private readonly auth: AuthService, private readonly router: Router) {}

  toggleMode(): void {
    this.registerMode.update(value => !value);
    this.error.set('');
    this.form.controls.password.reset('');
  }

  async submit(): Promise<void> {
    if (this.form.invalid) return;
    this.loading.set(true);
    this.error.set('');
    const value = this.form.getRawValue();
    try {
      if (this.registerMode()) await this.auth.register(value.email, value.password, value.displayName);
      else await this.auth.login(value.email, value.password);
      await this.router.navigateByUrl('/dashboard');
    } catch {
      this.error.set(this.registerMode() ? 'Account creation failed. The email may already be registered.' : 'Unable to sign in. Check your email and password.');
    } finally {
      this.loading.set(false);
    }
  }
}