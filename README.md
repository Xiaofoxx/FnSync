# FnSync

面向飞牛 fnOS 的原生文件同步工具。当前 v0.0.1 为只读比较原型，不执行同步。

## 本地测试

```sh
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o fnsync .
./fnsync --root /path/to/test-data
```

访问 http://127.0.0.1:18765 。当前没有身份认证，仅限本地测试，不要直接暴露到网络。

后续：FPK 安装、权限集成、安全同步引擎、双向冲突处理、任务调度。
