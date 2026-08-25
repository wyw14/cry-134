基于 Go 实现的 DryDock 项目，一款面向干船坞进排水、坞门和船体支撑的安全联控服务。

服务默认监听 `127.0.0.1:21234`，通过四个运营页面与 JSON API 提供作业、设备、联锁和事件视图。

构建与运行：

```text
go build -mod=vendor ./...
go run ./cmd/drydock
```
