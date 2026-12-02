import { inject, Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';

export interface StampProgramDto {
  id?: string;
  shopId?: string;
  stampsRequired: number;
  active: boolean;
}

export interface StampEventDto {
  id: string;
  stampCardId: string;
  shopId: string;
  eventType: string;
  actorUserId?: string;
  createdAt: string;
}

export interface PublicStampProgramStatus {
  available: boolean;
  active?: boolean;
  stampsRequired?: number;
  enrollUrl?: string;
  issuanceEnabled?: boolean;
  message?: string;
}

export interface StampEnrollResponse {
  cardId: string;
  serial: string;
  stampsCount: number;
  stampsRequired: number;
  holderId: string;
  authenticationToken: string;
  issuanceEnabled: boolean;
  applePassUrl?: string;
  googleSaveUrl?: string;
}

@Injectable({ providedIn: 'root' })
export class StampService {
  private readonly http = inject(HttpClient);
  private readonly api = `${environment.apiUrl}/api/v2`;

  getProgram(shopId: string): Observable<StampProgramDto> {
    return this.http.get<StampProgramDto>(`${this.api}/shop/${shopId}/stamp-program`);
  }

  upsertProgram(shopId: string, body: StampProgramDto): Observable<StampProgramDto> {
    return this.http.put<StampProgramDto>(`${this.api}/shop/${shopId}/stamp-program`, body);
  }

  stamp(shopId: string, serial: string): Observable<unknown> {
    return this.http.post(`${this.api}/shop/${shopId}/stamp/stamp`, { serial });
  }

  redeem(shopId: string, serial: string): Observable<unknown> {
    return this.http.post(`${this.api}/shop/${shopId}/stamp/redeem`, { serial });
  }

  getActivity(shopId: string): Observable<StampEventDto[]> {
    return this.http.get<StampEventDto[]>(`${this.api}/shop/${shopId}/stamp/activity`);
  }

  getPublicProgram(shopId: string): Observable<PublicStampProgramStatus> {
    return this.http.get<PublicStampProgramStatus>(`${this.api}/public/shops/${shopId}/stamp-program`);
  }

  enroll(shopId: string): Observable<StampEnrollResponse> {
    return this.http.post<StampEnrollResponse>(`${this.api}/public/shops/${shopId}/stamp/enroll`, {});
  }

  enrollUrlForShop(shopId: string): string {
    return `/enroll/stamp/${shopId}`;
  }
}
