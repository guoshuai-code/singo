# singo

基于 [Gin](https://github.com/gin-gonic/gin) 的 Go 练习项目，fork 自 [Gourouting/singo](https://github.com/Gourouting/singo)，用于练习 RESTful API 开发。

## 技术栈

Gin · GORM (MySQL) · go-redis · gin-session · godotenv · httpexpect

## 环境要求

- Go 1.25+
- MySQL
- Redis

## 快速开始

1. 安装依赖（`go.sum` 未入库，首次需重新生成）

```bash
go mod tidy
```

2. 配置环境变量：复制 `.env.example` 为 `.env` 并填写数据库、Redis 信息

```bash
cp .env.example .env
```

3. 启动服务，监听 `:3000`

```bash
go run main.go
```

## 接口

| 方法 | 路径 | 说明 | 需登录 |
|---|---|---|---|
| POST | `/api/v1/ping` | 连通性测试 | 否 |
| POST | `/api/v1/user/register` | 注册 | 否 |
| POST | `/api/v1/user/login` | 登录 | 否 |
| GET | `/api/v1/user/:id` | 用户详情（按 ID） | 否 |
| GET | `/api/v1/user/detail` | 当前用户详情 | 否 |
| GET | `/api/v1/user/list` | 用户列表 | 否 |
| GET | `/api/v1/user/me` | 当前登录用户 | 是 |
| DELETE | `/api/v1/user/logout` | 退出登录 | 是 |

## 测试

```bash
go test ./...
```

## 目录结构

```
api/         接口处理
service/     业务逻辑
model/       数据模型与数据库
serializer/  响应结构
server/      路由
middleware/  中间件（Session / CORS / 鉴权）
conf/        配置与多语言
cache/       Redis
test/        接口测试
```

## 说明

- 敏感配置只放 `.env`（已 gitignore），不要提交
- 原始项目仓库保留为 `upstream`，可用 `git fetch upstream` 同步上游更新
