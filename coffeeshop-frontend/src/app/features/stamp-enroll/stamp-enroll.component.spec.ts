import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute } from '@angular/router';
import { of } from 'rxjs';
import { StampService } from '../../services/stamp.service';
import { StampEnrollComponent } from './stamp-enroll.component';

describe('StampEnrollComponent', () => {
  let fixture: ComponentFixture<StampEnrollComponent>;
  let getPublicProgram: ReturnType<typeof vi.fn>;

  beforeEach(async () => {
    getPublicProgram = vi.fn();
    await TestBed.configureTestingModule({
      imports: [StampEnrollComponent],
      providers: [
        {
          provide: StampService,
          useValue: { getPublicProgram, enroll: vi.fn() },
        },
        { provide: ActivatedRoute, useValue: { snapshot: { paramMap: { get: () => 'shop-1' } } } },
      ],
    }).compileComponents();
  });

  it('shows add CTAs when program is available', () => {
    getPublicProgram.mockReturnValue(of({ available: true, active: true, stampsRequired: 8 }));
    fixture = TestBed.createComponent(StampEnrollComponent);
    fixture.detectChanges();
    const el: HTMLElement = fixture.nativeElement;
    expect(el.querySelector('[data-testid="apple-cta"]')).toBeTruthy();
    expect(el.querySelector('[data-testid="google-cta"]')).toBeTruthy();
    expect(el.querySelector('[data-testid="unavailable"]')).toBeNull();
  });

  it('shows unavailable when program is inactive', () => {
    getPublicProgram.mockReturnValue(of({ available: false, message: 'Stamp program unavailable' }));
    fixture = TestBed.createComponent(StampEnrollComponent);
    fixture.detectChanges();
    const el: HTMLElement = fixture.nativeElement;
    expect(el.querySelector('[data-testid="unavailable"]')?.textContent).toContain('unavailable');
    expect(el.querySelector('[data-testid="apple-cta"]')).toBeNull();
  });
});
