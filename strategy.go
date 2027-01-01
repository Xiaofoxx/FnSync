package main

import (
 "fmt"
 "sort"
 "path"
 "strings"
)

type Operation struct { Path, Kind string }
type Baseline struct { Left, Right map[string]Entry }
type Rules struct { Mode string; Include, Exclude []string; LeftOnly, RightOnly, Different string }

func allowed(name string,r Rules) bool {
 match:=func(patterns []string)bool{for _,p:=range patterns{if ok,_:=path.Match(p,name);ok{return true};if ok,_:=path.Match(p,path.Base(name));ok{return true}};return false}
 for _,part:=range strings.Split(name,"/"){if strings.HasPrefix(part,".fnsync-"){return false}}
 return (len(r.Include)==0||match(r.Include))&&!match(r.Exclude)
}
func same(a Entry,ap bool,b Entry,bp bool)bool{return ap==bp&&(!ap||(a.Size==b.Size&&a.Modified.Equal(b.Modified)))}
func strategy(a,b map[string]Entry,old *Baseline,r Rules)([]Operation,error){
 switch r.Mode{case "add","update","mirror","two-way","custom":default:return nil,fmt.Errorf("unknown mode")}
 for _,p:=range append(append([]string{},r.Include...),r.Exclude...){if _,e:=path.Match(p,"");e!=nil{return nil,e}}
 keys:=map[string]bool{};for k:=range a{keys[k]=true};for k:=range b{keys[k]=true}
 out:=[]Operation{}
 for k:=range keys{
 if !allowed(k,r){continue}
 x,xp:=a[k];y,yp:=b[k];if same(x,xp,y,yp){continue}
 op:="skip"
 switch r.Mode{
 case "add":if xp&&!yp{op="copy-right"}
 case "update":if xp&&(!yp||x.Modified.After(y.Modified)){op="copy-right"}
 case "mirror":if xp{op="copy-right"}else{op="delete-right"}
 case "custom":
 if xp&&!yp{op=r.LeftOnly}else if yp&&!xp{op=r.RightOnly}else{op=r.Different}
 if op==""{op="skip"}
 case "two-way":
 if old==nil{if xp&&!yp{op="copy-right"}else if yp&&!xp{op="copy-left"}else{op="conflict"};break}
 l,lp:=old.Left[k];rr,rp:=old.Right[k]
 lc,rc:=!same(x,xp,l,lp),!same(y,yp,rr,rp)
 if lc&&rc{op="conflict"}else if lc{if xp{op="copy-right"}else{op="delete-right"}}else if rc{if yp{op="copy-left"}else{op="delete-left"}}else{op="conflict"}
 }
 switch op{case "skip","conflict":case "copy-right":if !xp{return nil,fmt.Errorf("missing source: %s",k)};case "copy-left":if !yp{return nil,fmt.Errorf("missing source: %s",k)};case "delete-right":if !yp{return nil,fmt.Errorf("missing target: %s",k)};case "delete-left":if !xp{return nil,fmt.Errorf("missing target: %s",k)};default:return nil,fmt.Errorf("invalid action")}
 out=append(out,Operation{k,op})
 }
 sort.Slice(out,func(i,j int)bool{return out[i].Path<out[j].Path});return out,nil
}
