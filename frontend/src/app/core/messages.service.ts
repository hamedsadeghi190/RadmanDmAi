import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { AuthService } from './auth.service';

export interface InstagramMessage {
 id:string; accountId:string; accountUsername:string; externalMessageId:string; senderId:string;
 text:string; sentAt:string|null; status:string; attachmentCount:number;
}
type StreamCallbacks = { onMessage:(message:InstagramMessage)=>void; onStatus:(connected:boolean)=>void; };

@Injectable({providedIn:'root'})
export class MessagesService {
 constructor(private readonly http:HttpClient,private readonly auth:AuthService){}
 list(limit=50,offset=0):Promise<{items:InstagramMessage[];pagination:{limit:number;offset:number;total:number}}>{
  const params=new HttpParams().set('limit',limit).set('offset',offset);
  return firstValueFrom(this.http.get<{items:InstagramMessage[];pagination:{limit:number;offset:number;total:number}}>('/api/v1/messages',{params}));
 }
 async connectEvents(callbacks:StreamCallbacks,signal:AbortSignal):Promise<void>{
  let cursor='';let retryDelay=1000;
  while(!signal.aborted){
   if(!this.auth.accessToken()){
    const restored=await this.auth.refreshAccessToken();
    if(!restored||signal.aborted){callbacks.onStatus(false);return;}
   }
   try{
    const headers=new Headers({Authorization:`Bearer ${this.auth.accessToken()??''}`,Accept:'text/event-stream'});
    if(cursor)headers.set('Last-Event-ID',cursor);
    const response=await fetch('/api/v1/messages/events',{method:'GET',headers,credentials:'include',signal,cache:'no-store'});
    if(response.status===401){if(await this.auth.refreshAccessToken())continue;callbacks.onStatus(false);return;}
    if(!response.ok||!response.body)throw new Error('SSE connection failed');
    callbacks.onStatus(true);retryDelay=1000;
    const reader=response.body.getReader();const decoder=new TextDecoder();let buffer='';
    while(!signal.aborted){
     const {value,done}=await reader.read();if(done)break;
     buffer+=decoder.decode(value,{stream:true});
     let boundary=buffer.indexOf('\n\n');
     while(boundary>=0){
      const frame=buffer.slice(0,boundary).replace(/\r\n/g,'\n');buffer=buffer.slice(boundary+2);
      let eventID='';let data='';
      for(const line of frame.split('\n')){if(line.startsWith('id:'))eventID=line.slice(3).trim();else if(line.startsWith('data:'))data+=line.slice(5).trim();}
      if(eventID)cursor=eventID;
      if(data){try{callbacks.onMessage(JSON.parse(data) as InstagramMessage);}catch{/* Ignore malformed frames. */}}
      boundary=buffer.indexOf('\n\n');
     }
    }
    callbacks.onStatus(false);
   }catch{if(signal.aborted)return;callbacks.onStatus(false);}
   if(signal.aborted)return;
   await new Promise<void>(resolve=>{const timeout=setTimeout(resolve,retryDelay);signal.addEventListener('abort',()=>{clearTimeout(timeout);resolve();},{once:true});});
   retryDelay=Math.min(retryDelay*2,15000);
  }
 }
}
