package main
import ("os";"path/filepath";"testing";"time")
func TestCompare(t *testing.T){
 now:=time.Now()
 a:=map[string]Entry{"a":{1,now},"b":{2,now},"c":{3,now}}
 b:=map[string]Entry{"a":{1,now},"b":{4,now},"d":{1,now}}
 want:=[]string{"equal","different","source-only","target-only"}
 got:=compare(a,b);if len(got)!=len(want){t.Fatal(got)}
 for i,c:=range got{if c.Action!=want[i]{t.Fatal(c)}}
}
func TestScan(t *testing.T){
 d:=t.TempDir()
 if e:=os.WriteFile(filepath.Join(d,"file"),[]byte("abc"),0600);e!=nil{t.Fatal(e)}
 if e:=os.Symlink("file",filepath.Join(d,"link"));e!=nil{t.Fatal(e)}
 a,e:=scan(d);if e!=nil||len(a)!=1||a["file"].Size!=3{t.Fatal(a,e)}
}
