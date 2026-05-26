# Backend 结构

## 目录结构

```
backend/
├── main.go              # 程序入口，HTTP 服务器
├── go.mod / go.sum      # Go 依赖
├── customer.db          # SQLite 数据库文件
├── server               # 编译后的可执行文件
├── cmd/
│   └── insert.go        # 数据插入工具（CLI）
├── etc/
│   └── config.yaml      # 配置文件
├── api/                 # (空目录，可能是旧结构)
└── internal/
    ├── handler/
    │   └── customerhandler.go  # HTTP 处理器
    ├── logic/
    │   ├── customerlistlogic.go   # 列表查询业务逻辑
    │   └── customerimportlogic.go # 导入业务逻辑
    ├── model/
    │   └── customer.go      # GORM 数据模型
    └── svc/
        └── context.go      # 服务上下文（注入 DB 配置）
```

## 层级关系

```
main.go
  └── Router → Handler (customerhandler.go)
                 └── Logic (customerlistlogic / customerimportlogic)
                        └── Model (customer.go) + DB
```

## API 端点

- `GET /api/customer/version` — 列表查询
- `POST /api/customer/version` — 导入 XLS/XLSX

## 启动方式

```bash
cd backend
go run main.go   # 读取 etc/config.yaml
```