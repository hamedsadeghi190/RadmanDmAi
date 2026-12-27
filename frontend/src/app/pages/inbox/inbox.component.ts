import { ChangeDetectionStrategy, Component, OnDestroy, OnInit, computed, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { MatIconModule } from '@angular/material/icon';
import { InstagramMessage, MessagesService } from '../../core/messages.service';

@Component({
 selector:'app-inbox',standalone:true,imports:[DatePipe,FormsModule,MatIconModule],changeDetection:ChangeDetectionStrategy.OnPush,
 template:`
  <section class="page-heading"><div><p class="eyebrow">MESSAGE CENTER</p><h1>Messages inbox</h1><p class="muted">Incoming Instagram Direct messages received through Meta webhooks.</p></div><div class="inbox-heading-actions"><span class="stream-indicator" [class.connected]="streamConnected()"><span></span>{{streamConnected()?'Live updates':'Reconnecting'}}</span><button class="primary-action" type="button" (click)="load()" [disabled]="loading()"><mat-icon>refresh</mat-icon> Refresh</button></div></section>
  @if (error()){<div class="inline-error" role="alert">{{error()}}</div>}
  <section class="panel inbox-panel">
   <div class="inbox-toolbar"><div class="search-field"><mat-icon>search</mat-icon><input type="search" [ngModel]="search()" (ngModelChange)="search.set($event)" placeholder="Search message text or sender"></div><span class="inbox-total">{{total()}} messages</span></div>
   @if (loading()){<div class="account-empty"><mat-icon>sync</mat-icon><p>Loading messages…</p></div>}
   @else if(filtered().length===0){<div class="account-empty"><div class="empty-icon"><mat-icon>inbox</mat-icon></div><h3>{{messages().length?'No matching messages':'Your inbox is empty'}}</h3><p>New incoming messages will be displayed here automatically after webhook processing.</p></div>}
   @else{
    <div class="message-list">
     @for (message of filtered(); track message.id){
      <article class="message-row"><div class="sender-avatar"><mat-icon>person</mat-icon></div><div class="message-content">
       <div class="message-meta"><strong>{{message.senderId}}</strong><span>to @{{message.accountUsername}}</span><time>{{message.sentAt?(message.sentAt|date:'medium'):'Time unavailable'}}</time></div>
       <p>{{message.text || 'Shared media or attachment'}}</p>
       <div class="message-tags"><span class="message-tag">{{message.status}}</span>@if (message.attachmentCount>0){<span class="message-tag media-tag"><mat-icon>attach_file</mat-icon>{{message.attachmentCount}} attachment(s)</span>}</div>
      </div></article>
     }
    </div>
   }
  </section>
 `
})
export class InboxComponent implements OnInit,OnDestroy {
 readonly messages=signal<InstagramMessage[]>([]);readonly total=signal(0);readonly loading=signal(true);readonly error=signal('');readonly search=signal('');readonly streamConnected=signal(false);
 private readonly streamAbort=new AbortController();
 readonly filtered=computed(()=>{const q=this.search().trim().toLowerCase();if(!q)return this.messages();return this.messages().filter(m=>m.text.toLowerCase().includes(q)||m.senderId.toLowerCase().includes(q)||m.accountUsername.toLowerCase().includes(q));});
 constructor(private readonly service:MessagesService){}
 ngOnInit():void{
  void this.service.connectEvents({onMessage:message=>{let added=false;this.messages.update(items=>{added=!items.some(item=>item.id===message.id);return [message,...items.filter(item=>item.id!==message.id)].slice(0,100);});if(added)this.total.update(value=>value+1);},onStatus:connected=>this.streamConnected.set(connected)},this.streamAbort.signal);
  void this.load();
 }
 ngOnDestroy():void{this.streamAbort.abort();}
 async load():Promise<void>{
  this.loading.set(true);this.error.set('');
  try{const result=await this.service.list();const live=this.messages();const ids=new Set(result.items.map(item=>item.id));this.messages.set([...live,...result.items.filter(item=>!ids.has(item.id))].slice(0,100));this.total.set(Math.max(result.pagination.total,live.length));}
  catch{this.error.set('Could not load messages. Please retry.');}
  finally{this.loading.set(false);}
 }
}
