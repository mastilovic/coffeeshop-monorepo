import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { StampEnrollResponse, StampService } from '../../services/stamp.service';

@Component({
  selector: 'app-stamp-enroll',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <main class="enroll-page">
      <h1>Stamp card</h1>
      @if (loading()) {
        <p>Loading…</p>
      } @else if (!available()) {
        <p class="unavailable" data-testid="unavailable">{{ message() || 'Stamp program unavailable' }}</p>
      } @else {
        <p data-testid="available-hint">Add this cafe's stamp card to your phone wallet.</p>
        <div class="actions">
          @if (enrolled()?.applePassUrl) {
            <a class="btn" data-testid="apple-cta" [href]="apiBase + enrolled()!.applePassUrl">Add to Apple Wallet</a>
          } @else {
            <button type="button" class="btn" data-testid="apple-cta" (click)="enroll()">Add to Apple Wallet</button>
          }
          @if (enrolled()?.googleSaveUrl) {
            <a class="btn" data-testid="google-cta" [href]="apiBase + enrolled()!.googleSaveUrl">Add to Google Wallet</a>
          } @else {
            <button type="button" class="btn" data-testid="google-cta" (click)="enroll()">Add to Google Wallet</button>
          }
        </div>
        @if (error()) {
          <p class="error">{{ error() }}</p>
        }
      }
    </main>
  `,
  styles: [`
    .enroll-page { max-width: 28rem; margin: 3rem auto; padding: 1.5rem; font-family: system-ui, sans-serif; }
    .actions { display: flex; flex-direction: column; gap: 0.75rem; margin-top: 1.25rem; }
    .btn { display: inline-block; text-align: center; padding: 0.75rem 1rem; background: #1f2937; color: #fff; border-radius: 0.5rem; text-decoration: none; border: 0; cursor: pointer; }
    .unavailable, .error { color: #b91c1c; }
  `],
})
export class StampEnrollComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly stampService = inject(StampService);

  readonly apiBase = '';
  readonly loading = signal(true);
  readonly available = signal(false);
  readonly message = signal<string | null>(null);
  readonly enrolled = signal<StampEnrollResponse | null>(null);
  readonly error = signal<string | null>(null);
  private shopId = '';

  ngOnInit(): void {
    this.shopId = this.route.snapshot.paramMap.get('shopId') ?? '';
    this.stampService.getPublicProgram(this.shopId).subscribe({
      next: (status) => {
        this.available.set(!!status.available && status.active !== false);
        this.message.set(status.message ?? null);
        this.loading.set(false);
      },
      error: () => {
        this.available.set(false);
        this.message.set('Stamp program unavailable');
        this.loading.set(false);
      },
    });
  }

  enroll(): void {
    this.error.set(null);
    this.stampService.enroll(this.shopId).subscribe({
      next: (res) => this.enrolled.set(res),
      error: () => this.error.set('Could not enroll stamp card'),
    });
  }
}
