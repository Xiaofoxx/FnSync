package main

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "path/filepath"
)

type Plan struct {
 Source string
 Target string
 Changes []Change
 Fingerprint string
}

func makePlan(source,target string)(Plan,error){
 var p Plan
 a,e:=filepath.EvalSymlinks(source);if e!=nil{return p,e}
 b,e:=filepath.EvalSymlinks(target);if e!=nil{return p,e}
 a,e=filepath.Abs(a);if e!=nil{return p,e}
 b,e=filepath.Abs(b);if e!=nil{return p,e}
 if within(a,b)||within(b,a){return p,fmt.Errorf("overlapping roots")}
 x,e:=scan(a);if e!=nil{return p,e}
 y,e:=scan(b);if e!=nil{return p,e}
 p.Source=a;p.Target=b;p.Changes=compare(x,y)
 raw,e:=json.Marshal(struct{Source,Target string; A,B map[string]Entry}{a,b,x,y});if e!=nil{return p,e}
 p.Fingerprint=fmt.Sprintf("%x",sha256.Sum256(raw))
 return p,nil
}

// applyAdditions executes only source-only entries. Existing files and
// target-only files are always preserved. A partial result is possible.
func applyAdditions(ctx context.Context,p Plan)(int,error){
 fresh,e:=makePlan(p.Source,p.Target);if e!=nil{return 0,e}
 if fresh.Fingerprint!=p.Fingerprint{return 0,fmt.Errorf("plan expired; compare again")}
 n:=0
 for _,c:=range fresh.Changes{
 if c.Action!="source-only"{continue}
 if e=copyNew(ctx,fresh.Source,fresh.Target,c.Path);e!=nil{return n,fmt.Errorf("%s: %w",c.Path,e)}
 n++
 }
 return n,nil
}
