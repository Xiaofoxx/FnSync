package main
import("context";"os";"path/filepath";"testing")
func TestCopyNew(t *testing.T){
 a,b:=t.TempDir(),t.TempDir()
 if e:=os.WriteFile(filepath.Join(a,"file"),[]byte("data"),0600);e!=nil{t.Fatal(e)}
 if e:=copyNew(context.Background(),a,b,"file");e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(a,"file"),[]byte("changed"),0600);e!=nil{t.Fatal(e)}
 if e:=copyNew(context.Background(),a,b,"file");e==nil{t.Fatal("overwrote")}
 got,e:=os.ReadFile(filepath.Join(b,"file"));if e!=nil||string(got)!="data"{t.Fatal(string(got),e)}
 if e:=copyNew(context.Background(),a,b,"../file");e==nil{t.Fatal("traversal")}
 if e:=copyNew(context.Background(),a,a,"file");e==nil{t.Fatal("overlap")}
}
func TestCopyNewSymlink(t *testing.T){
 a,b,c:=t.TempDir(),t.TempDir(),t.TempDir()
 if e:=os.Mkdir(filepath.Join(a,"sub"),0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(a,"sub","file"),[]byte("data"),0600);e!=nil{t.Fatal(e)}
 if e:=os.Symlink(c,filepath.Join(b,"sub"));e!=nil{t.Fatal(e)}
 if e:=copyNew(context.Background(),a,b,"sub/file");e==nil{t.Fatal("symlink")}
 if _,e:=os.Stat(filepath.Join(c,"file"));!os.IsNotExist(e){t.Fatal(e)}
}
func TestCopyNewCanceled(t *testing.T){
 a,b:=t.TempDir(),t.TempDir()
 if e:=os.WriteFile(filepath.Join(a,"file"),[]byte("data"),0600);e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if e:=copyNew(ctx,a,b,"file");e==nil{t.Fatal("canceled copy succeeded")}
 if _,e:=os.Stat(filepath.Join(b,"file"));!os.IsNotExist(e){t.Fatal(e)}
}
