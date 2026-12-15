import { Component, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { FormSelectComponent } from '../../shared/form-select/form-select.component';
import { FormSelectOption } from '../../shared/form-select/form-select-option.model';
import { Router, RouterLink } from '@angular/router';
import { AuthService } from '../../services/auth.service';
import { ProfileService } from '../../services/profile.service';

const ROLE_SELECT_OPTIONS: FormSelectOption[] = [
  { value: 'customer', label: 'Customer' },
  { value: 'shop_owner', label: 'Shop Owner' },
];

@Component({
  selector: 'app-register',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink, FormSelectComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="auth-page">
      <div class="auth-card">
        <h1 class="auth-title">Create Account</h1>
        <p class="auth-subtitle">Join Find today</p>

        @if (errorMessage()) {
          <div class="error-message">{{ errorMessage() }}</div>
        }

        <form [formGroup]="form" (ngSubmit)="onSubmit()">
          <div class="form-group">
            <label for="name">Name</label>
            <input id="name" type="text" class="form-input" formControlName="name"
                   placeholder="Your full name" />
            @if (form.controls.name.touched && form.controls.name.hasError('required')) {
              <span class="form-error">Name is required.</span>
            }
          </div>

          <div class="form-group">
            <label for="username">Username</label>
            <p class="text-muted" style="font-size:0.75rem;margin:0.25rem 0 0.5rem">
              3–30 characters, letters, numbers, and underscores only
            </p>
            <input id="username" type="text" class="form-input" formControlName="username"
                   placeholder="your_username" />
            @if (form.controls.username.touched && form.controls.username.hasError('required')) {
              <span class="form-error">Username is required.</span>
            }
            @if (form.controls.username.touched && form.controls.username.hasError('pattern')) {
              <span class="form-error">Use 3–30 letters, numbers, or underscores only.</span>
            }
          </div>

          <div class="form-group">
            <label for="email">Email</label>
            <input id="email" type="email" class="form-input" formControlName="email"
                   placeholder="you@example.com" />
            @if (form.controls.email.touched && form.controls.email.hasError('required')) {
              <span class="form-error">Email is required.</span>
            }
            @if (form.controls.email.touched && form.controls.email.hasError('email')) {
              <span class="form-error">Enter a valid email address.</span>
            }
          </div>

          <div class="form-group">
            <label for="password">Password</label>
            <p class="text-muted" style="font-size:0.75rem;margin:0.25rem 0 0.5rem">
              At least 6 characters
            </p>
            <input id="password" type="password" class="form-input" formControlName="password"
                   placeholder="Choose a password" />
            @if (form.controls.password.touched && form.controls.password.hasError('required')) {
              <span class="form-error">Password is required.</span>
            }
            @if (form.controls.password.touched && form.controls.password.hasError('minlength')) {
              <span class="form-error">Password must be at least 6 characters.</span>
            }
          </div>

          <div class="form-group">
            <label for="role">Account Type</label>
            <app-form-select
              inputId="role"
              formControlName="role"
              placeholder="Account type"
              [options]="roleSelectOptions"
            />
          </div>

          <div class="form-group">
            <label for="birthday-month">Birthday (optional)</label>
            <p class="text-muted" style="font-size:0.75rem;margin:0.25rem 0 0.5rem">
              Month and day. Year is optional.
            </p>
            <div class="form-row">
              <input id="birthday-month" data-testid="birthday-month" type="number" class="form-input" formControlName="birthdayMonth" placeholder="Month" min="1" max="12" />
              <input id="birthday-day" data-testid="birthday-day" type="number" class="form-input" formControlName="birthdayDay" placeholder="Day" min="1" max="31" />
              <input id="birthday-year" data-testid="birthday-year" type="number" class="form-input" formControlName="birthdayYear" placeholder="Year" />
            </div>
          </div>

          <div class="form-actions">
            <button type="submit" class="btn btn-primary btn-block" [disabled]="form.invalid || loading()">
              {{ loading() ? 'Creating account...' : 'Create Account' }}
            </button>
          </div>
        </form>

        <p class="auth-footer">
          Already have an account? <a routerLink="/login">Sign in</a>
        </p>
        <p class="auth-footer">
          <a routerLink="/privacy-policy">Privacy Policy</a>
          ·
          <a routerLink="/terms-of-service">Terms of Service</a>
        </p>
      </div>
    </div>
  `,
})
export class RegisterComponent {
  readonly roleSelectOptions = ROLE_SELECT_OPTIONS;

  private readonly fb = inject(FormBuilder);
  private readonly authService = inject(AuthService);
  private readonly profileService = inject(ProfileService);
  private readonly router = inject(Router);

  readonly errorMessage = signal('');
  readonly loading = signal(false);

  readonly form = this.fb.nonNullable.group({
    name: ['', Validators.required],
    username: ['', [Validators.required, Validators.pattern(/^[a-zA-Z0-9_]{3,30}$/)]],
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required, Validators.minLength(6)]],
    role: ['customer' as 'customer' | 'shop_owner'],
    birthdayMonth: [''],
    birthdayDay: [''],
    birthdayYear: [''],
  });

  onSubmit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      this.errorMessage.set('Please fix the errors below.');
      return;
    }
    this.loading.set(true);
    this.errorMessage.set('');

    const { name, username, email, password, role, birthdayMonth, birthdayDay, birthdayYear } = this.form.getRawValue();
    const birthday = birthdayMonth && birthdayDay
      ? {
          month: Number(birthdayMonth),
          day: Number(birthdayDay),
          ...(birthdayYear ? { year: Number(birthdayYear) } : {}),
        }
      : undefined;
    this.authService.registerAndLogin(name, username, email, password, role, birthday).subscribe({
      next: () => {
        this.loading.set(false);
        this.profileService.getProfile().subscribe();
        void this.router.navigate(['/'], { replaceUrl: true });
      },
      error: (err: { status?: number; error?: { message?: string }; registrationCompleted?: boolean }) => {
        this.loading.set(false);
        if (err.registrationCompleted) {
          this.errorMessage.set(
            'Account created, but automatic sign-in failed. Please sign in manually.',
          );
          void this.router.navigate(['/login']);
          return;
        }
        const status = err.status;
        if (status === 404) {
          this.errorMessage.set(
            err.error?.message ?? 'An account with this email or username already exists.',
          );
        } else if (status === 403) {
          this.errorMessage.set('You cannot register with this role.');
        } else {
          this.errorMessage.set(err.error?.message ?? 'Registration failed. Please try again.');
        }
      },
    });
  }
}
