package main

import (
 "context"
 "fmt"
 "os"
 "path/filepath"
 "sync"
)

var executionMu sync.Mutex

// Only trusted directories may be used. Archive must be on the same
// filesystem as the destination for atomic rename and recovery.
func archiveExisting(root,archive,rel string)(string,error){
 if !filepath.IsLocal(rel)||rel=="."{return "",fmt.Errorf("invalid path")}
 p:=filepath.Join(root,rel)
 real,e:=filepath.EvalSymlinks(p);if e!=nil{return "",e};if real!=p{return "",fmt.Errorf("symlink path")}
 st,e:=os.Lstat(p);if e!=nil{return "",e};if !st.Mode().IsRegular(){return "",fmt.Errorf("not regular")}
 if e=os.MkdirAll(archive,0700);e!=nil{return "",e}
 dir,e:=os.MkdirTemp(archive,"version-");if e!=nil{return "",e}
 dst:=filepath.Join(dir,rel)
 if e=os.MkdirAll(filepath.Dir(dst),0700);e!=nil{return "",e}
 // Preserve original inode before removing its directory entry.
 if e=os.Link(p,dst);e!=nil{return "",e}
 if e=os.Remove(p);e!=nil{return "",e}
 return dst,nil
}

func executeOperations(ctx context.Context,left,right string,ops []Operation,allowDestructive bool)(int,error){
 executionMu.Lock();defer executionMu.Unlock()
 a,e:=filepath.EvalSymlinks(left);if e!=nil{return 0,e}
 b,e:=filepath.EvalSymlinks(right);if e!=nil{return 0,e}
 a,e=filepath.Abs(a);if e!=nil{return 0,e};b,e=filepath.Abs(b);if e!=nil{return 0,e}
 if within(a,b)||within(b,a){return 0,fmt.Errorf("overlapping roots")}
 n:=0
 for _,op:=range ops{
 if e=ctx.Err();e!=nil{return n,e}
 if !filepath.IsLocal(op.Path)||op.Path=="."||!allowed(op.Path,Rules{}){return n,fmt.Errorf("unsafe path")}
 src,dst:=a,b
 switch op.Kind{case "skip","conflict":continue;case "copy-left","delete-left":src,dst=b,a;case "copy-right","delete-right":default:return n,fmt.Errorf("unknown operation")}
 p:=filepath.Join(dst,op.Path)
 _,e=os.Lstat(p)
 exists:=e==nil
 if e!=nil&&!os.IsNotExist(e){return n,e}
 deleting:=op.Kind=="delete-left"||op.Kind=="delete-right"
 if deleting&&!exists{continue}
 var backup string
 if exists{
 if !allowDestructive{return n,fmt.Errorf("destructive operation requires approval")}
 archive:=filepath.Join(dst,".fnsync-versions")
 if st,err:=os.Lstat(archive);err==nil&&(!st.IsDir()||st.Mode()&os.ModeSymlink!=0){return n,fmt.Errorf("unsafe archive")}
 backup,e=archiveExisting(dst,archive,op.Path);if e!=nil{return n,e}
 }
 if !deleting{
 if e=copyNew(ctx,src,dst,op.Path);e!=nil{
 if backup!=""{if restoreErr:=os.Link(backup,p);restoreErr!=nil{return n,fmt.Errorf("copy failed: %v; restore failed: %v; backup: %s",e,restoreErr,backup)}}
 return n,e
 }
 }
 n++
 }
 return n,nil
}
