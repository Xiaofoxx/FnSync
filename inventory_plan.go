package main

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "path/filepath"
 "sort"
 "strings"
)

type InventoryBaseline struct{ Left,Right Inventory }
type InventoryPlan struct{ Source,Target string; Options ScanOptions; Operations []Operation; Fingerprint string }
func equalPresent(a FileInfo,ap bool,b FileInfo,bp bool,o ScanOptions)bool{return ap==bp&&(!ap||equivalent(a,b,o))}
func inventoryPlan(ctx context.Context,left,right string,o ScanOptions,old *InventoryBaseline)(InventoryPlan,error){
 var p InventoryPlan
 if o.TimeTolerance<0{return p,fmt.Errorf("negative tolerance")}
 a,e:=filepath.EvalSymlinks(left);if e!=nil{return p,e};b,e:=filepath.EvalSymlinks(right);if e!=nil{return p,e}
 a,e=filepath.Abs(a);if e!=nil{return p,e};b,e=filepath.Abs(b);if e!=nil{return p,e}
 if within(a,b)||within(b,a){return p,fmt.Errorf("overlapping roots")}
 x,e:=inventory(ctx,a,o);if e!=nil{return p,e};y,e:=inventory(ctx,b,o);if e!=nil{return p,e}
 ops,e:=inventoryStrategy(x,y,o,old);if e!=nil{return p,e}
 raw,e:=json.Marshal(struct{A,B string; X,Y Inventory; O ScanOptions; Old *InventoryBaseline}{a,b,x,y,o,old});if e!=nil{return p,e}
 return InventoryPlan{a,b,o,ops,fmt.Sprintf("%x",sha256.Sum256(raw))},nil
}
func inventoryStrategy(a,b Inventory,o ScanOptions,old *InventoryBaseline)([]Operation,error){
 r:=o.Rules
 switch r.Mode{case "add","update","mirror","two-way","custom":default:return nil,fmt.Errorf("unknown mode")}
 keys:=map[string]bool{};for k:=range a{keys[k]=true};for k:=range b{keys[k]=true}
 out:=[]Operation{}
 for k:=range keys{
 x,xp:=a[k];y,yp:=b[k]
 if equalPresent(x,xp,y,yp,o){continue}
 op:="skip"
 if xp&&yp&&x.Directory!=y.Directory{op="conflict"}else{
 switch r.Mode{
 case "add":if xp&&!yp{op="copy-right"}
 case "update":if xp&&(!yp||x.Modified.After(y.Modified)){op="copy-right"}else if xp&&yp&&x.Modified.Equal(y.Modified){op="conflict"}
 case "mirror":if xp{op="copy-right"}else{op="delete-right"}
 case "custom":if xp&&!yp{op=r.LeftOnly}else if yp&&!xp{op=r.RightOnly}else{op=r.Different};if op==""{op="skip"}
 case "two-way":
 if old==nil{if xp&&!yp{op="copy-right"}else if yp&&!xp{op="copy-left"}else{op="conflict"};break}
 l,lp:=old.Left[k];rr,rp:=old.Right[k]
 lc,rc:=!equalPresent(x,xp,l,lp,o),!equalPresent(y,yp,rr,rp,o)
 if lc&&rc{op="conflict"}else if lc{if xp{op="copy-right"}else{op="delete-right"}}else if rc{if yp{op="copy-left"}else{op="delete-left"}}else{op="conflict"}
 }}
 switch op{
 case "copy-right":if !xp{return nil,fmt.Errorf("missing source %s",k)};if x.Directory{op="mkdir-right"}
 case "copy-left":if !yp{return nil,fmt.Errorf("missing source %s",k)};if y.Directory{op="mkdir-left"}
 case "delete-right":if !yp{return nil,fmt.Errorf("missing target %s",k)};if y.Directory{op="rmdir-right"}
 case "delete-left":if !xp{return nil,fmt.Errorf("missing target %s",k)};if x.Directory{op="rmdir-left"}
 case "skip","conflict":
 default:return nil,fmt.Errorf("invalid operation %s",op)
 }
 out=append(out,Operation{k,op})
 }
 rank:=func(s string)int{if strings.HasPrefix(s,"mkdir"){return 0};if strings.HasPrefix(s,"rmdir"){return 2};return 1}
 sort.Slice(out,func(i,j int)bool{a,b:=out[i],out[j];ra,rb:=rank(a.Kind),rank(b.Kind);if ra!=rb{return ra<rb};if ra==2{return a.Path>b.Path};return a.Path<b.Path})
 return out,nil
}
