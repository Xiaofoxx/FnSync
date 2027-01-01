package main
import("context";"os";"path/filepath";"testing")
func put(t *testing.T,d,n,v string){t.Helper();if e:=os.WriteFile(filepath.Join(d,n),[]byte(v),0600);e!=nil{t.Fatal(e)}}
func TestAdditions(t *testing.T){
 a,b:=t.TempDir(),t.TempDir()
 put(t,a,"new","new");put(t,a,"existing","source");put(t,b,"existing","target");put(t,b,"extra","keep")
 p,e:=makePlan(a,b);if e!=nil{t.Fatal(e)}
 n,e:=applyAdditions(context.Background(),p);if e!=nil||n!=1{t.Fatal(n,e)}
 for k,v:=range map[string]string{"new":"new","existing":"target","extra":"keep"}{got,e:=os.ReadFile(filepath.Join(b,k));if e!=nil||string(got)!=v{t.Fatal(k,string(got),e)}}
}
func TestExpiredPlan(t *testing.T){
 a,b:=t.TempDir(),t.TempDir();put(t,a,"new","one")
 p,e:=makePlan(a,b);if e!=nil{t.Fatal(e)}
 put(t,a,"new","different size")
 if n,e:=applyAdditions(context.Background(),p);e==nil||n!=0{t.Fatal(n,e)}
}
