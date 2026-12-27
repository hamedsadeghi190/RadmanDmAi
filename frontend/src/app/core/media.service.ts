import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export interface MediaFile { id:string; kind:string; mimeType:string; sizeBytes:number; checksumSha256:string; createdAt:string; }
export interface CreatedDownloadLink { id:string; url:string; expiresAt:string; maxDownloads:number|null; }
@Injectable({providedIn:'root'})
export class MediaService {
 constructor(private readonly http:HttpClient){}
 async list():Promise<MediaFile[]>{const result=await firstValueFrom(this.http.get<{items:MediaFile[]}>('/api/v1/media'));return result.items;}
 generateLink(id:string,expiresInHours=24,maxDownloads?:number):Promise<CreatedDownloadLink>{
  return firstValueFrom(this.http.post<CreatedDownloadLink>(`/api/v1/media/${encodeURIComponent(id)}/generate-link`,{expiresInHours,maxDownloads}));
 }
 async revokeLink(mediaId:string,linkId:string):Promise<void>{await firstValueFrom(this.http.delete<void>(`/api/v1/media/${encodeURIComponent(mediaId)}/links/${encodeURIComponent(linkId)}`));}
 async delete(id:string):Promise<void>{await firstValueFrom(this.http.delete<void>(`/api/v1/media/${encodeURIComponent(id)}`));}
}