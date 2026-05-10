# AI 试穿服务

基于火山引擎的 AI 试穿 Web 应用，支持将人物照片与服装照片合成生成试穿效果。

## 功能

- 上传人物图片和服装图片
- AI 自动识别并合成试穿效果
- 支持图片预览和下载

## 技术栈

- **后端**: Go + Gin
- **存储**: 火山引擎 TOS 对象存储
- **AI**: 火山引擎 ARK 图像生成

## 项目结构

```
BOXProject/
├── main.go                 # 入口
├── config/                 # 配置
├── handlers/               # HTTP 处理器
├── services/               # 业务服务
│   ├── ai.go              # AI 图像生成
│   └── tos.go             # TOS 对象存储
├── utils/                  # 工具函数
└── web/                    # 前端页面
```

## 配置

配置文件为 `config.yaml`，可修改以下配置：

| 配置项 | 说明 |
|--------|------|
| `tos.endpoint` | TOS 服务端点 |
| `tos.region` | 地域 |
| `tos.bucket` | 存储桶名称 |
| `tos.access_key` | Access Key |
| `tos.secret_key` | Secret Key |
| `tos.prefix` | 存储路径前缀 |
| `server.host` | 服务监听地址 |

环境变量（优先级高于配置文件）：

| 环境变量 | 说明 |
|----------|------|
| `TOS_PREFIX` | TOS 存储路径前缀 |
| `ARK_API_KEY` | ARK API 密钥 |

## 运行

```bash
# 启动服务
go run main.go

# 访问前端
http://localhost:8080/

# 调用 API
POST http://localhost:8080/api/generate-image
```

## API

### 生成试穿图片

```bash
curl -X POST http://localhost:8080/api/generate-image \
  -F "person=@person.jpg" \
  -F "clothes=@clothes.jpg"
```

响应：

```json
{
  "code": "success",
  "message": "图片生成并下载成功",
  "data": {
    "remote_url": "https://...",
    "local_path": "downloads/generated_image_xxx.jpeg",
    "served_path": "/downloads/generated_image_xxx.jpeg"
  }
}
```

## 前端依赖

- 无需额外安装，直接访问 `http://localhost:8080/`
