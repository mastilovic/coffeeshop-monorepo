import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { RegisterComponent } from './register.component';
import { AuthService } from '../../services/auth.service';
import { ProfileService } from '../../services/profile.service';

describe('RegisterComponent brand', () => {
  let fixture: ComponentFixture<RegisterComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [RegisterComponent],
      providers: [
        provideRouter([]),
        { provide: AuthService, useValue: { register: vi.fn(() => of({})) } },
        { provide: ProfileService, useValue: { getProfile: vi.fn(() => of({})) } },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(RegisterComponent);
    fixture.detectChanges();
  });

  it('shows the Find register subtitle', () => {
    const subtitle = fixture.nativeElement.querySelector('.auth-subtitle') as HTMLElement;
    expect(subtitle.textContent?.trim()).toBe('Join Find today');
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


  it('sends an optional birthday and omits it when blank', async () => {
    const registerAndLogin = vi.fn(() => of({ access_token: 't' }));
    TestBed.resetTestingModule();
    await TestBed.configureTestingModule({
      imports: [RegisterComponent],
      providers: [
        provideRouter([]),
        { provide: AuthService, useValue: { registerAndLogin } },
        { provide: ProfileService, useValue: { getProfile: vi.fn(() => of({})) } },
      ],
    }).compileComponents();
    fixture = TestBed.createComponent(RegisterComponent);
    fixture.detectChanges();
    fixture.componentInstance.form.setValue({
      name: 'Ada',
      username: 'ada_lovelace',
      email: 'ada@example.com',
      password: 'secret1',
      role: 'customer',
      birthdayMonth: '3',
      birthdayDay: '14',
      birthdayYear: '1990',
    });
    fixture.componentInstance.onSubmit();
    expect(registerAndLogin).toHaveBeenCalledWith(
      'Ada', 'ada_lovelace', 'ada@example.com', 'secret1', 'customer',
      { month: 3, day: 14, year: 1990 },
    );

    registerAndLogin.mockClear();
    fixture.componentInstance.form.patchValue({ birthdayMonth: '', birthdayDay: '', birthdayYear: '' });
    fixture.componentInstance.onSubmit();
    expect(registerAndLogin).toHaveBeenCalledWith(
      'Ada', 'ada_lovelace', 'ada@example.com', 'secret1', 'customer',
      undefined,
    );
  });
});
