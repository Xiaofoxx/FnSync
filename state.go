package main

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "sync"
 "time"
)

type Task struct {
 ID, Name, Source, Target string
 Rules Rules
 IntervalSeconds int
 Realtime bool
 AllowDestructive bool
}
type RunRecord struct { TaskID string; Started,Finished time.Time; Completed int; Error string }
type State struct { Tasks map[string]Task; Baselines map[string]Baseline; History []RunRecord }
type Store struct { mu sync.Mutex; path string; data State }
func openStore(p string)(*Store,error){
 s:=&Store{path:p,data:State{Tasks:map[string]Task{},Baselines:map[string]Baseline{}}}
 b,e:=os.ReadFile(p);if e==nil{if e=json.Unmarshal(b,&s.data);e!=nil{return nil,e}}else if !os.IsNotExist(e){return nil,e}
 if s.data.Tasks==nil{s.data.Tasks=map[string]Task{}}
 if s.data.Baselines==nil{s.data.Baselines=map[string]Baseline{}}
 return s,nil
}
func(s *Store) snapshot()(State,error){
 s.mu.Lock();defer s.mu.Unlock()
 b,e:=json.Marshal(s.data);if e!=nil{return State{},e}
 var d State;e=json.Unmarshal(b,&d);return d,e
}
func(s *Store) update(fn func(*State)error)error{
 s.mu.Lock();defer s.mu.Unlock()
 b,e:=json.Marshal(s.data);if e!=nil{return e}
 var next State;if e=json.Unmarshal(b,&next);e!=nil{return e}
 if e=fn(&next);e!=nil{return e}
 b,e=json.MarshalIndent(next,"","  ");if e!=nil{return e}
 dir:=filepath.Dir(s.path);if e=os.MkdirAll(dir,0700);e!=nil{return e}
 f,e:=os.CreateTemp(dir,".state-");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
 if _,e=f.Write(b);e!=nil{return e};if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e}
 if e=os.Rename(f.Name(),s.path);e!=nil{return e};s.data=next
 d,e:=os.Open(dir);if e!=nil{return e};defer d.Close();return d.Sync()
}
func(s *Store) saveTask(t Task)error{
 if t.ID==""||t.Source==""||t.Target==""||t.IntervalSeconds<0{return fmt.Errorf("invalid task")}
 return s.update(func(d *State)error{
 old,ok:=d.Tasks[t.ID];if ok&&(old.Source!=t.Source||old.Target!=t.Target){delete(d.Baselines,t.ID)}
 d.Tasks[t.ID]=t;return nil
 })
}
func(s *Store) record(r RunRecord,b *Baseline)error{
 return s.update(func(d *State)error{
 d.History=append(d.History,r);if len(d.History)>1000{d.History=d.History[len(d.History)-1000:]}
 if b!=nil&&r.Error==""{d.Baselines[r.TaskID]=*b};return nil
 })
}
