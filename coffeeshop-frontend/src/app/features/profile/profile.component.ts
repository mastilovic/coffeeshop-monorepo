import { Component, computed, inject, signal, OnInit, ChangeDetectionStrategy } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { FormMultiSelectComponent } from '../../shared/form-multi-select/form-multi-select.component';
import { FormSelectOption } from '../../shared/form-select/form-select-option.model';
import { ProfileService } from '../../services/profile.service';
import { UserService } from '../../services/user.service';
import { ShopService } from '../../services/shop.service';
import { RetentionService } from '../../services/retention.service';
import { UserProfileResponseDto } from '../../models/user.model';
import { ShopSummaryDto } from '../../models/shop.model';

@Component({
  selector: 'app-profile',
  standalone: true,
  imports: [ReactiveFormsModule, FormMultiSelectComponent, RouterLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="page">
      <div class="page-header">
        <h1 class="page-title">Profile</h1>
        @if (!editing()) {
          <button class="btn btn-primary" (click)="startEdit()">Edit Profile</button>
        }
      </div>

      @if (loading()) {
        <div class="loading">Loading profile...</div>
      } @else if (!user()) {
        <div class="empty-state"><p>Could not load profile.</p></div>
      } @else if (editing()) {
        <div class="form-card">
          @if (errorMessage()) {
            <div class="error-message">{{ errorMessage() }}</div>
          }
          <form [formGroup]="form" (ngSubmit)="onSubmit()">
            <div class="form-row">
              <div class="form-group">
                <label>Name</label>
                <input class="form-input" formControlName="name" />
              </div>
              <div class="form-group">
                <label>Username</label>
                <input class="form-input" formControlName="username" />
              </div>
            </div>
            <div class="form-group">
              <label>Favourite Shops</label>
              <app-form-multi-select
                formControlName="favouriteShopIds"
                placeholder="Select favourite shops"
                [options]="favouriteShopSelectOptions()"
              />
            </div>
            <div class="form-group">
              <label>Birthday</label>
              <div class="form-row">
                <input data-testid="profile-birthday-month" class="form-input" type="number" formControlName="birthdayMonth" placeholder="Month" />
                <input data-testid="profile-birthday-day" class="form-input" type="number" formControlName="birthdayDay" placeholder="Day" />
                <input data-testid="profile-birthday-year" class="form-input" type="number" formControlName="birthdayYear" placeholder="Year" />
              </div>
              @if (user()?.birthdayEditable === false) {
                <p class="text-muted" data-testid="birthday-cooldown">Birthday can be changed once per year.</p>
              }
            </div>
            <div class="form-actions">
              <button type="submit" class="btn btn-primary" [disabled]="form.invalid">Save</button>
              <button type="button" class="btn btn-secondary" (click)="editing.set(false)">Cancel</button>
            </div>
          </form>
        </div>
      } @else {
        <div class="card" style="max-width:600px">
          <div style="display:grid;gap:1rem">
            <div>
              <span class="text-muted" style="font-size:0.75rem;display:block">Name</span>
              <span style="color:#fff">{{ user()!.name }}</span>
            </div>
            <div>
              <span class="text-muted" style="font-size:0.75rem;display:block">Username</span>
              <span style="color:#fff">{{ user()!.username }}</span>
            </div>
            <div>
              <span class="text-muted" style="font-size:0.75rem;display:block">Account Type</span>
              <span class="badge badge-role">{{ user()!.userType }}</span>
            </div>
            <div>
              <span class="text-muted" style="font-size:0.75rem;display:block">Roles</span>
              @for (role of user()!.roles; track role.id) {
                <span class="badge badge-role" style="margin-right:0.25rem">{{ role.name }}</span>
              } @empty {
                <span class="text-muted">None</span>
              }
            </div>
            <div>
              <span class="text-muted" style="font-size:0.75rem;display:block">Favourite Shops</span>
              @for (shop of user()!.favouriteShops; track shop.id) {
                <span class="badge badge-pending" style="margin-right:0.25rem">{{ shop.name }}</span>
              } @empty {
                <span class="text-muted">None</span>
              }
            </div>
            <div>
              <span class="text-muted" style="font-size:0.75rem;display:block">Birthday</span>
              <span data-testid="birthday-display">{{ birthdayLabel() }}</span>
            </div>
            <section data-testid="link-card">
              <span class="text-muted" style="font-size:0.75rem;display:block">Link a stamp card</span>
              <form [formGroup]="linkForm" (ngSubmit)="linkCard()">
                <input class="form-input" data-testid="link-holder-id" formControlName="holderId" placeholder="Holder id" />
                <input class="form-input" data-testid="link-auth-token" formControlName="authenticationToken" placeholder="Card code" />
                <button type="submit" class="btn btn-secondary" data-testid="link-card-submit">Link card</button>
              </form>
              @if (linkMessage()) {
                <p data-testid="link-card-message">{{ linkMessage() }}</p>
              }
              @if (linkError()) {
                <p class="error-message" data-testid="link-card-error">{{ linkError() }}</p>
              }
            </section>
            <div>
              <a routerLink="/privacy-policy">Privacy Policy</a>
              ·
              <a routerLink="/terms-of-service">Terms of Service</a>
            </div>
          </div>
        </div>
      }
    </div>
  `,
})
export class ProfileComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly profileService = inject(ProfileService);
  private readonly userService = inject(UserService);
  private readonly shopService = inject(ShopService);
  private readonly retentionService = inject(RetentionService);

  readonly user = signal<UserProfileResponseDto | null>(null);
  readonly allShops = signal<ShopSummaryDto[]>([]);
  readonly favouriteShopSelectOptions = computed((): FormSelectOption[] =>
    this.allShops().map(s => ({ value: s.id, label: s.name })),
  );
  readonly loading = signal(true);
  readonly editing = signal(false);
  readonly errorMessage = signal('');

  readonly form = this.fb.nonNullable.group({
    name: ['', Validators.required],
    username: ['', [Validators.required, Validators.pattern(/^[a-zA-Z0-9_]{3,30}$/)]],
    favouriteShopIds: [[] as string[]],
    birthdayMonth: [''],
    birthdayDay: [''],
    birthdayYear: [''],
  });

  readonly linkForm = this.fb.nonNullable.group({
    holderId: [''],
    authenticationToken: [''],
  });
  readonly linkMessage = signal('');
  readonly linkError = signal('');

  ngOnInit(): void {
    this.profileService.getProfile().subscribe({
      next: (user) => {
        this.user.set(user);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
    this.shopService.getAll().subscribe(shops => this.allShops.set(shops));
  }

  startEdit(): void {
    const u = this.user();
    if (!u) return;
    this.editing.set(true);
    this.form.patchValue({
      name: u.name,
      username: u.username,
      favouriteShopIds: u.favouriteShops?.map(s => s.id) ?? [],
      birthdayMonth: u.birthday ? String(u.birthday.month) : '',
      birthdayDay: u.birthday ? String(u.birthday.day) : '',
      birthdayYear: u.birthday?.year ? String(u.birthday.year) : '',
    });
    const locked = u.birthdayEditable === false;
    if (locked) {
      this.form.controls.birthdayMonth.disable();
      this.form.controls.birthdayDay.disable();
      this.form.controls.birthdayYear.disable();
    } else {
      this.form.controls.birthdayMonth.enable();
      this.form.controls.birthdayDay.enable();
      this.form.controls.birthdayYear.enable();
    }
  }

  onSubmit(): void {
    if (this.form.invalid) return;
    const u = this.user();
    if (!u) return;
    this.errorMessage.set('');

    const val = this.form.getRawValue();
    const birthday = val.birthdayMonth && val.birthdayDay
      ? {
          month: Number(val.birthdayMonth),
          day: Number(val.birthdayDay),
          ...(val.birthdayYear ? { year: Number(val.birthdayYear) } : {}),
        }
      : undefined;
    const saveBirthday = this.user()?.birthdayEditable !== false && birthday
      ? this.profileService.updateProfile({ birthday })
      : this.profileService.updateProfile({ name: val.name });

    saveBirthday.subscribe({
      next: (updated) => this.user.set(updated),
      error: (err) => {
        this.errorMessage.set(err.error?.message ?? 'Birthday could not be updated.');
      },
    });

    this.userService.update(u.id, {
      name: val.name,
      username: val.username,
      email: u.email,
      userType: u.userType,
      roleIds: u.roles.map(r => r.id),
      favouriteShopIds: val.favouriteShopIds,
    }).subscribe({
      next: () => {
        this.editing.set(false);
        this.profileService.getProfile().subscribe(user => this.user.set(user));
      },
      error: (err) => {
        this.errorMessage.set(err.error?.message ?? 'Update failed.');
      },
    });
  }

  birthdayLabel(): string {
    const birthday = this.user()?.birthday;
    if (!birthday) return 'Not set';
    return birthday.year
      ? `${birthday.month}/${birthday.day}/${birthday.year}`
      : `${birthday.month}/${birthday.day}`;
  }

  linkCard(): void {
    const { holderId, authenticationToken } = this.linkForm.getRawValue();
    this.linkMessage.set('');
    this.linkError.set('');
    this.retentionService.linkCard(holderId, authenticationToken).subscribe({
      next: () => this.linkMessage.set('Stamp card linked.'),
      error: (err) => this.linkError.set(err.error?.message ?? 'Could not link this card.'),
    });
  }
}
