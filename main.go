package main

import (
 "encoding/json"
 "flag"
 "fmt"
 "io/fs"
 "log"
 "net/http"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"
)

type Entry struct { Size int64; Modified time.Time }
type Change struct { Path, Action string }

func scan(root string) (map[string]Entry,error) {
 root,err:=filepath.EvalSymlinks(root); if err!=nil{return nil,err}
 st,err:=os.Stat(root); if err!=nil{return nil,err}; if !st.IsDir(){return nil,fmt.Errorf("not a directory")}
 out:=map[string]Entry{}
 err=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{
 if e!=nil{return e}; if d.Type()&os.ModeSymlink!=0||d.IsDir(){return nil}
 i,e:=d.Info(); if e!=nil{return e}; if !i.Mode().IsRegular(){return nil}
 rel,e:=filepath.Rel(root,p); if e!=nil{return e}; out[rel]=Entry{i.Size(),i.ModTime()}; return nil
 }); return out,err
}
func compare(a,b map[string]Entry) []Change {
 out:=[]Change{}
 for p,x:=range a { y,ok:=b[p]; action:="equal"; if !ok{action="source-only"}else if x.Size!=y.Size||!x.Modified.Equal(y.Modified){action="different"};out=append(out,Change{p,action}) }
 for p:=range b {if _,ok:=a[p];!ok{out=append(out,Change{p,"target-only"})}}
 sort.Slice(out,func(i,j int)bool{return out[i].Path<out[j].Path});return out
}
func main(){
 addr:=flag.String("listen","127.0.0.1:18765","HTTP listen address")
 root:=flag.String("root","","allowed scan root; empty disables scan")
 flag.Parse()
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /health",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");fmt.Fprint(w,"{\"status\":\"ok\",\"version\":\"0.0.1\"}")})
 mux.HandleFunc("GET /",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/html; charset=utf-8");fmt.Fprint(w,page)})
 mux.HandleFunc("POST /compare",func(w http.ResponseWriter,r *http.Request){
 if *root==""{http.Error(w,"scan disabled: configure --root",403);return}
 var q struct{Source,Target string}
 if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,8192)).Decode(&q);e!=nil{http.Error(w,"invalid request",400);return}
 base,e:=filepath.EvalSymlinks(*root);if e!=nil{http.Error(w,"invalid root",500);return};base,e=filepath.Abs(base);if e!=nil{http.Error(w,"invalid root",500);return}
 paths:=[]string{q.Source,q.Target}
 for i,p:=range paths{p,e=filepath.EvalSymlinks(p);if e==nil{p,e=filepath.Abs(p)};if e!=nil{http.Error(w,"invalid directory",400);return};rel,e:=filepath.Rel(base,p);if e!=nil||rel==".."||strings.HasPrefix(rel,"../"){http.Error(w,"outside allowed root",403);return};paths[i]=p}
 a,e:=scan(paths[0]);if e!=nil{http.Error(w,e.Error(),400);return};b,e:=scan(paths[1]);if e!=nil{http.Error(w,e.Error(),400);return}
 w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(compare(a,b))
 })
 log.Fatal((&http.Server{Addr:*addr,Handler:mux,ReadHeaderTimeout:5*time.Second}).ListenAndServe())
}
const page = `<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>FnSync</title><style>body{font:15px system-ui;background:#f4f6fa;color:#182438;max-width:1000px;margin:40px auto;padding:20px}main{background:white;padding:24px;border-radius:12px}section{display:flex;gap:16px}label{flex:1}input{box-sizing:border-box;width:100%;padding:10px;margin:8px 0}button{background:#2563eb;color:white;border:0;padding:12px 24px;border-radius:6px}table{width:100%;border-collapse:collapse;margin-top:20px}td,th{text-align:left;padding:10px;border-bottom:1px solid #ddd}small{color:#64748b}</style><h1>FnSync <small>0.0.1</small></h1><main><h2>文件比较</h2><p>只读预览 · 不修改任何文件</p><section><label>源目录<input id="a" placeholder="/vol1/source"></label><label>目标目录<input id="b" placeholder="/vol1/target"></label></section><button id="go">比较文件</button><p id="status"></p><table><thead><tr><th>相对路径</th><th>比较结果</th></tr></thead><tbody id="rows"></tbody></table></main><script>document.getElementById('go').onclick=async()=>{const s=document.getElementById('status'),t=document.getElementById('rows');t.replaceChildren();s.textContent='比较中';try{const r=await fetch('/compare',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({Source:document.getElementById('a').value,Target:document.getElementById('b').value})});if(!r.ok)throw Error(await r.text());const d=await r.json();for(const x of d){const tr=t.insertRow();tr.insertCell().textContent=x.Path;tr.insertCell().textContent=({'equal':'一致（大小和时间）','different':'存在差异','source-only':'仅源目录','target-only':'仅目标目录'})[x.Action]}s.textContent='共 '+d.length+' 个文件'}catch(e){s.textContent=e.message}}</script></html>`
