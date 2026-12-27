import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export interface ProcessingJob { id:string; messageId:string|null; status:string; attempts:number; maxAttempts:number; lastError:string|null; createdAt:string; updatedAt:string; finishedAt:string|null; }
@Injectable({providedIn:'root'})
export class JobsService {
 constructor(private readonly http:HttpClient){}
 list():Promise<{items:ProcessingJob[];pagination:{limit:number;offset:number;total:number}}>{const params=new HttpParams().set('limit',100);return firstValueFrom(this.http.get<{items:ProcessingJob[];pagination:{limit:number;offset:number;total:number}}>('/api/v1/jobs',{params}));}
 async retry(id:string):Promise<void>{await firstValueFrom(this.http.post<void>(`/api/v1/jobs/${encodeURIComponent(id)}/retry`,{}));}
 async cancel(id:string):Promise<void>{await firstValueFrom(this.http.post<void>(`/api/v1/jobs/${encodeURIComponent(id)}/cancel`,{}));}
}