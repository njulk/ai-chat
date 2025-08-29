# AI聊天应用 - 元宝AI集成

基于Go语言后端和Vue 3前端的现代化AI聊天应用，集成元宝大模型API。

## 技术架构

### 后端 (Go + Gin)
- **核心框架**: Gin Gonic (高性能HTTP框架)
- **数据库**: GORM ORM (支持SQLite/PostgreSQL)
- **认证**: JWT Token认证
- **AI集成**: 元宝大模型API集成

### 前端 (Vue 3 + Vite)
- **框架**: Vue 3 (组合式API)
- **构建工具**: Vite
- **HTTP客户端**: Axios
- **UI设计**: 现代化聊天界面设计

## 功能特性

- ✅ 用户注册/登录/注销
- ✅ 多会话管理
- ✅ 实时聊天对话
- ✅ 消息历史持久化
- ✅ 元宝AI集成
- ✅ JWT身份认证
- ✅ 响应式界面设计

## 项目结构

```
ai-chat-app/
├── main.go                 # 应用入口
├── go.mod                 # Go模块配置
├── .env.example           # 环境变量示例
├── config/                # 配置管理
│   └── config.go
├── database/              # 数据库层
│   └── database.go
├── models/                # 数据模型
│   └── models.go
├── middleware/            # 中间件
│   └── auth.go
├── services/              # 业务服务
│   ├── auth_service.go
│   ├── chat_service.go
│   └── user_service.go
├── routes/                # 路由定义
│   └── routes.go
└── frontend/              # 前端应用
    ├── package.json
    ├── vite.config.js
    ├── index.html
    └── src/
        ├── main.js
        └── App.vue
```

## 快速开始

### 1. 环境准备

```bash
# 安装Go (1.21+)
# 安装Node.js (16+)
```

### 2. 后端启动

```bash
# 安装Go依赖
go mod download

# 复制环境配置
cp .env.example .env

# 编辑.env文件，配置元宝API密钥等
# YUANBAO_API_KEY=your_actual_api_key

# 启动后端服务
go run main.go
```

### 3. 前端启动

```bash
# 进入前端目录
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

### 4. 访问应用

打开浏览器访问: http://localhost:3000

## API接口文档

### 认证接口
- `POST /api/v1/user/register` - 用户注册
- `POST /api/v1/user/login` - 用户登录  
- `POST /api/v1/user/logout` - 用户注销

### 会话管理
- `POST /api/v1/chat/new` - 创建新会话
- `GET /api/v1/chat/list` - 获取会话列表
- `DELETE /api/v1/chat/:id` - 删除会话

### 对话功能
- `POST /api/v1/chat/:id/message` - 发送消息
- `GET /api/v1/chat/:id/history` - 获取聊天历史

## 数据库设计

### users 表
- id (主键)
- username (唯一)
- password_hash (加密密码)
- created_at/updated_at

### conversations 表  
- id (主键)
- user_id (外键)
- title (会话标题)
- created_at/updated_at

### messages 表
- id (主键)
- conversation_id (外键)
- role (user/assistant)
- content (消息内容)
- created_at

## 配置说明

### 环境变量 (.env)
```ini
SERVER_PORT=8080
DATABASE_TYPE=sqlite
DATABASE_URL=sqlite://chat.db
JWT_SECRET=your-secret-key
YUANBAO_API_KEY=your-yuanbao-api-key
YUANBAO_BASE_URL=https://api.yuanbao.ai
```

### 数据库支持
- **SQLite** (默认): `DATABASE_TYPE=sqlite`, `DATABASE_URL=sqlite://chat.db`
- **PostgreSQL**: `DATABASE_TYPE=postgres`, `DATABASE_URL=host=...`

## 部署说明

### 生产环境部署
```bash
# 构建前端
cd frontend
npm run build

# 构建后端
go build -o ai-chat-app

# 启动服务
./ai-chat-app
```

### Docker部署
```dockerfile
# 可添加Dockerfile支持容器化部署
```

## 注意事项

1. **安全配置**: 生产环境务必修改JWT_SECRET和数据库密码
2. **API密钥**: 妥善保管元宝AI API密钥
3. **数据库备份**: 定期备份重要数据
4. **HTTPS**: 生产环境建议启用HTTPS

## 技术支持

如遇问题请检查：
1. 环境变量配置是否正确
2. 元宝API密钥是否有权限
3. 数据库连接是否正常
4. 端口是否被占用