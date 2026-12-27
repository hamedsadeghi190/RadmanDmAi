import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export interface InstagramMessage {
 id:string; accountId:string; accountUsername:string; externalMessageId:string; senderId:string;
 text:string; sentAt:string|null; status:string; attachmentCount:number;
}
@Injectable({providedIn:'root'})
export class MessagesService {
 constructor(private readonly http:HttpClient){}
 list(limit=50,offset=0):Promise<{items:InstagramMessage[];pagination:{limit:number;offset:number;total:number}}>{
  const params=new HttpParams().set('limit',limit).set('offset',offset);
  return firstValueFrom(this.http.get<{items:InstagramMessage[];pagination:{limit:number;offset:number;total:number}}>('/api/v1/messages',{params}));
 }
}