import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { of } from 'rxjs';
import { routes } from '../../app.routes';
import { AuthService } from '../../services/auth.service';
import { ProfileService } from '../../services/profile.service';

describe('Terms of service public page', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      providers: [
        provideRouter(routes),
        { provide: AuthService, useValue: { isAuthenticated: () => false } },
        { provide: ProfileService, useValue: { getProfile: vi.fn(() => of({})) } },
      ],
    }).compileComponents();
  });

  it('shows Find terms topics at /terms-of-service without auth', async () => {
    const harness = await RouterTestingHarness.create();
    await harness.navigateByUrl('/terms-of-service');

    const router = TestBed.inject(Router);
    expect(router.url).toBe('/terms-of-service');

    const text = harness.routeNativeElement?.textContent ?? '';
    expect(text).toContain('Find');
    expect(text.toLowerCase()).toMatch(/account|acceptable use/);
    expect(text.toLowerCase()).toContain('reservation');
    expect(text.toLowerCase()).toMatch(/billing|subscription/);
    expect(text.toLowerCase()).toMatch(/stamp|loyalty|offer/);
  });

  it('still shows the terms when the visitor is signed in', async () => {
    TestBed.resetTestingModule();
    await TestBed.configureTestingModule({
      providers: [
        provideRouter(routes),
        { provide: AuthService, useValue: { isAuthenticated: () => true } },
        { provide: ProfileService, useValue: { getProfile: vi.fn(() => of({})) } },
      ],
    }).compileComponents();

    const harness = await RouterTestingHarness.create();
    await harness.navigateByUrl('/terms-of-service');

    const router = TestBed.inject(Router);
    expect(router.url).toBe('/terms-of-service');
    expect(harness.routeNativeElement?.textContent ?? '').toContain('Terms of Service');
  });
});
