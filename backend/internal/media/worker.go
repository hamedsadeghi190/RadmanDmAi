package media

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "fmt"
 "io"
 "mime"
 "net"
 "net/http"
 "net/url"
 "os"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/objectstore"
 "strings"
 "time"
)

type Worker struct { DB *sql.DB; StorageRoot string; MaxBytes int64; Concurrency int; Storage objectstore.Store }
type job struct { ID,UserID,AccountID,MessageID,SourceURL string; Attempts,MaxAttempts int }
type safeDialer struct { dialer net.Dialer }

func (w Worker) Run(ctx context.Context){
 ticker:=time.NewTicker(2*time.Second);defer ticker.Stop()
 for{select{case<-ctx.Done():return;case<-ticker.C:if err:=w.runBatch(ctx);err!=nil{fmt.Printf("media worker batch error: %v\n",err)}}}
}
func (w Worker) runBatch(ctx context.Context)error{
 tx,err:=w.DB.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 if _,err=tx.ExecContext(ctx,`UPDATE media_processing_jobs SET status=CASE WHEN attempts>=max_attempts THEN 'failed' ELSE 'queued' END,started_at=NULL,updated_at=now(),last_error=COALESCE(last_error,'Worker lease expired') WHERE status='processing' AND started_at<now()-interval '10 minutes'`);err!=nil{return err}
 rows,err:=tx.QueryContext(ctx,`SELECT id::text,user_id::text,COALESCE(instagram_account_id::text,''),COALESCE(message_id::text,''),source_url,attempts,max_attempts FROM media_processing_jobs WHERE status='queued' AND (next_attempt_at IS NULL OR next_attempt_at<=now()) ORDER BY created_at LIMIT 4 FOR UPDATE SKIP LOCKED`);if err!=nil{return err}
 jobs:=make([]job,0,4);for rows.Next(){var j job;if err:=rows.Scan(&j.ID,&j.UserID,&j.AccountID,&j.MessageID,&j.SourceURL,&j.Attempts,&j.MaxAttempts);err!=nil{rows.Close();return err};jobs=append(jobs,j)};if err:=rows.Err();err!=nil{rows.Close();return err};rows.Close()
 for i:=range jobs{if _,err:=tx.ExecContext(ctx,`UPDATE media_processing_jobs SET status='processing',attempts=attempts+1,started_at=now(),updated_at=now() WHERE id=$1`,jobs[i].ID);err!=nil{return err};jobs[i].Attempts++}
 if err:=tx.Commit();err!=nil{return err}
 for _,j:=range jobs{if err:=w.process(ctx,j);err!=nil{if failErr:=w.fail(ctx,j,err);failErr!=nil{return failErr}}}
 return nil
}
func (w Worker) RunJob(ctx context.Context,jobID string)error{
 tx,err:=w.DB.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 var j job
 err=tx.QueryRowContext(ctx,`SELECT id::text,user_id::text,COALESCE(instagram_account_id::text,''),COALESCE(message_id::text,''),source_url,attempts,max_attempts FROM media_processing_jobs WHERE id=$1 AND status='queued' AND (next_attempt_at IS NULL OR next_attempt_at<=now()) FOR UPDATE SKIP LOCKED`,jobID).Scan(&j.ID,&j.UserID,&j.AccountID,&j.MessageID,&j.SourceURL,&j.Attempts,&j.MaxAttempts)
 if err==sql.ErrNoRows{return nil};if err!=nil{return err}
 if _,err=tx.ExecContext(ctx,`UPDATE media_processing_jobs SET status='processing',attempts=attempts+1,started_at=now(),updated_at=now() WHERE id=$1`,j.ID);err!=nil{return err}
 j.Attempts++;if err=tx.Commit();err!=nil{return err}
 if err=w.process(ctx,j);err!=nil{return w.fail(ctx,j,err)}
 return nil
}
func (w Worker) process(ctx context.Context,j job)error{
 if err:=validateMediaURL(ctx,j.SourceURL);err!=nil{return permanentError{err}}
 max:=w.MaxBytes;if max<=0{max=50<<20};root:=w.StorageRoot;if root==""{root="/app/data/media"}
 if err:=os.MkdirAll(root,0700);err!=nil{return err}
 client:=&http.Client{Timeout:45*time.Second,Transport:&http.Transport{DialContext:(safeDialer{}).DialContext,TLSHandshakeTimeout:6*time.Second,ResponseHeaderTimeout:12*time.Second,MaxIdleConns:10,IdleConnTimeout:30*time.Second},CheckRedirect:func(_ *http.Request,_ []*http.Request)error{return http.ErrUseLastResponse}}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,j.SourceURL,nil);if err!=nil{return permanentError{err}};req.Header.Set("Accept","image/*,video/*")
 resp,err:=client.Do(req);if err!=nil{return err};defer resp.Body.Close()
 if resp.StatusCode==http.StatusTooManyRequests||resp.StatusCode>=500{return fmt.Errorf("temporary media origin response: HTTP %d",resp.StatusCode)}
 if resp.StatusCode<200||resp.StatusCode>=300{return permanentError{fmt.Errorf("media origin rejected request: HTTP %d",resp.StatusCode)}}
 if resp.ContentLength>max{return permanentError{fmt.Errorf("media exceeds maximum allowed size")}}
 tmp,err:=os.CreateTemp(root,".incoming-*");if err!=nil{return err};tmpName:=tmp.Name();defer os.Remove(tmpName)
 hash:=sha256.New();n,copyErr:=io.Copy(io.MultiWriter(tmp,hash),io.LimitReader(resp.Body,max+1));if copyErr!=nil{tmp.Close();return copyErr};if n==0||n>max{tmp.Close();return permanentError{fmt.Errorf("empty or oversized media payload")}}
 if _,err=tmp.Seek(0,io.SeekStart);err!=nil{tmp.Close();return err};head:=make([]byte,512);readN,_:=tmp.Read(head);detected:=http.DetectContentType(head[:readN]);tmp.Close()
 if !strings.HasPrefix(detected,"image/")&&!strings.HasPrefix(detected,"video/"){return permanentError{fmt.Errorf("unsupported media file signature: %s",detected)}}
 if resp.Header.Get("Content-Type")!=""&&!compatibleContentType(resp.Header.Get("Content-Type"),detected){return permanentError{fmt.Errorf("media content type does not match file signature")}}
 ext:=extensionFor(detected);if ext==""{return permanentError{fmt.Errorf("unsupported media type %s",detected)}}
 random:=make([]byte,16);if _,err:=rand.Read(random);err!=nil{return err};now:=time.Now().UTC();key:=fmt.Sprintf("%s/%04d/%02d/%02d/%s%s",j.UserID,now.Year(),int(now.Month()),now.Day(),hex.EncodeToString(random),ext)
 store:=w.Storage;if store==nil{store=objectstore.Local{Root:root}};source,openErr:=os.Open(tmpName);if openErr!=nil{return openErr};putErr:=store.Put(ctx,key,source,n,detected);closeErr:=source.Close();if putErr!=nil{return putErr};if closeErr!=nil{_=store.Delete(context.Background(),key);return closeErr}
 tx,err:=w.DB.BeginTx(ctx,nil);if err!=nil{_=store.Delete(context.Background(),key);return err}
 kind:="image";if strings.HasPrefix(detected,"video/"){kind="video"}
 _,err=tx.ExecContext(ctx,`INSERT INTO media_files(user_id,instagram_account_id,message_id,storage_key,original_url,media_kind,mime_type,file_size_bytes,checksum_sha256) VALUES($1,NULLIF($2,'')::uuid,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9)`,j.UserID,j.AccountID,j.MessageID,key,j.SourceURL,kind,detected,n,hex.EncodeToString(hash.Sum(nil)))
 if err==nil{_,err=tx.ExecContext(ctx,`UPDATE media_processing_jobs SET status='completed',finished_at=now(),updated_at=now(),last_error=NULL WHERE id=$1`,j.ID)}
 if err==nil&&j.MessageID!=""{_,err=tx.ExecContext(ctx,`UPDATE instagram_message_attachments SET retrieval_status='downloaded' WHERE message_id=$1 AND source_url=$2`,j.MessageID,j.SourceURL)}
 if err==nil{_,err=tx.ExecContext(ctx,`INSERT INTO storage_usage(user_id,bytes_used,updated_at) VALUES($1,$2,now()) ON CONFLICT(user_id) DO UPDATE SET bytes_used=storage_usage.bytes_used+EXCLUDED.bytes_used,updated_at=now()`,j.UserID,n)}
 if err!=nil{_=tx.Rollback();_=store.Delete(context.Background(),key);return err};if err=tx.Commit();err!=nil{_=store.Delete(context.Background(),key);return err};return nil
}
type permanentError struct{err error}
func(e permanentError)Error()string{return e.err.Error()}
func(e permanentError)Unwrap()error{return e.err}
func(w Worker)fail(ctx context.Context,j job,cause error)error{
 if ctx.Err()!=nil{return ctx.Err()}
 if _,ok:=cause.(permanentError);ok{_,err:=w.DB.ExecContext(ctx,`UPDATE media_processing_jobs SET status='failed',last_error=$2,finished_at=now(),updated_at=now() WHERE id=$1`,j.ID,truncate(cause.Error(),500));return err}
 if j.Attempts>=j.MaxAttempts{_,err:=w.DB.ExecContext(ctx,`UPDATE media_processing_jobs SET status='failed',last_error=$2,finished_at=now(),updated_at=now() WHERE id=$1`,j.ID,truncate(cause.Error(),500));return err}
 delay:=time.Duration(1<<min(j.Attempts,8))*time.Second
 _,err:=w.DB.ExecContext(ctx,`UPDATE media_processing_jobs SET status='queued',last_error=$2,next_attempt_at=now()+($3 * interval '1 second'),updated_at=now() WHERE id=$1`,j.ID,truncate(cause.Error(),500),int(delay.Seconds()))
 return err
}
func validateMediaURL(ctx context.Context,raw string)error{
 u,err:=url.Parse(raw);if err!=nil{return err};if u.Scheme!="https"||u.User!=nil||u.Hostname()==""||(u.Port()!=""&&u.Port()!="443"){return fmt.Errorf("media URL must be HTTPS on the default port")}
 host:=strings.ToLower(u.Hostname());allowed:=host=="lookaside.fbsbx.com"||strings.HasSuffix(host,".cdninstagram.com")||strings.HasSuffix(host,".fbcdn.net")||strings.HasSuffix(host,".fbsbx.com")
 if !allowed{return fmt.Errorf("media host is not in the Meta CDN allowlist")}
 ips,err:=net.DefaultResolver.LookupIPAddr(ctx,host);if err!=nil{return err};if len(ips)==0{return fmt.Errorf("media host has no addresses")}
 for _,entry:=range ips{ip:=entry.IP;if ip.IsPrivate()||ip.IsLoopback()||ip.IsLinkLocalUnicast()||ip.IsLinkLocalMulticast()||ip.IsUnspecified()||ip.IsMulticast(){return fmt.Errorf("media host resolved to a non-public IP address")}}
 return nil
}
func(d safeDialer)DialContext(ctx context.Context,network,address string)(net.Conn,error){
 host,port,err:=net.SplitHostPort(address);if err!=nil{return nil,err};ips,err:=net.DefaultResolver.LookupIPAddr(ctx,host);if err!=nil{return nil,err}
 for _,entry:=range ips{ip:=entry.IP;if ip.IsPrivate()||ip.IsLoopback()||ip.IsLinkLocalUnicast()||ip.IsLinkLocalMulticast()||ip.IsUnspecified()||ip.IsMulticast(){continue};conn,err:=d.dialer.DialContext(ctx,network,net.JoinHostPort(ip.String(),port));if err==nil{return conn,nil}}
 return nil,fmt.Errorf("no public address available for media host")
}
func extensionFor(contentType string)string{switch contentType{case "image/jpeg":return ".jpg";case "image/png":return ".png";case "image/gif":return ".gif";case "image/webp":return ".webp";case "video/mp4":return ".mp4";case "video/quicktime":return ".mov";default:exts,_:=mime.ExtensionsByType(contentType);if len(exts)>0{return exts[0]};return ""}}
func compatibleContentType(header,detected string)bool{mediaType,_,err:=mime.ParseMediaType(header);if err!=nil{return false};return mediaType==detected||mediaType=="application/octet-stream"}
func truncate(v string,n int)string{if len(v)>n{return v[:n]};return v}
