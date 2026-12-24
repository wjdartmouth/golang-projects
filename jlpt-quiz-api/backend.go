package main

import (
 "context"
 "database/sql"
 "errors"
 "net/http"
 "time"
)

var activeRepository SessionRepository

func writeRepositoryResponse(w http.ResponseWriter,status int,result interface{},failure *answerFailure){
 if failure!=nil {writeError(w,failure.status,failure.code,failure.message);return}
 writeJSON(w,status,result)
}

func configureSessionBackend(mode,dsn,snapshot string)(SessionRepository,func(),error){
 noop:=func(){}
 switch mode {
 case "", "memory":
  return nil,noop,nil
 case "postgres":
  if snapshot!="" {return nil,noop,errors.New("postgres and snapshot persistence are mutually exclusive")}
  if dsn=="" {return nil,noop,errors.New("JLPT_DATABASE_URL is required")}
 default:
  return nil,noop,errors.New("unknown JLPT_SESSION_BACKEND")
 }
 db,err:=sql.Open("postgres",dsn)
 if err!=nil{return nil,noop,errors.New("cannot initialize PostgreSQL driver")}
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
 defer cancel()
 if err=db.PingContext(ctx);err!=nil{db.Close();return nil,noop,errors.New("PostgreSQL connection failed")}
 return PostgresSessionRepository{DB:db},func(){db.Close()},nil
}
