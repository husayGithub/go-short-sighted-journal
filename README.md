# Go 短视反思打卡后端

这是一个基于 Go + Gin + MySQL 的后端服务，用于支持"8 周个人短视反思打卡计划"小程序。

## 项目结构

```
go-short-sighted-journal/
├── main.go                 # 主入口
├── config/
│   └── config.yaml        # 配置文件
├── router/
│   └── router.go          # 路由配置
├── controller/
│   ├── record.go          # 打卡记录控制器
│   └── quote.go           # 激励语控制器
├── model/
│   ├── user.go            # 用户模型
│   ├── record.go          # 记录模型
│   └── quote.go           # 激励语模型
├── db/
│   └── mysql.go           # 数据库连接
├── init.sql               # 数据库初始化脚本
└── README.md
```

## 快速开始

### 1. 配置数据库

修改 `config/config.yaml` 中的数据库配置：

```yaml
server:
  port: 8080

database:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "yourpassword"
  name: "short_sighted_journal"
```

### 2. 初始化数据库

执行 `init.sql` 脚本创建数据库和表：

```bash
mysql -u root -p < init.sql
```

### 3. 安装依赖

```bash
go mod tidy
```

### 4. 运行服务

```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动。

## API 接口

### 1. 获取每日激励语

**GET** `/api/quote/today`

**响应示例：**
```json
{
  "id": 1,
  "day_index": 1,
  "text": "今天是第一天，开始记录你的短视行为，迈出改变的第一步！"
}
```

### 2. 创建打卡记录

**POST** `/api/record`

**请求体：**
```json
{
  "user_id": 1,
  "day_index": 1,
  "short_sighted_behavior": "刷了两小时短视频",
  "delayed_success": "本可以学习新技能",
  "long_term_action": "明天设定30分钟学习时间",
  "reflection": "需要提高自制力"
}
```

**响应示例：**
```json
{
  "message": "打卡成功"
}
```

### 3. 获取打卡记录列表

**GET** `/api/record/list?user_id=1`

**响应示例：**
```json
[
  {
    "day_index": 1,
    "short_sighted_behavior": "刷了两小时短视频",
    "delayed_success": "本可以学习新技能",
    "long_term_action": "明天设定30分钟学习时间",
    "reflection": "需要提高自制力",
    "date": "2025-10-17"
  }
]
```

## 数据库表结构

### users 表
- id: 用户ID
- openid: 微信 openid
- nickname: 昵称
- created_at: 创建时间

### records 表
- id: 记录ID
- user_id: 用户ID
- day_index: 第几天（1-56）
- date: 日期
- short_sighted_behavior: 短视行为
- delayed_success: 被延迟的成功
- long_term_action: 长期行动
- reflection: 反思
- created_at: 创建时间

### quotes 表
- id: 激励语ID
- day_index: 第几天（1-56）
- text: 激励语内容

## 技术栈

- **Web框架**: Gin
- **数据库**: MySQL
- **配置管理**: YAML
- **数据库驱动**: go-sql-driver/mysql

## 注意事项

1. 确保 MySQL 服务已启动
2. 确保数据库配置正确
3. 数据库已预置 56 条激励语，对应 8 周（56 天）
4. 可根据实际需求修改激励语内容

## 测试接口

启动服务后，可以使用以下命令测试接口：

### 1. 获取激励语
```bash
curl http://localhost:8080/api/quote/today
```

### 2. 创建打卡记录
```bash
curl -X POST http://localhost:8080/api/record \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "day_index": 1,
    "short_sighted_behavior": "刷了2小时短视频",
    "delayed_success": "本可以学习新技能",
    "long_term_action": "明天设定30分钟学习时间",
    "reflection": "需要提高自制力"
  }'
```

### 3. 查询打卡记录
```bash
curl http://localhost:8080/api/record/list?user_id=1
```

## 下一步计划

### 功能扩展
- [ ] 添加用户认证（微信登录）
- [ ] 添加数据统计功能（完成天数、连续打卡等）
- [ ] 添加提醒推送功能
- [ ] 完善错误处理和日志记录
- [ ] 添加单元测试

### 优化建议
- [ ] 添加接口限流和防刷机制
- [ ] 添加数据缓存（Redis）
- [ ] 优化数据库查询性能
- [ ] 添加 API 文档（Swagger）
- [ ] 配置 CORS 跨域支持

## 部署建议

1. **本地开发环境**
   - 使用 `go run main.go` 直接运行
   - 修改 `config.yaml` 配置本地数据库

2. **生产环境部署**
   ```bash
   # 编译二进制文件
   go build -o short-sighted-journal
   
   # 后台运行
   nohup ./short-sighted-journal > app.log 2>&1 &
   ```

3. **Docker 部署**（待添加 Dockerfile）
   - 使用 Docker Compose 同时部署应用和 MySQL
   - 方便环境隔离和快速部署
