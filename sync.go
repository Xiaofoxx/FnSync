package main

import (
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)

func within(root,p string) bool {
 rel,e:=filepath.Rel(root,p)
 return e==nil && rel!=".." && !strings.HasPrefix(rel,"../")
}

// copyNew never replaces an existing destination. Roots must be trusted,
// dedicated directories not concurrently modified by untrusted processes.
func copyNew(ctx context.Context,source,target,rel string) error {
 if !filepath.IsLocal(rel)||rel=="." {return fmt.Errorf("invalid relative path")}
 a,e:=filepath.EvalSymlinks(source);if e!=nil{return e}
 b,e:=filepath.EvalSymlinks(target);if e!=nil{return e}
 a,e=filepath.Abs(a);if e!=nil{return e};b,e=filepath.Abs(b);if e!=nil{return e}
 if within(a,b)||within(b,a){return fmt.Errorf("overlapping roots")}
 src:=filepath.Join(a,rel);dst:=filepath.Join(b,rel)
 resolved,e:=filepath.EvalSymlinks(src);if e!=nil{return e};if resolved!=src{return fmt.Errorf("symlink source")}
 in,e:=os.Open(src);if e!=nil{return e};defer in.Close()
 before,e:=in.Stat();if e!=nil{return e};if !before.Mode().IsRegular(){return fmt.Errorf("not regular")}
 parent:=b
 for _,part:=range strings.Split(filepath.Dir(rel),string(os.PathSeparator)){
 if part=="."{continue};parent=filepath.Join(parent,part)
 e=os.Mkdir(parent,0700);if e!=nil&&!os.IsExist(e){return e}
 st,e:=os.Lstat(parent);if e!=nil{return e};if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return fmt.Errorf("unsafe destination directory")}
 }
 tmp,e:=os.CreateTemp(parent,".fnsync-");if e!=nil{return e};defer os.Remove(tmp.Name());defer tmp.Close()
 h:=sha256.New()
 n,e:=io.Copy(io.MultiWriter(tmp,h),contextReader{ctx,in});if e!=nil{return e}
 after,e:=in.Stat();if e!=nil{return e};if n!=before.Size()||after.Size()!=before.Size()||!after.ModTime().Equal(before.ModTime()){return fmt.Errorf("source changed")}
 if _,e=tmp.Seek(0,0);e!=nil{return e};check:=sha256.New();if _,e=io.Copy(check,contextReader{ctx,tmp});e!=nil{return e}
 if string(h.Sum(nil))!=string(check.Sum(nil)){return fmt.Errorf("verification failed")}
 if e=os.Chtimes(tmp.Name(),before.ModTime(),before.ModTime());e!=nil{return e}
 if e=tmp.Sync();e!=nil{return e};if e=tmp.Close();e!=nil{return e}
 if e=ctx.Err();e!=nil{return e}
 // Hard-link publication is atomic and fails if destination exists.
 if e=os.Link(tmp.Name(),dst);e!=nil{return e}
 dir,e:=os.Open(parent);if e!=nil{return e};defer dir.Close();return dir.Sync()
}
type contextReader struct{ctx context.Context;r io.Reader}
func(c contextReader)Read(p []byte)(int,error){if e:=c.ctx.Err();e!=nil{return 0,e};return c.r.Read(p)}
