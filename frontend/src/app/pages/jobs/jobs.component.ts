import { ChangeDetectionStrategy, Component, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { MatIconModule } from '@angular/material/icon';
import { JobsService, ProcessingJob } from '../../core/jobs.service';

@Component({
 selector:'app-jobs',standalone:true,imports:[DatePipe,MatIconModule],changeDetection:ChangeDetectionStrategy.OnPush,
 template:`
  <section class="page-heading"><div><p class="eyebrow">AUTOMATION PIPELINE</p><h1>Processing jobs</h1><p class="muted">Track authorized media retrieval and retry recoverable failures.</p></div><button class="primary-action" type="button" (click)="load()" [disabled]="loading()"><mat-icon>refresh</mat-icon> Refresh</button></section>
  @if (error()){<div class="inline-error" role="alert">{{error()}}</div>}
  <section class="panel jobs-panel">
   <div class="panel-heading"><div><h2>Job queue</h2><p class="muted">Jobs requiring manual authorization are not automatically retried.</p></div><span class="account-count">{{jobs().length}} jobs</span></div>
   @if (loading()){<div class="account-empty"><mat-icon>sync</mat-icon><p>Loading processing jobs…</p></div>}
   @else if(jobs().length===0){<div class="account-empty"><div class="empty-icon"><mat-icon>task_alt</mat-icon></div><h3>No processing jobs</h3><p>When an authorized media attachment is detected, its processing status will appear here.</p></div>}
   @else{
    <div class="job-list">
     @for (job of jobs(); track job.id){
      <article class="job-row">
       <div class="job-icon" [class.failed]="job.status==='failed'" [class.warning]="job.status==='needs_manual_review'"><mat-icon>{{icon(job.status)}}</mat-icon></div>
       <div class="job-main"><div class="job-title"><strong>{{label(job.status)}}</strong><span class="job-id">{{job.id.slice(0,8)}}</span></div><small>{{job.createdAt|date:'medium'}}</small>
        @if (job.lastError){<p class="job-error">{{job.lastError}}</p>}
        @if (job.status==='needs_manual_review'){<p class="job-help">The shared post URL does not grant access to the original media.</p>}
       </div>
       <span class="job-attempts">{{job.attempts}} / {{job.maxAttempts}}</span>
       @if (job.status==='failed'){<button class="job-action" type="button" (click)="retry(job)" [disabled]="busyId()===job.id"><mat-icon>replay</mat-icon> Retry</button>}
       @if (job.status==='queued'){<button class="job-action subtle" type="button" (click)="cancel(job)" [disabled]="busyId()===job.id"><mat-icon>close</mat-icon> Cancel</button>}
      </article>
     }
    </div>
   }
  </section>
 `
})
export class JobsComponent implements OnInit {
 readonly jobs=signal<ProcessingJob[]>([]);
 readonly loading=signal(true);
 readonly error=signal('');
 readonly busyId=signal('');
 constructor(private readonly service:JobsService){}
 ngOnInit():void{void this.load();}
 async load():Promise<void>{this.loading.set(true);this.error.set('');try{this.jobs.set((await this.service.list()).items);}catch{this.error.set('Could not load processing jobs.');}finally{this.loading.set(false);}}
 label(status:string):string{return status.replaceAll('_',' ');}
 icon(status:string):string{return status==='completed'?'check_circle':status==='failed'?'error':status==='needs_manual_review'?'warning_amber':status==='processing'?'sync':status==='cancelled'?'cancel':'schedule';}
 async retry(job:ProcessingJob):Promise<void>{this.busyId.set(job.id);try{await this.service.retry(job.id);await this.load();}catch{this.error.set('This job cannot be retried.');}finally{this.busyId.set('');}}
 async cancel(job:ProcessingJob):Promise<void>{this.busyId.set(job.id);try{await this.service.cancel(job.id);await this.load();}catch{this.error.set('This job is no longer cancellable.');}finally{this.busyId.set('');}}
}