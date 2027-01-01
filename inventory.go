package main

import (
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "io/fs"
 "os"
 "path/filepath"
 "strings"
 "time"
)

type ScanOptions struct { CompareMode string; TimeTolerance time.Duration; Rules Rules }
type FileInfo struct { Size int64; Modified time.Time; Digest string; Directory bool }
type Inventory map[string]FileInfo

func inventory(ctx context.Context,root string,o ScanOptions)(Inventory,error){
 switch o.CompareMode{case "time-size","size","content":default:return nil,fmt.Errorf("invalid comparison mode")}
 root,e:=filepath.EvalSymlinks(root);if e!=nil{return nil,e}
 st,e:=os.Stat(root);if e!=nil{return nil,e};if !st.IsDir(){return nil,fmt.Errorf("not directory")}
 out:=Inventory{}
 e=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{
 if e!=nil{return e};if e=ctx.Err();e!=nil{return e};if p==root{return nil}
 rel,e:=filepath.Rel(root,p);if e!=nil{return e};rel=filepath.ToSlash(rel)
 if strings.HasPrefix(d.Name(),".fnsync-"){if d.IsDir(){return filepath.SkipDir};return nil}
 if d.Type()&os.ModeSymlink!=0{return nil}
 if d.IsDir(){if allowed(rel,o.Rules){out[rel]=FileInfo{Directory:true}};return nil}
 if !allowed(rel,o.Rules){return nil}
 st,e:=d.Info();if e!=nil{return e};if !st.Mode().IsRegular(){return nil}
 v:=FileInfo{Size:st.Size(),Modified:st.ModTime()}
 if o.CompareMode=="content"{
 f,e:=os.Open(p);if e!=nil{return e};defer f.Close()
 before,e:=f.Stat();if e!=nil{return e};if !os.SameFile(st,before){return fmt.Errorf("file replaced: %s",rel)}
 h:=sha256.New();n,e:=io.Copy(h,contextReader{ctx,f});if e!=nil{return e}
 after,e:=f.Stat();if e!=nil{return e};if n!=st.Size()||after.Size()!=st.Size()||!after.ModTime().Equal(st.ModTime()){return fmt.Errorf("file changed: %s",rel)}
 v.Digest=fmt.Sprintf("%x",h.Sum(nil))
 }
 out[rel]=v;return nil
 });return out,e
}
func equivalent(a,b FileInfo,o ScanOptions)bool{
 if a.Directory!=b.Directory{return false};if a.Directory{return true}
 if a.Size!=b.Size{return false}
 switch o.CompareMode{case "size":return true;case "content":return a.Digest!=""&&a.Digest==b.Digest}
 delta:=a.Modified.Sub(b.Modified);if delta<0{delta=-delta};return delta<=o.TimeTolerance
}
