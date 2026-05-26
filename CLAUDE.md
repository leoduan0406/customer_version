# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

客户版本管理系统：Go + go-zero 后端与 Vue-Element-Admin (Vue2) 前端，SQLite 数据库。

## 开发命令

### 后端 (Go)
```bash
cd backend
go mod tidy        # 安装依赖
go run main.go    # 启动服务 (默认读取 etc/config.yaml)
```

### 前端 (Vue)
```bash
cd frontend
npm install       # 安装依赖
npm run dev      # 开发模式
npm run build:prod  # 生产构建
npm run lint     # ESLint 检查
```

### Docker
```bash
docker-compose up --build -d   # 构建并启动
docker-compose logs -f         # 查看日志
docker-compose down            # 停止服务
```

## 架构

### 后端 (go-zero + GORM)
- `main.go` — HTTP 服务器入口，手动路由 `/api/customer/version`
- `internal/handler/` — HTTP 处理器 (ListHandler, ImportHandler)
- `internal/logic/` — 业务逻辑层
- `internal/model/` — 数据模型 (GORM Customer 模型)
- `internal/svc/` — 服务上下文 (注入 DB 配置)

### 前端 (Vue-Element-Admin)
- `src/api/` — 后端 API 调用封装
- `src/views/` — 页面组件 (Dashboard、Login、客户管理)
- `src/router/` — 路由配置，`hidden: true` 可隐藏菜单
- `mock/user.js` — 登录 mock 数据

## 登录账户

| 用户名 | 密码 |
|--------|------|
| admin | admin123 |
| editor | admin123 |

## API 端点

- `GET /api/customer/version` — 查询客户列表 (支持 page, page_size, keyid, customer, ver, up_ver)
- `POST /api/customer/version` — 导入 XLS/XLSX 文件

## 导入数据格式

列: keyid, licno, timestamp, ver, up_ver, customer