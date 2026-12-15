import { inject, Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';

export interface CampaignSendResult {
  campaignId: string;
  notifiedUsers: number;
  offersCreated: number;
}

@Injectable({ providedIn: 'root' })
export class RetentionService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/api/v2`;

  sendCampaign(shopId: string, body: { message: string; perkTitle?: string; expiresAt?: string }): Observable<CampaignSendResult> {
    return this.http.post<CampaignSendResult>(`${this.base}/shop/${shopId}/retention/campaigns`, body);
  }

  redeemOffer(shopId: string, offerId: string): Observable<unknown> {
    return this.http.post(`${this.base}/shop/${shopId}/retention/offers/${offerId}/redeem`, {});
  }

  linkCard(holderId: string, authenticationToken: string): Observable<{ linked: boolean }> {
    return this.http.post<{ linked: boolean }>(`${this.base}/stamp/link`, { holderId, authenticationToken });
  }
}
