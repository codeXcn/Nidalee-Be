# My Gin App - 开发文档

这是一个使用 Go 和 Gin 框架构建的现代化 Web 服务开发模板。

该模板集成了 GORM、Viper 等最佳实践库，旨在提供一个结构清晰、易于扩展、配置灵活的开发起点。

## 技术栈

- **语言**: Go
- **Web 框架**: Gin
- **ORM**: GORM
- **配置管理**: Viper
- **环境变量**: godotenv

---

## 目录结构

```
.
├── cmd/server/main.go      # 应用主入口
├── configs/                  # 配置文件目录
│   └── config.yaml
├── internal/                 # 内部应用代码
│   └── app/
│       ├── handlers/         # HTTP 处理器 (Controllers)
│       ├── models/           # 数据模型 (GORM Models)
│       ├── router/           # 路由定义
│       └── services/         # 业务逻辑层
├── pkg/                      # 公共库/包
│   └── database/             # 数据库连接与初始化
├── .env.example              # 环境变量示例文件
├── .gitignore                # Git 忽略文件
├── DOC.md                    # 本文档
├── Dockerfile                # Docker 容器化文件
├── go.mod                    # Go 模块依赖
├── go.sum
└── Makefile                  # 常用命令
```

- **`cmd/server/main.go`**: 程序入口，负责初始化配置、数据库、路由并启动服务。
- **`configs`**: 存放 `yaml` 格式的静态配置文件。
- **`internal`**: 项目内部代码，不希望被其他项目引用的部分。
  - **`handlers`**: 负责处理 HTTP 请求，并调用 `services` 来完成业务逻辑。
  - **`models`**: 定义 GORM 数据模型，与数据库表结构对应。
  - **`router`**: 定义 API 路由规则，并将路由与 `handlers` 绑定。
  - **`services`**: 存放核心业务逻辑，供 `handlers` 调用。
- **`pkg`**: 项目公共代码，可以被外部项目引用。例如 `database` 包，负责数据库的连接和实例管理。

---

## 配置管理

项目采用 Viper 进行配置管理，支持多种配置源，并拥有明确的优先级。

**优先级顺序**: **命令行参数 > 环境变量 > `.env` 文件 > `config.yaml` 文件**

1.  **`config.yaml`**: 存放基础的、非敏感的默认配置。
2.  **`.env` 文件**: 用于本地开发，存放敏感信息（如数据库密码）或需要覆盖默认值的配置。**此文件不应提交到 Git**。
3.  **环境变量**: 生产环境的最佳实践。可以直接在服务器上设置环境变量来配置应用。

Viper 会自动将环境变量映射到配置键。映射规则是：**将环境变量名转为大写，并用下划线 `_` 替换点 `.`**。

- `server.port` -> `SERVER_PORT`
- `database.dsn` -> `DATABASE_DSN`

---

## 快速开始

#### 1. 先决条件

- Go (1.21+)
- MySQL 数据库
- Make

#### 2. 安装与配置

```bash
# 1. 克隆项目 (如果需要)
# git clone ...

# 2. 进入项目目录
cd my-gin-app

# 3. 复制 .env 文件
cp .env.example .env

# 4. 修改 .env 文件
# 根据你的本地环境，修改 SERVER_PORT 和 DATABASE_DSN 的值
nano .env
```

**重要**: `DATABASE_DSN` 中指向的数据库需要预先创建好。

#### 3. 运行服务

```bash
make run
```

服务启动时，GORM 会根据 `models` 中的定义，自动在数据库中创建或更新表结构。

---

## 可用命令 (Makefile)

- `make run`: 启动 Web 服务进行开发。
- `make build`: 构建生产环境的二进制可执行文件。
- `make test`: 运行项目中的所有测试。
- `make clean`: 清理构建产物。

---

## API 端点

- **`GET /v1/ping`**: 健康检查接口。
  - **成功响应 (200 OK)**:
    ```json
    {
      "code": 0,
      "data": "pong",
      "msg": "操作成功"
    }
    ```

- **`GET /v1/users`**: 获取所有用户列表。
  - **成功响应 (200 OK)**:
    ```json
    {
      "code": 0,
      "data": [
        {
          "ID": 1,
          "CreatedAt": "2023-10-27T10:00:00Z",
          "UpdatedAt": "2023-10-27T10:00:00Z",
          "DeletedAt": null,
          "name": "Test User",
          "email": "test@example.com"
        }
      ],
      "msg": "操作成功"
    }
    ```

- **`POST /v1/users`**: 注册新用户。
  - **请求体**:
    ```json
    {
      "name": "New User",
      "email": "newuser@example.com"
    }
    ```
  - **成功响应 (200 OK)**:
    ```json
    {
      "code": 0,
      "data": {
        "ID": 2,
        "CreatedAt": "2023-10-27T11:00:00Z",
        "UpdatedAt": "2023-10-27T11:00:00Z",
        "DeletedAt": null,
        "name": "New User",
        "email": "newuser@example.com"
      },
      "msg": "操作成功"
    }
    ```
  - **错误响应 (400 Bad Request)**:
    ```json
    {
      "code": 4001,
      "data": {},
      "msg": "Key: 'RegisterUserInput.Name' Error:Field validation for 'Name' failed on the 'required' tag"
    }
    ```

---

## 如何添加新功能 (示例)

假设我们要添加一个 `Product` 功能。

1.  **创建 Model**: 在 `internal/app/models/` 目录下创建 `product.go` 文件，定义 `Product` 结构体。

2.  **更新数据库迁移**: 在 `cmd/server/main.go` 中，将新的 `Product` 模型添加到 `AutoMigrate` 中。
    ```go
    database.DB.AutoMigrate(&models.User{}, &models.Product{})
    ```

3.  **创建 Handler**: 在 `internal/app/handlers/` 目录下创建 `product_handler.go`，编写处理 `Product` 相关 HTTP 请求的函数。

4.  **注册路由**: 在 `internal/app/router/router.go` 中，添加新的路由并将其指向刚刚创建的 `Handler`。
    ```go
    v1.GET("/products", handlers.GetProducts)
    ```

---

## 容器化 (Docker)

项目提供了一个多阶段构建的 `Dockerfile`，可以轻松将应用打包成一个轻量级的 Docker 镜像。

**构建镜像**:
```bash
docker build -t my-gin-app .
```

**运行容器**:

在运行容器时，可以通过 `-e` 参数来传递环境变量，从而配置容器内的应用。

```bash
docker run -p 8080:8080 -e DATABASE_DSN="your_production_dsn" my-gin-app
```
