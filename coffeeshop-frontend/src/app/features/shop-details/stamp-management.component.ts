import {
  ChangeDetectionStrategy,
  Component,
  inject,
  input,
  OnInit,
  signal,
} from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { StampEventDto, StampService } from '../../services/stamp.service';
import { RetentionService } from '../../services/retention.service';

@Component({
  selector: 'app-stamp-management',
  standalone: true,
  imports: [ReactiveFormsModule],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="stamp-management">
      <h3>Stamp card program</h3>
      <p class="hint">Wallet stamp cards for regulars. Customers enroll at the URL below — no Find app required.</p>
      <p class="enroll-url" data-testid="enroll-url">{{ enrollUrl() }}</p>

      <form [formGroup]="form" (ngSubmit)="saveProgram()" class="form-card">
        <div class="form-group">
          <label for="stamps-required">Stamps required</label>
          <input id="stamps-required" type="number" class="form-input" formControlName="stampsRequired" min="2" />
          @if (form.controls.stampsRequired.invalid && form.controls.stampsRequired.touched) {
            <p class="form-error" data-testid="stamps-required-error">Must be at least 2</p>
          }
        </div>
        <label class="checkbox">
          <input type="checkbox" formControlName="active" />
          Active
        </label>
        <button type="submit" class="btn btn-primary" data-testid="save-program" [disabled]="form.invalid || saving()">
          {{ saving() ? 'Saving…' : 'Save program' }}
        </button>
        @if (saveMessage()) {
          <p data-testid="save-message">{{ saveMessage() }}</p>
        }
        @if (saveError()) {
          <p class="form-error">{{ saveError() }}</p>
        }
      </form>

      <section class="counter">
        <h4>Counter</h4>
        <input
          class="form-input"
          data-testid="serial-input"
          placeholder="Scan or enter card serial"
          [value]="serial()"
          (input)="serial.set($any($event.target).value)"
        />
        <div class="row">
          <button type="button" class="btn btn-primary" data-testid="stamp-btn" (click)="doStamp()">Stamp</button>
          <button type="button" class="btn btn-secondary" data-testid="redeem-btn" (click)="doRedeem()">Redeem</button>
        </div>
        @if (counterMessage()) {
          <p data-testid="counter-message">{{ counterMessage() }}</p>
        }
        @if (counterError()) {
          <p class="form-error" data-testid="counter-error">{{ counterError() }}</p>
        }
      </section>

      <section class="counter" data-testid="retention-redeem">
        <h4>Retention offer</h4>
        <input
          class="form-input"
          data-testid="offer-id-input"
          placeholder="Offer id"
          [value]="offerId()"
          (input)="offerId.set($any($event.target).value)"
        />
        <button type="button" class="btn btn-primary" data-testid="redeem-offer-btn" (click)="redeemOffer()">Redeem offer</button>
        @if (offerMessage()) {
          <p data-testid="offer-message">{{ offerMessage() }}</p>
        }
        @if (offerError()) {
          <p class="form-error" data-testid="offer-error">{{ offerError() }}</p>
        }
      </section>

      <section class="activity">
        <h4>Recent activity</h4>
        <ul data-testid="activity-list">
          @for (event of activity(); track event.id) {
            <li>{{ event.eventType }} · {{ event.stampCardId }} · {{ event.createdAt }}</li>
          }
        </ul>
      </section>
    </div>
  `,
  styles: [`
    .stamp-management { max-width: 36rem; display: grid; gap: 1.25rem; }
    .hint { color: #9ca3af; font-size: 0.875rem; }
    .enroll-url { font-family: ui-monospace, monospace; word-break: break-all; }
    .form-card, .counter, .activity { border: 1px solid #374151; border-radius: 0.75rem; padding: 1rem; }
    .form-group { margin-bottom: 0.75rem; }
    .form-input { width: 100%; padding: 0.5rem; }
    .row { display: flex; gap: 0.5rem; margin-top: 0.75rem; }
    .form-error { color: #f87171; font-size: 0.8125rem; }
    .checkbox { display: flex; gap: 0.5rem; align-items: center; margin-bottom: 0.75rem; }
  `],
})
export class StampManagementComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly stampService = inject(StampService);
  private readonly retentionService = inject(RetentionService);

  readonly shopId = input.required<string>();
  readonly saving = signal(false);
  readonly saveMessage = signal<string | null>(null);
  readonly saveError = signal<string | null>(null);
  readonly serial = signal('');
  readonly counterMessage = signal<string | null>(null);
  readonly counterError = signal<string | null>(null);
  readonly activity = signal<StampEventDto[]>([]);
  readonly enrollUrl = signal('');
  readonly offerId = signal('');
  readonly offerMessage = signal<string | null>(null);
  readonly offerError = signal<string | null>(null);

  readonly form = this.fb.nonNullable.group({
    stampsRequired: [8, [Validators.required, Validators.min(2)]],
    active: [true],
  });

  ngOnInit(): void {
    const id = this.shopId();
    this.enrollUrl.set(this.stampService.enrollUrlForShop(id));
    this.stampService.getProgram(id).subscribe({
      next: (program) => this.form.patchValue({
        stampsRequired: program.stampsRequired,
        active: program.active,
      }),
      error: () => undefined,
    });
    this.reloadActivity();
  }

  saveProgram(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) {
      return;
    }
    this.saving.set(true);
    this.saveError.set(null);
    this.saveMessage.set(null);
    const value = this.form.getRawValue();
    this.stampService.upsertProgram(this.shopId(), value).subscribe({
      next: () => {
        this.saving.set(false);
        this.saveMessage.set('Saved');
      },
      error: () => {
        this.saving.set(false);
        this.saveError.set('Failed to save stamp program');
      },
    });
  }

  doStamp(): void {
    this.counterError.set(null);
    this.counterMessage.set(null);
    this.stampService.stamp(this.shopId(), this.serial()).subscribe({
      next: () => {
        this.counterMessage.set('Stamp added');
        this.reloadActivity();
      },
      error: (err) => {
        this.counterError.set(err?.error?.message || 'Stamp failed');
      },
    });
  }

  doRedeem(): void {
    this.counterError.set(null);
    this.counterMessage.set(null);
    this.stampService.redeem(this.shopId(), this.serial()).subscribe({
      next: () => {
        this.counterMessage.set('Redeemed');
        this.reloadActivity();
      },
      error: (err) => {
        this.counterError.set(err?.error?.message || 'Redeem failed');
      },
    });
  }

  redeemOffer(): void {
    this.offerError.set(null);
    this.offerMessage.set(null);
    this.retentionService.redeemOffer(this.shopId(), this.offerId()).subscribe({
      next: () => this.offerMessage.set('Offer redeemed'),
      error: (err) => this.offerError.set(err?.error?.message || 'Offer redeem failed'),
    });
  }

  private reloadActivity(): void {
    this.stampService.getActivity(this.shopId()).subscribe({
      next: (events) => this.activity.set(events),
      error: () => this.activity.set([]),
    });
  }
}
