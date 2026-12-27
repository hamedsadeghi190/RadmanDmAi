package instagram

import (
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "log/slog"
 "strings"
 "time"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/instagramurl"
)

type webhookPayload struct { Object string `json:"object"`; Entry []struct { ID string `json:"id"`; Messaging []messagingEvent `json:"messaging"` } `json:"entry"` }
type messagingEvent struct { Sender struct{ID string `json:"id"`} `json:"sender"`; Recipient struct{ID string `json:"id"`} `json:"recipient"`; Timestamp int64 `json:"timestamp"`; Message struct { MID string `json:"mid"`; Text string `json:"text"`; IsEcho bool `json:"is_echo"`; Attachments []struct { Type string `json:"type"`; Payload map[string]any `json:"payload"` } `json:"attachments"` } `json:"message"` }

func RunWebhookProcessor(ctx context.Context,db *sql.DB,logger *slog.Logger){
 ticker:=time.NewTicker(2*time.Second);defer ticker.Stop()
 for{select{case<-ctx.Done():return;case<-ticker.C:if err:=processBatch(ctx,db);err!=nil{logger.Error("webhook processing batch failed","error",err)}}}
}
func processBatch(ctx context.Context,db *sql.DB)error{
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 rows,err:=tx.QueryContext(ctx,`SELECT id,payload FROM instagram_webhook_events WHERE processing_status='received' ORDER BY id LIMIT 25 FOR UPDATE SKIP LOCKED`);if err!=nil{return err}
 type item struct{id int64;payload []byte};items:=make([]item,0,25)
 for rows.Next(){var v item;if err:=rows.Scan(&v.id,&v.payload);err!=nil{rows.Close();return err};items=append(items,v)}
 if err:=rows.Err();err!=nil{rows.Close();return err};rows.Close()
 for _,v:=range items{if err:=processPayload(ctx,tx,v.payload);err!=nil{_,_=tx.ExecContext(ctx,`UPDATE instagram_webhook_events SET processing_status='failed',last_error=$2 WHERE id=$1`,v.id,truncate(err.Error(),500));continue};if _,err:=tx.ExecContext(ctx,`UPDATE instagram_webhook_events SET processing_status='processed',processed_at=now(),last_error=NULL WHERE id=$1`,v.id);err!=nil{return err}}
 return tx.Commit()
}
func processPayload(ctx context.Context,tx *sql.Tx,raw []byte)error{
 var payload webhookPayload;if err:=json.Unmarshal(raw,&payload);err!=nil{return err};if payload.Object!="instagram"{return fmt.Errorf("unsupported webhook object")}
 for _,entry:=range payload.Entry{for _,event:=range entry.Messaging{
  if event.Message.MID==""||event.Message.IsEcho{continue};accountID:=event.Recipient.ID;if accountID==""{accountID=entry.ID};if accountID==""{continue}
  var userID,internalAccountID string
  err:=tx.QueryRowContext(ctx,`SELECT user_id::text,id::text FROM instagram_accounts WHERE instagram_user_id=$1 AND disconnected_at IS NULL AND status IN ('connected','subscription_required')`,accountID).Scan(&userID,&internalAccountID)
  if err==sql.ErrNoRows{continue};if err!=nil{return err}
  sentAt:=time.Now().UTC();if event.Timestamp>0{if event.Timestamp>1_000_000_000_000{sentAt=time.UnixMilli(event.Timestamp).UTC()}else{sentAt=time.Unix(event.Timestamp,0).UTC()}}
  messageJSON,_:=json.Marshal(event.Message);var messageID string
  err=tx.QueryRowContext(ctx,`INSERT INTO instagram_messages(user_id,instagram_account_id,external_message_id,sender_id,message_text,sent_at,processing_status,raw_payload) VALUES($1,$2,$3,$4,$5,$6,'received',$7::jsonb) ON CONFLICT(instagram_account_id,external_message_id) DO NOTHING RETURNING id::text`,userID,internalAccountID,event.Message.MID,event.Sender.ID,event.Message.Text,sentAt,string(messageJSON)).Scan(&messageID)
  if err==sql.ErrNoRows{continue};if err!=nil{return err}
  for _,attachment:=range event.Message.Attachments{
   rawAttachment,_:=json.Marshal(attachment);sum:=sha256.Sum256(rawAttachment);fingerprint:=hex.EncodeToString(sum[:]);source:=attachmentURL(attachment.Payload)
   _,err=tx.ExecContext(ctx,`INSERT INTO instagram_message_attachments(user_id,message_id,attachment_fingerprint,attachment_type,source_url,payload,retrieval_status) VALUES($1,$2,$3,$4,NULLIF($5,''),$6::jsonb,'detected') ON CONFLICT(message_id,attachment_fingerprint) DO NOTHING`,userID,messageID,fingerprint,attachment.Type,source,string(rawAttachment));if err!=nil{return err}
   if source!=""&&(attachment.Type=="image"||attachment.Type=="video"){
    _,err=tx.ExecContext(ctx,`WITH inserted AS (INSERT INTO media_processing_jobs(user_id,instagram_account_id,message_id,source_url,status) VALUES($1,$2,$3,$4,'queued') ON CONFLICT DO NOTHING RETURNING id) INSERT INTO outbox_events(event_type,aggregate_id,payload) SELECT 'media.process',id,jsonb_build_object('job_id',id::text) FROM inserted`,userID,internalAccountID,messageID,source);if err!=nil{return err}
   }
   if source!=""&&(attachment.Type=="share"||attachment.Type=="ig_reel"){if _,ok:=instagramurl.Detect(source);ok{_,err=tx.ExecContext(ctx,`INSERT INTO media_processing_jobs(user_id,instagram_account_id,message_id,source_url,status,last_error) VALUES($1,$2,$3,$4,'needs_manual_review','A shared post URL is not an authorization grant or a supported media download URL.') ON CONFLICT DO NOTHING`,userID,internalAccountID,messageID,source);if err!=nil{return err}}}
  }
  for _,ref:=range instagramurl.Extract(event.Message.Text){_,err=tx.ExecContext(ctx,`INSERT INTO media_processing_jobs(user_id,instagram_account_id,message_id,source_url,status,last_error) VALUES($1,$2,$3,$4,'needs_manual_review','A shared Instagram post/Reel URL alone does not grant media access; authorized media metadata is required.') ON CONFLICT DO NOTHING`,userID,internalAccountID,messageID,ref.URL);if err!=nil{return err}}
  if _,err=tx.ExecContext(ctx,`UPDATE instagram_messages SET processing_status='processed' WHERE id=$1`,messageID);err!=nil{return err}
 }}
 return nil
}
func attachmentURL(payload map[string]any)string{
 if payload==nil{return ""};if value,ok:=payload["url"].(string);ok{return strings.TrimSpace(value)}
 for _,key:=range []string{"image_data","video_data","file_url"}{if nested,ok:=payload[key].(map[string]any);ok{if value,ok:=nested["url"].(string);ok{return strings.TrimSpace(value)}}}
 if value,ok:=payload["file_url"].(string);ok{return strings.TrimSpace(value)};return ""
}
func truncate(value string,max int)string{if len(value)>max{return value[:max]};return value}
