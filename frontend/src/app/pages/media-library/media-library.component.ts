import { ChangeDetectionStrategy, Component, OnInit, signal } from '@angular/core';
import { DatePipe, DecimalPipe } from '@angular/common';
import { MatIconModule } from '@angular/material/icon';
import { CreatedDownloadLink, MediaFile, MediaService } from '../../core/media.service';

@Component({
 selector:'app-media-library',standalone:true,imports:[MatIconModule,DatePipe,DecimalPipe],changeDetection:ChangeDetectionStrategy.OnPush,
 template:`
  <section class="page-heading"><div><p class="eyebrow">ASSET STORAGE</p><h1>Media library</h1><p class="muted">Browse media retrieved through authorized Instagram message attachments.</p></div><button class="icon-button" type="button" (click)="load()" [disabled]="loading()" aria-label="Refresh media"><mat-icon>refresh</mat-icon></button></section>
  @if (error()){<div class="inline-error" role="alert">{{error()}}</div>}
  @if (notice()){<div class="success-notice" role="status">{{notice()}}</div>}
  <section class="panel media-panel">
   <div class="panel-heading"><div><h2>Stored files</h2><p class="muted">Download links are private, expire automatically, and can be limited to one use.</p></div><span class="account-count">{{files().length}} files</span></div>
   @if (loading()){<div class="account-empty"><mat-icon>sync</mat-icon><p>Loading media library…</p></div>}
   @else if(files().length===0){<div class="account-empty"><div class="empty-icon"><mat-icon>perm_media</mat-icon></div><h3>No media files yet</h3><p>Authorized image and video attachments will appear here after processing.</p></div>}
   @else{
    <div class="media-grid">
     @for (file of files(); track file.id){
      <article class="media-card">
       <div class="media-preview"><mat-icon>{{file.kind==='video'?'videocam':'image'}}</mat-icon><span>{{file.kind}}</span></div>
       <div class="media-info"><strong>{{file.mimeType}}</strong><small>{{file.sizeBytes/1048576|number:'1.2-2'}} MB · {{file.createdAt|date:'mediumDate'}}</small></div>
       @if (linkFor(file.id); as link){
        <div class="link-result"><span>Link expires {{link.expiresAt|date:'short'}}</span><div class="link-actions"><button type="button" (click)="copy(link.url)"><mat-icon>content_copy</mat-icon> Copy link</button><button type="button" (click)="revoke(file,link)"><mat-icon>link_off</mat-icon> Revoke</button></div></div>
       } @else{
        <button class="media-action" type="button" (click)="createLink(file)" [disabled]="busyId()===file.id"><mat-icon>link</mat-icon>{{busyId()===file.id?'Generating…':'Generate download link'}}</button>
       }
       <button class="media-delete" type="button" (click)="remove(file)" [disabled]="busyId()===file.id"><mat-icon>delete_outline</mat-icon> Delete</button>
      </article>
     }
    </div>
   }
  </section>
 `
})
export class MediaLibraryComponent implements OnInit {
 readonly files=signal<MediaFile[]>([]);
 readonly loading=signal(true);
 readonly busyId=signal('');
 readonly error=signal('');
 readonly notice=signal('');
 readonly links=signal<Record<string,CreatedDownloadLink>>({});
 constructor(private readonly media:MediaService){}
 ngOnInit():void{void this.load();}
 linkFor(id:string):CreatedDownloadLink|undefined{return this.links()[id];}
 async load():Promise<void>{this.loading.set(true);this.error.set('');try{this.files.set(await this.media.list());}catch{this.error.set('Could not load stored media.');}finally{this.loading.set(false);}}
 async createLink(file:MediaFile):Promise<void>{this.busyId.set(file.id);this.error.set('');this.notice.set('');try{const link=await this.media.generateLink(file.id,24,1);this.links.update(current=>({...current,[file.id]:link}));this.notice.set('A one-time download link was generated.');}catch{this.error.set('Could not generate a secure download link.');}finally{this.busyId.set('');}}
 async revoke(file:MediaFile,link:CreatedDownloadLink):Promise<void>{this.busyId.set(file.id);try{await this.media.revokeLink(file.id,link.id);this.links.update(current=>{const next={...current};delete next[file.id];return next;});this.notice.set("Download link revoked.");}catch{this.error.set("Could not revoke this download link.");}finally{this.busyId.set("");}}
 async copy(value:string):Promise<void>{try{await navigator.clipboard.writeText(value);this.notice.set('Download link copied to clipboard.');}catch{this.error.set('Clipboard access is unavailable in this browser context.');}}
 async remove(file:MediaFile):Promise<void>{if(!window.confirm('Delete this stored media file and revoke its download links?'))return;this.busyId.set(file.id);this.error.set('');try{await this.media.delete(file.id);this.files.update(items=>items.filter(item=>item.id!==file.id));this.links.update(items=>{const next={...items};delete next[file.id];return next;});this.notice.set('Media file deleted and its links revoked.');}catch{this.error.set('Could not delete this media file.');}finally{this.busyId.set('');}}
}