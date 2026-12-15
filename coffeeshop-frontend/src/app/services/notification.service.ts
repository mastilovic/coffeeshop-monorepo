import { inject, Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';

export interface NotificationItem {
  id: string;
  type: string;
  title: string;
  body: string;
  deepLink: string;
  read: boolean;
  createdAt: string;
}

export interface NotificationListResponse {
  notifications: NotificationItem[];
  unreadCount: number;
}

@Injectable({ providedIn: 'root' })
export class NotificationService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/api/v2/notifications`;

  list(): Observable<NotificationListResponse> {
    return this.http.get<NotificationListResponse>(this.base);
  }

  unreadCount(): Observable<{ unreadCount: number }> {
    return this.http.get<{ unreadCount: number }>(`${this.base}/unread-count`);
  }

  markRead(id: string): Observable<void> {
    return this.http.post<void>(`${this.base}/${id}/read`, {});
  }

  markAllRead(): Observable<void> {
    return this.http.post<void>(`${this.base}/read-all`, {});
  }

  registerDevice(deviceId: string, token: string, platform: 'ios' | 'android'): Observable<void> {
    return this.http.post<void>(`${this.base}/devices`, { deviceId, token, platform });
  }

  unregisterDevice(deviceId: string): Observable<void> {
    return this.http.delete<void>(`${this.base}/devices/${deviceId}`);
  }
}
