import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of, throwError } from 'rxjs';
import { ProfileComponent } from './profile.component';
import { ProfileService } from '../../services/profile.service';
import { UserService } from '../../services/user.service';
import { ShopService } from '../../services/shop.service';
import { RetentionService } from '../../services/retention.service';
import { UserProfileResponseDto } from '../../models/user.model';

describe('ProfileComponent privacy link', () => {
  let fixture: ComponentFixture<ProfileComponent>;

  const profile: UserProfileResponseDto = {
    id: 'user-1',
    name: 'Ada',
    username: 'ada',
    email: 'ada@example.com',
    userType: 'CUSTOMER',
    roles: [],
    favouriteShops: [],
    reviews: [],
    reservations: [],
  };

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ProfileComponent],
      providers: [
        provideRouter([]),
        { provide: ProfileService, useValue: { getProfile: vi.fn(() => of(profile)), updateProfile: vi.fn(() => of(profile)) } },
        { provide: UserService, useValue: { update: vi.fn() } },
        { provide: ShopService, useValue: { getAll: vi.fn(() => of([])) } },
        { provide: RetentionService, useValue: { linkCard: vi.fn(() => of({ linked: true })) } },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(ProfileComponent);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
  });

  it('links to the privacy policy', () => {
    const link = fixture.nativeElement.querySelector('a[href="/privacy-policy"]') as HTMLAnchorElement | null;
    expect(link).toBeTruthy();
    expect(link!.textContent?.toLowerCase()).toContain('privacy');
  });

  it('links to the terms of service', () => {
    const link = fixture.nativeElement.querySelector('a[href="/terms-of-service"]') as HTMLAnchorElement | null;
    expect(link).toBeTruthy();
    expect(link!.textContent?.toLowerCase()).toContain('terms');
  });


  it('shows an unset birthday and links a card', () => {
    expect(fixture.nativeElement.querySelector('[data-testid="birthday-display"]').textContent).toContain('Not set');
    fixture.componentInstance.linkForm.setValue({ holderId: 'holder-1', authenticationToken: 'secret' });
    fixture.componentInstance.linkCard();
    fixture.detectChanges();
    const retention = TestBed.inject(RetentionService) as unknown as { linkCard: ReturnType<typeof vi.fn> };
    expect(retention.linkCard).toHaveBeenCalledWith('holder-1', 'secret');
    expect(fixture.nativeElement.querySelector('[data-testid="link-card-message"]').textContent).toContain('linked');
  });
});

describe('ProfileComponent birthday cooldown', () => {
  it('disables birthday edits and shows the cooldown error', async () => {
    TestBed.resetTestingModule();
    const locked = {
      id: 'user-1',
      name: 'Ada',
      username: 'ada',
      email: 'ada@example.com',
      userType: 'CUSTOMER' as const,
      roles: [],
      favouriteShops: [],
      reviews: [],
      reservations: [],
      birthday: { month: 5, day: 1 },
      birthdayEditable: false,
    };
    const updateProfile = vi.fn(() => throwError(() => ({ error: { message: 'Birthday can be changed once per year' } })));
    await TestBed.configureTestingModule({
      imports: [ProfileComponent],
      providers: [
        provideRouter([]),
        { provide: ProfileService, useValue: { getProfile: vi.fn(() => of(locked)), updateProfile } },
        { provide: UserService, useValue: { update: vi.fn(() => of({})) } },
        { provide: ShopService, useValue: { getAll: vi.fn(() => of([])) } },
        { provide: RetentionService, useValue: { linkCard: vi.fn() } },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(ProfileComponent);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('[data-testid="birthday-display"]').textContent).toContain('5/1');
    (fixture.nativeElement.querySelector('button') as HTMLButtonElement).click();
    fixture.detectChanges();
    const month = fixture.nativeElement.querySelector('[data-testid="profile-birthday-month"]') as HTMLInputElement;
    expect(month.disabled).toBe(true);
    expect(fixture.nativeElement.querySelector('[data-testid="birthday-cooldown"]').textContent).toContain('once per year');
  });
});
