package main

import (
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestSessionSnapshotRoundTrip(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"sessions.json")
 original:=&SessionStore{sessions:map[string]*QuizSession{
  "active":{ID:"active",UpdatedAt:time.Now(),ItemIDs:[]string{"v1"},ChoiceKey:map[string]string{"token":"v1"},CurrentQuestion:&QuizQuestion{ItemID:"v1"}},
  "expired":{ID:"expired",UpdatedAt:time.Now().Add(-sessionTTL-time.Minute)},
 }}
 if err:=original.SaveSnapshot(path);err!=nil {t.Fatal(err)}
 info,err:=os.Stat(path)
 if err!=nil {t.Fatal(err)}
 if info.Mode().Perm()!=0600 {t.Fatalf("permissions=%o",info.Mode().Perm())}
 restored:=&SessionStore{sessions:make(map[string]*QuizSession)}
 if err:=restored.LoadSnapshot(path);err!=nil {t.Fatal(err)}
 if got:=restored.ActiveCount();got!=1 {t.Fatalf("restored count=%d",got)}
 sess,ok:=restored.Get("active")
 if !ok||sess.CurrentQuestion==nil||sess.CurrentQuestion.ItemID!="v1"||sess.ChoiceKey["token"]!="v1" {
  t.Fatalf("restored session=%+v",sess)
 }
 if _,ok:=restored.Get("expired");ok {t.Fatal("restored expired session")}
}

func TestSessionSnapshotRejectsInvalidVersionWithoutReplacingStore(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"sessions.json")
 if err:=os.WriteFile(path,[]byte(`{"version":999,"sessions":[]}`),0600);err!=nil {t.Fatal(err)}
 store:=&SessionStore{sessions:map[string]*QuizSession{"existing":{ID:"existing",UpdatedAt:time.Now()}}}
 if err:=store.LoadSnapshot(path);err==nil {t.Fatal("accepted incompatible snapshot")}
 if _,ok:=store.Get("existing");!ok {t.Fatal("failed restore modified live store")}
}
