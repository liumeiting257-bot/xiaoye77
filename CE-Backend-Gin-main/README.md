# SAAS-Backend-Gin

一个基于 Gin 框架的简单 SAAS 后端应用，提供用户管理、日程管理、Webhook配置、对话管理等功能。使用 SQLite 数据库存储数据，JWT 进行身份认证，并集成 Swagger UI 提供 API 文档。

## 功能特性

- 用户注册和登录
- JWT 身份认证
- 用户个人资料管理（查看、更新）
- 用户查询和删除（需要认证）
- 日程管理（创建、查看、更新、删除日程）
- Webhook配置管理（配置推送通知）
- 对话管理（创建对话、添加消息）
- SQLite 数据库存储
- Swagger API 文档

## 技术栈

- **框架**: Gin (Go web framework)
- **数据库**: SQLite with GORM
- **认证**: JWT (JSON Web Tokens)
- **密码加密**: bcrypt
- **文档**: Swagger (swaggo)

## 安装和运行

### 前置要求

- Go 1.24 或更高版本

### 步骤

1. 克隆项目或进入项目目录：

   ```bash
   cd /path/to/SAAS-Backend-Gin
   ```

2. 安装依赖：

   ```bash
   go mod tidy
   ```

3. 运行应用：

   ```bash
   go run main.go
   ```

   服务器将在 `http://localhost:8080` 启动。

4. 访问 API 文档：

   打开浏览器访问 `http://localhost:8080/swagger/index.html` 查看 Swagger UI。

## API 接口

### 公开接口

- `POST /register` - 用户注册
  - 请求体: `{ "name": "用户名", "email": "邮箱", "password": "密码" }`
  - 响应: 用户信息和 JWT token

- `POST /login` - 用户登录
  - 请求体: `{ "email": "邮箱", "password": "密码" }`
  - 响应: 用户信息和 JWT token

### 需要认证的接口 (需要 Bearer Token)

- `GET /profile` - 获取当前用户个人资料
- `PUT /profile` - 更新当前用户个人资料
- `GET /users/:id` - 查询指定用户
- `DELETE /users/:id` - 删除指定用户

### 认证方式

在请求头中添加 `Authorization: Bearer <token>`，其中 `<token>` 是登录或注册时获得的 JWT token。

## 项目结构

```
.
├── main.go              # 应用入口
├── go.mod               # Go 模块文件
├── go.sum               # Go 依赖校验文件
├── README.md            # 项目说明
├── .gitignore           # Git 忽略文件
├── docs/                # Swagger 文档
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── handlers/            # 请求处理器
│   └── user.go
├── middleware/          # 中间件
│   └── auth.go
├── models/              # 数据模型
│   └── user.go
└── store/               # 数据库存储
    └── store.go
```

## 注意事项

- JWT secret 目前硬编码为 `change_this_secret`，请在生产环境中使用环境变量或配置文件加载安全的密钥。
- 数据库文件 `saas.db` 将在项目根目录生成。
- 密码使用 bcrypt 加密存储。
- 用户邮箱唯一，不能重复注册。

## 开发

如果需要重新生成 Swagger 文档：

```bash
swag init
```

## 许可证

Apache 2.0
