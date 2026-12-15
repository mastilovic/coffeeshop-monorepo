import { Component, inject, signal, OnInit, ChangeDetectionStrategy } from '@angular/core';
import { Router } from '@angular/router';
import { NotificationItem, NotificationService } from '../../services/notification.service';

@Component({
  selector: 'app-notification-bell',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="bell">
      <button type="button" class="bell__button" data-testid="notification-bell" (click)="toggle()" aria-label="Notifications">
        &#128276;
        @if (unread() > 0) {
          <span class="bell__badge" data-testid="notification-badge">{{ unread() }}</span>
        }
      </button>
      @if (open()) {
        <div class="bell__panel" data-testid="notification-list">
          @if (items().length === 0) {
            <p class="bell__empty">No notifications yet.</p>
          } @else {
            <ul>
              @for (item of items(); track item.id) {
                <li>
                  <button type="button" class="bell__item" [class.unread]="!item.read" (click)="openItem(item)">
                    <span>{{ item.title }}</span>
                  </button>
                </li>
              }
            </ul>
            <button type="button" data-testid="mark-all-read" (click)="markAll()">Mark all read</button>
          }
        </div>
      }
    </div>
  `,
  styles: [`
    .bell { position: relative; }
    .bell__button { background: transparent; border: 0; color: #fff; cursor: pointer; font-size: 1.1rem; }
    .bell__badge {
      background: #e11d48;
      border-radius: 999px;
      color: #fff;
      font-size: 0.7rem;
      margin-left: 0.25rem;
      padding: 0.1rem 0.35rem;
    }
    .bell__panel {
      background: #1a1a2e;
      border: 1px solid #2a2a3e;
      min-width: 16rem;
      padding: 0.75rem;
      position: absolute;
      right: 0;
      top: 2rem;
      z-index: 20;
    }
    .bell__item { background: transparent; border: 0; color: #fff; cursor: pointer; text-align: left; width: 100%; }
    .bell__item.unread { font-weight: 700; }
    .bell__empty { color: #9ca3af; margin: 0; }
  `],
})
export class NotificationBellComponent implements OnInit {
  private readonly notifications = inject(NotificationService);
  private readonly router = inject(Router);

  readonly open = signal(false);
  readonly unread = signal(0);
  readonly items = signal<NotificationItem[]>([]);

  ngOnInit(): void {
    this.notifications.unreadCount().subscribe({
      next: (res) => this.unread.set(res.unreadCount),
      error: () => this.unread.set(0),
    });
  }

  toggle(): void {
    this.open.update(value => !value);
    if (this.open()) {
      this.notifications.list().subscribe({
        next: (res) => {
          this.items.set(res.notifications);
          this.unread.set(res.unreadCount);
        },
      });
    }
  }

  openItem(item: NotificationItem): void {
    this.notifications.markRead(item.id).subscribe({
      next: () => {
        this.items.update(rows => rows.map(row => row.id === item.id ? { ...row, read: true } : row));
        this.unread.update(count => Math.max(0, count - (item.read ? 0 : 1)));
        if (item.deepLink) {
          void this.router.navigateByUrl(item.deepLink);
        }
      },
    });
  }

  markAll(): void {
    this.notifications.markAllRead().subscribe({
      next: () => {
        this.items.update(rows => rows.map(row => ({ ...row, read: true })));
        this.unread.set(0);
      },
    });
  }
}
