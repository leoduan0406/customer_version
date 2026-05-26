# 客户版本管理系统

基于 Go + go-zero 后端和 Vue-Element-Admin 前端的客户版本管理系统，支持客户数据的查询、导入和可视化展示。

## 系统架构

- **后端**: Go 1.24.0 + go-zero + GORM + SQLite
- **前端**: Vue-Element-Admin (Vue2)
- **数据库**: SQLite
- **部署**: Docker Compose

## 项目结构

```
customer-version-manager/
├── backend/              # Go 后端
│   ├── api/             # API 定义
│   ├── internal/        # 业务逻辑
│   │   ├── handler/    # HTTP 处理器
│   │   ├── logic/      # 业务逻辑
│   │   ├── model/      # 数据模型
│   │   └── svc/        # 服务上下文
│   └── main.go
├── frontend/            # Vue 前端
│   ├── src/
│   │   ├── api/        # API 调用
│   │   ├── mock/      # 模拟数据
│   │   ├── router/    # 路由配置
│   │   ├── store/     # Vuex 状态管理
│   │   └── views/     # 页面组件
│   └── vue.config.js
├── docker-compose.yml
└── Dockerfile.backend
```

## 快速启动

### 方式一：Docker 部署（推荐）

```bash
# 构建并启动所有服务
docker-compose up --build -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

服务地址：
- 前端: http://localhost:9527
- 后端 API: http://localhost:8888

### 方式二：本地开发

**后端：**

```bash
cd backend

# 安装依赖
go mod tidy

# 启动服务
go run main.go
```

**前端：**

```bash
cd frontend

# 安装依赖
npm install

# 开发模式
npm run dev

# 构建生产版本
npm run build:prod
```

## 登录账户

| 用户名  | 密码      | 角色   |
|---------|-----------|--------|
| admin   | admin123  | 管理员 |
| editor  | admin123  | 编辑   |

## 功能说明

### 1. Dashboard（仪表盘）
- 展示客户版本的分布饼图（按升级版本统计 Top 10）
- 如升级版本为空，则使用当前版本

### 2. 客户管理
- 客户版本列表展示
- 支持按以下字段搜索：
  - KeyID
  - 客户名称
  - 当前版本
  - 升级版本
- 分页展示（每页 10/20/50/100 条）
- 支持导入 XLS/XLSX 文件

### 3. API 接口

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/customer/version` | GET | 查询客户列表（支持分页和搜索） |
| `/api/customer/import` | POST | 导入 XLS/XLSX 文件 |

查询参数：
- `page`: 页码（默认 1）
- `page_size`: 每页条数（默认 10）
- `keyid`: KeyID 模糊搜索
- `customer`: 客户名称模糊搜索
- `ver`: 当前版本模糊搜索
- `up_ver`: 升级版本模糊搜索

## 修改配置

### 修改登录密码

1. 修改前端 mock 数据：`frontend/mock/user.js`
```javascript
const passwords = {
  admin: 'your_new_password',
  editor: 'your_new_password'
}
```

2. 修改登录页面默认值：`frontend/src/views/login/index.vue`
```javascript
loginForm: {
  username: 'admin',
  password: 'your_new_password'
}
```

3. 重新构建部署：
```bash
docker-compose build frontend && docker-compose up -d frontend
```

### 修改导航栏菜单

编辑 `frontend/src/router/index.js`，找到对应的路由，添加或修改 `hidden: true` 可以显示/隐藏菜单项。

## 数据导入格式

导入的 XLS/XLSX 文件应包含以下列：

| 列名 | 说明 |
|------|------|
| keyid | 客户标识 |
| licno | 许可证号 |
| timestamp | 时间戳 |
| ver | 当前版本 |
| up_ver | 升级版本 |
| customer | 客户名称 |

## 停止服务

```bash
docker-compose down
```

如需删除数据卷（清除数据库）：
```bash
docker-compose down -v
```