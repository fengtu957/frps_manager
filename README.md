# FRPS Manager - 完全由AI工具生成

通过网页形式管理多个 FRPS Docker 容器的方案。每个 FRPS 实例对应一个 Docker 容器，同时自动处理对应的阿里云安全组规则。

## 功能特性

- 🚀 **FRPS 实例管理**：通过 Web 界面创建、删除、暂停、恢复 FRPS 实例
- 🐳 **Docker 容器管理**：每个 FRPS 实例对应一个独立的 Docker 容器
- ☁️ **阿里云安全组**：自动管理阿里云 ECS 安全组规则，创建实例时自动添加规则，删除时自动清理
- 📊 **Web 界面**：提供友好的可视化操作界面

## 技术栈

- Go 1.24 + Kratos v2
- SQLite 数据库
- Docker
- 阿里云 ECS SDK

## 快速开始

### 前置要求

- Go 1.24 或更高版本
- Docker 和 Docker API 访问权限
- （可选）阿里云账号和 AccessKey（用于安全组管理）

### 安装

1. 克隆项目：
```bash
git clone <repository-url>
cd frps_manager
```

2. 安装依赖：
```bash
go mod download
```

3. 生成依赖注入代码：
```bash
go generate ./cmd/app
```

4. 配置环境变量或编辑配置文件：
```bash
cp configs/config.yaml configs/config.yaml.local
# 编辑 configs/config.yaml.local
```

### 配置说明

主要配置项位于 `configs/config.yaml`：

```yaml
server:
  http:
    addr: 0.0.0.0:8888          # HTTP 服务监听地址
    timeout: 10                  # 请求超时时间（秒）
  
  auth:
    username: admin              # 管理员用户名（可通过环境变量 ADMIN_USERNAME 覆盖）
    password: admin123            # 管理员密码（可通过环境变量 ADMIN_PASSWORD 覆盖）
    session_timeout: 1800         # 会话过期时间（秒）
  
  database:
    sqlite_path: ./data/frps_manager.db  # SQLite 数据库路径
  
  docker:
    host: unix:///var/run/docker.sock    # Docker 连接地址
    # Windows: npipe:////./pipe/docker_engine
    # Linux/Mac: unix:///var/run/docker.sock
    # 远程: tcp://host:port
  
  frps:
    image: snowdreamtech/frps:latest     # FRPS Docker 镜像
    config_dir: ./data/frps_configs      # FRPS 配置文件目录
    server_host:                          # FRPS 服务器地址（可选）
  
  aliyun:
    access_key_id:                        # 阿里云 AccessKeyId
    access_key_secret:                    # 阿里云 AccessKeySecret
    region_id:                            # 地域ID，例如 cn-hangzhou
    security_group_id:                    # 安全组ID
```

## 环境变量

支持通过环境变量覆盖配置项：

- `ADMIN_USERNAME`：管理员用户名
- `ADMIN_PASSWORD`：管理员密码
- `DATABASE_PATH`：数据库文件路径
- `DOCKER_HOST`：Docker 连接地址
- `FRPS_CONFIG_DIR`：FRPS 配置文件目录
- `FRPS_DOCKER_CONFIG_DIR`：FRPS 配置文件在宿主机上的物理路径
- `FRPS_SERVER_HOST`：FRPS 服务器地址
- `ALIYUN_ACCESS_KEY_ID`：阿里云 AccessKeyId
- `ALIYUN_ACCESS_KEY_SECRET`：阿里云 AccessKeySecret
- `ALIYUN_REGION_ID`：阿里云地域ID
- `ALIYUN_SECURITY_GROUP_ID`：阿里云安全组ID

### 运行

#### 本地运行

```bash
go run ./cmd/app -conf ./configs
```

#### Docker 运行

1. 构建镜像：
```bash
docker build -t frps-manager:latest .
```

2. 运行容器：
```bash
docker run -d \
  --name frps-manager \
  -p 8888:8888 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/data:/app/data \
  -v $(pwd)/configs:/app/configs \
  -e ADMIN_USERNAME=admin \
  -e ADMIN_PASSWORD=your_password \
  frps-manager:latest
```

## Web 界面

访问以下 URL 使用 Web 界面：

- **登录页面**：http://localhost:8888/login
- **仪表板**：http://localhost:8888/dashboard

默认用户名和密码在配置文件中设置（默认：admin/admin123）。


## 注意事项

1. 确保应用有权限访问 Docker API
2. 创建实例前会自动检测端口是否被占用
3. 删除 FRPS 实例时会自动清理相关的阿里云安全组规则
4. 配置文件存储在 `data/frps_configs` 目录
5. 数据库文件存储在 `data/frps_manager.db`
6. FRPS_DOCKER_CONFIG_DIR 是物理机地址 而 FRPS_CONFIG_DIR 是挂载这个物理机地址的docker 内部地址。

## 许可证

本项目采用 [MIT 许可证](LICENSE) 开源。

MIT 许可证是一个非常宽松的开源许可证，允许您：
- ✅ 商业使用
- ✅ 修改代码
- ✅ 分发代码
- ✅ 私人使用

唯一的要求是保留原始的版权声明和许可证声明。

## 贡献

欢迎提交 Issue 和 Pull Request！

## 版本历史

- **v0.1.0**：初始版本

