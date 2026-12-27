package platform

import (
 "context"
 "database/sql"
 "embed"
 "fmt"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrations embed.FS

func OpenDatabase(ctx context.Context,dsn string)(*sql.DB,error){
 cfg,err:=pgx.ParseConfig(dsn);if err!=nil{return nil,fmt.Errorf("parse postgres DSN: %w",err)}
 // Embedded migrations contain multiple SQL statements; use PostgreSQL's simple protocol for migration execution.
 cfg.DefaultQueryExecMode=pgx.QueryExecModeSimpleProtocol
 db:=stdlib.OpenDB(*cfg);db.SetMaxOpenConns(25);db.SetMaxIdleConns(5);db.SetConnMaxLifetime(30*time.Minute)
 pingCtx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 if err:=db.PingContext(pingCtx);err!=nil{_=db.Close();return nil,fmt.Errorf("postgres ping: %w",err)}
 return db,nil
}
func Migrate(ctx context.Context,db *sql.DB)error{
 if _,err:=db.ExecContext(ctx,`CREATE TABLE IF NOT EXISTS schema_migrations(version text PRIMARY KEY,applied_at timestamptz NOT NULL DEFAULT now())`);err!=nil{return err}
 entries,err:=migrations.ReadDir("migrations");if err!=nil{return err}
 for _,entry:=range entries{if entry.IsDir(){continue};name:=entry.Name();var exists bool
  if err:=db.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`,name).Scan(&exists);err!=nil{return err};if exists{continue}
  content,err:=migrations.ReadFile("migrations/"+name);if err!=nil{return err}
  tx,err:=db.BeginTx(ctx,nil);if err!=nil{return err}
  if _,err=tx.ExecContext(ctx,string(content));err==nil{_,err=tx.ExecContext(ctx,`INSERT INTO schema_migrations(version) VALUES($1)`,name)}
  if err!=nil{_=tx.Rollback();return fmt.Errorf("migration %s: %w",name,err)}
  if err=tx.Commit();err!=nil{return err}
 }
 return nil
}
