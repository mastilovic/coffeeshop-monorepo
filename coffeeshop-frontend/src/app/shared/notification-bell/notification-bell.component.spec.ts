import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { of } from 'rxjs';
import { NotificationBellComponent } from './notification-bell.component';
import { NotificationService } from '../../services/notification.service';

describe('NotificationBellComponent', () => {
  let fixture: ComponentFixture<NotificationBellComponent>;
  const list = vi.fn(() => of({
    unreadCount: 2,
    notifications: [
      { id: 'n1', type: 'CAMPAIGN', title: 'Pasta night', body: 'Tonight only', deepLink: '/notifications/n1', read: false, createdAt: '2026-12-02T10:00:00Z' },
      { id: 'n2', type: 'BIRTHDAY', title: 'Happy birthday — first drink on us', body: 'Happy birthday — first drink on us', deepLink: '/retention/offers/o1', read: true, createdAt: '2026-12-01T10:00:00Z' },
    ],
  }));
  const markRead = vi.fn(() => of(undefined));
  const markAllRead = vi.fn(() => of(undefined));

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [NotificationBellComponent],
      providers: [
        provideRouter([]),
        {
          provide: NotificationService,
          useValue: {
            unreadCount: vi.fn(() => of({ unreadCount: 2 })),
            list,
            markRead,
            markAllRead,
          },
        },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(NotificationBellComponent);
    fixture.detectChanges();
  });

  it('shows the unread badge and lists notifications', () => {
    const badge = fixture.nativeElement.querySelector('[data-testid="notification-badge"]') as HTMLElement;
    expect(badge.textContent?.trim()).toBe('2');

    (fixture.nativeElement.querySelector('[data-testid="notification-bell"]') as HTMLButtonElement).click();
    fixture.detectChanges();

    const panel = fixture.nativeElement.querySelector('[data-testid="notification-list"]') as HTMLElement;
    expect(panel.textContent).toContain('Pasta night');
  });

  it('marks an item read', () => {
    const router = TestBed.inject(Router);
    vi.spyOn(router, 'navigateByUrl').mockResolvedValue(true);
    (fixture.nativeElement.querySelector('[data-testid="notification-bell"]') as HTMLButtonElement).click();
    fixture.detectChanges();
    const item = fixture.nativeElement.querySelector('.bell__item') as HTMLButtonElement;
    item.click();
    expect(markRead).toHaveBeenCalledWith('n1');
  });
});
