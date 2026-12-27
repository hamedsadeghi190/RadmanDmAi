import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export interface DashboardOverview {
  connectedAccounts: number;
  messages: number;
  messagesWithMediaLinks: number;
  mediaFiles: number;
  images: number;
  videos: number;
  activeJobs: number;
  failedJobs: number;
  storageBytes: number;
}

@Injectable({ providedIn: 'root' })
export class DashboardService {
  constructor(private readonly http: HttpClient) {}
  getOverview(): Promise<DashboardOverview> {
    return firstValueFrom(this.http.get<DashboardOverview>('/api/v1/dashboard/overview'));
  }
}