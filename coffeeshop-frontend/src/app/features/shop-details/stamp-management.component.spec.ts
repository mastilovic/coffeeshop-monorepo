import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of, throwError } from 'rxjs';
import { StampService } from '../../services/stamp.service';
import { RetentionService } from '../../services/retention.service';
import { StampManagementComponent } from './stamp-management.component';

describe('StampManagementComponent', () => {
  let fixture: ComponentFixture<StampManagementComponent>;
  let getProgram: ReturnType<typeof vi.fn>;
  let upsertProgram: ReturnType<typeof vi.fn>;
  let stamp: ReturnType<typeof vi.fn>;
  let redeem: ReturnType<typeof vi.fn>;
  let getActivity: ReturnType<typeof vi.fn>;
  let enrollUrlForShop: ReturnType<typeof vi.fn>;

  beforeEach(async () => {
    getProgram = vi.fn().mockReturnValue(of({ stampsRequired: 8, active: true }));
    upsertProgram = vi.fn().mockReturnValue(of({ stampsRequired: 8, active: true }));
    stamp = vi.fn().mockReturnValue(of({ stampsCount: 1 }));
    redeem = vi.fn().mockReturnValue(of({}));
    getActivity = vi.fn().mockReturnValue(
      of([
        { id: '1', stampCardId: 'c1', shopId: 'shop-1', eventType: 'STAMP', createdAt: '2026-01-01T10:00:00Z' },
        { id: '2', stampCardId: 'c1', shopId: 'shop-1', eventType: 'REDEEM', createdAt: '2026-01-01T11:00:00Z' },
      ]),
    );
    enrollUrlForShop = vi.fn().mockReturnValue('/enroll/stamp/shop-1');

    await TestBed.configureTestingModule({
      imports: [StampManagementComponent],
      providers: [
        {
          provide: StampService,
          useValue: { getProgram, upsertProgram, stamp, redeem, getActivity, enrollUrlForShop },
        },
        {
          provide: RetentionService,
          useValue: { redeemOffer: vi.fn(() => of({ status: 'REDEEMED' })) },
        },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(StampManagementComponent);
    fixture.componentRef.setInput('shopId', 'shop-1');
    fixture.detectChanges();
  });

  it('shows enroll URL matching public path', () => {
    const el: HTMLElement = fixture.nativeElement;
    expect(el.querySelector('[data-testid="enroll-url"]')?.textContent).toContain('/enroll/stamp/shop-1');
  });

  it('saves program on valid submit', () => {
    fixture.componentInstance.form.setValue({ stampsRequired: 10, active: true });
    (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>('[data-testid="save-program"]')!.click();
    fixture.detectChanges();
    expect(upsertProgram).toHaveBeenCalledWith('shop-1', { stampsRequired: 10, active: true });
    expect(fixture.nativeElement.querySelector('[data-testid="save-message"]')?.textContent).toContain('Saved');
  });

  it('rejects stampsRequired <= 1 without calling API', () => {
    upsertProgram.mockClear();
    fixture.componentInstance.form.setValue({ stampsRequired: 1, active: true });
    fixture.componentInstance.form.markAllAsTouched();
    fixture.componentInstance.saveProgram();
    fixture.detectChanges();
    expect(upsertProgram).not.toHaveBeenCalled();
    expect(fixture.nativeElement.querySelector('[data-testid="stamps-required-error"]')).toBeTruthy();
  });

  it('stamps and redeems from counter', () => {
    fixture.componentInstance.serial.set('serial-abc');
    (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>('[data-testid="stamp-btn"]')!.click();
    fixture.detectChanges();
    expect(stamp).toHaveBeenCalledWith('shop-1', 'serial-abc');
    expect(fixture.nativeElement.querySelector('[data-testid="counter-message"]')?.textContent).toContain('Stamp');

    (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>('[data-testid="redeem-btn"]')!.click();
    fixture.detectChanges();
    expect(redeem).toHaveBeenCalledWith('shop-1', 'serial-abc');
  });

  it('shows stamp reject error for completed card', () => {
    stamp.mockReturnValue(throwError(() => ({ error: { message: 'Card is complete and must be redeemed first' } })));
    fixture.componentInstance.serial.set('serial-abc');
    fixture.componentInstance.doStamp();
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('[data-testid="counter-error"]')?.textContent).toContain('redeemed');
  });

  it('shows redeem reject error for incomplete card', () => {
    redeem.mockReturnValue(throwError(() => ({ error: { message: 'Card is incomplete and cannot be redeemed' } })));
    fixture.componentInstance.serial.set('serial-abc');
    fixture.componentInstance.doRedeem();
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('[data-testid="counter-error"]')?.textContent).toContain('incomplete');
  });

  it('renders activity events', () => {
    const text = fixture.nativeElement.querySelector('[data-testid="activity-list"]')?.textContent ?? '';
    expect(text).toContain('STAMP');
    expect(text).toContain('REDEEM');
    expect(text).toContain('c1');
  });

  it('redeems a retention offer and shows an error when it is expired', () => {
    const retention = TestBed.inject(RetentionService) as unknown as { redeemOffer: ReturnType<typeof vi.fn> };
    fixture.componentInstance.offerId.set('offer-1');
    fixture.componentInstance.redeemOffer();
    fixture.detectChanges();
    expect(retention.redeemOffer).toHaveBeenCalledWith('shop-1', 'offer-1');
    expect(fixture.nativeElement.querySelector('[data-testid="offer-message"]')?.textContent).toContain('redeemed');

    retention.redeemOffer.mockReturnValue(throwError(() => ({ error: { message: 'Offer is expired' } })));
    fixture.componentInstance.redeemOffer();
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('[data-testid="offer-error"]')?.textContent).toContain('expired');
  });
});
