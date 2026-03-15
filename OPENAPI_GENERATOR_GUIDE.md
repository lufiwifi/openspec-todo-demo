# OpenAPI Generator 使用指南

本文档记录了在开发 Todo List API 过程中使用的所有 OpenAPI Generator 命令。

## 一、安装 OpenAPI Generator

### 方式 1：使用 npm（推荐）

```bash
# 全局安装
npm install -g @openapitools/openapi-generator-cli

# 验证安装
openapi-generator-cli version
```

### 方式 2：使用 Docker

```bash
# 拉取镜像
docker pull openapitools/openapi-generator-cli

# 使用（通过别名）
alias openapi-generator-cli='docker run --rm -v $(pwd):/local openapitools/openapi-generator-cli'
```

### 方式 3：直接下载 JAR

```bash
# 下载最新版本
wget https://repo1.maven.org/maven2/org/openapitools/openapi-generator-cli/7.20.0/openapi-generator-cli-7.20.0.jar -O openapi-generator-cli.jar

# 运行
java -jar openapi-generator-cli.jar help
```

## 二、核心命令详解

### 1. 生成服务端代码

```bash
# 生成 Go Gin 服务端代码
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g go-gin-server \
  -o server

# 参数说明：
# -i, --input-spec      OpenAPI 规范文件路径
# -g, --generator-name  代码生成器名称（见下文列表）
# -o, --output          输出目录
```

### 2. 验证 OpenAPI 规范

```bash
# 检查规范是否有错误
openapi-generator-cli validate -i todo-api.yaml

# 预期输出：
# Validating spec (todo-api.yaml)
# No validation issues detected.
```

### 3. 查看支持的生成器

```bash
# 列出所有支持的生成器
openapi-generator-cli list

# 搜索特定生成器
openapi-generator-cli list | grep go
openapi-generator-cli list | grep python
```

### 4. 生成不同语言的代码

```bash
# Go 服务端（Gin 框架）
openapi-generator-cli generate -i todo-api.yaml -g go-gin-server -o server/go

# Go 客户端
openapi-generator-cli generate -i todo-api.yaml -g go -o client/go

# Python 客户端
openapi-generator-cli generate -i todo-api.yaml -g python -o client/python

# TypeScript 客户端
openapi-generator-cli generate -i todo-api.yaml -g typescript-axios -o client/ts

# Java 服务端（Spring Boot）
openapi-generator-cli generate -i todo-api.yaml -g spring -o server/java
```

### 5. 生成文档

```bash
# HTML 文档
openapi-generator-cli generate -i todo-api.yaml -g html2 -o docs/html

# Markdown 文档
openapi-generator-cli generate -i todo-api.yaml -g markdown -o docs/md

# Postman Collection
openapi-generator-cli generate -i todo-api.yaml -g postman-collection -o docs/postman
```

## 三、高级选项

### 1. 自定义包名

```bash
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g go-gin-server \
  -o server \
  --package-name todoapi \
  --git-user-id lufiwifi \
  --git-repo-id openspec-todo-demo
```

### 2. 配置文件方式

创建 `openapitools.json` 文件：

```json
{
  "$schema": "./node_modules/@openapitools/openapi-generator-cli/config.schema.json",
  "spaces": 2,
  "generator-cli": {
    "version": "7.20.0",
    "generators": {
      "go-server": {
        "generatorName": "go-gin-server",
        "inputSpec": "./todo-api.yaml",
        "output": "./server",
        "additionalProperties": {
          "packageName": "todoapi"
        }
      }
    }
  }
}
```

然后运行：

```bash
openapi-generator-cli generate
```

### 3. 只生成特定文件

```bash
# 使用 .openapi-generator-ignore 文件
# 在输出目录创建此文件，列出不需要生成的文件

echo "go/README.md" > server/.openapi-generator-ignore
echo "Dockerfile" >> server/.openapi-generator-ignore
```

## 四、常用生成器列表

### 服务端

| 语言/框架 | 生成器名称 | 说明 |
|-----------|-----------|------|
| Go | `go-gin-server` | Gin 框架 |
| Go | `go-server` | 标准库实现 |
| Java | `spring` | Spring Boot |
| Python | `python-flask` | Flask 框架 |
| Node.js | `nodejs-express-server` | Express 框架 |
| TypeScript | `typescript-node` | Node.js + TypeScript |

### 客户端

| 语言 | 生成器名称 | 说明 |
|------|-----------|------|
| Go | `go` | Go 客户端 |
| Python | `python` | Python 客户端 |
| TypeScript | `typescript-axios` | Axios + TypeScript |
| TypeScript | `typescript-fetch` | Fetch API + TypeScript |
| Java | `java` | Java 客户端 |
| JavaScript | `javascript` | JavaScript 客户端 |

### 文档/工具

| 类型 | 生成器名称 | 说明 |
|------|-----------|------|
| HTML | `html2` | 美观的 HTML 文档 |
| Markdown | `markdown` | Markdown 格式文档 |
| Postman | `postman-collection` | Postman 集合 |
| cURL | `bash` | cURL 脚本 |

## 五、工作流程示例

### 完整的开发流程

```bash
# 1. 编写/修改 OpenAPI 规范
vim todo-api.yaml

# 2. 验证规范
openapi-generator-cli validate -i todo-api.yaml

# 3. 生成服务端代码
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g go-gin-server \
  -o server

# 4. 实现业务逻辑（修改生成的代码）
# - 编辑 go/api_todos.go 实现接口
# - 编辑 go/store.go 添加数据存储

# 5. 编译运行
cd server
go mod tidy
go build -o todo-server main.go
./todo-server

# 6. 生成客户端代码供前端使用
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g typescript-axios \
  -o ../client
```

## 六、故障排除

### 1. Java 未安装

```bash
# Ubuntu/Debian
sudo apt-get install default-jre

# CentOS/RHEL
sudo yum install java-11-openjdk
```

### 2. 代码格式问题

```bash
# 设置 Go 格式化工具
export GO_POST_PROCESS_FILE="/usr/local/bin/gofmt -w"

# 生成时启用后处理
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g go-gin-server \
  -o server \
  --enable-post-process-file
```

### 3. 版本管理

```bash
# 查看可用版本
openapi-generator-cli version-manager list

# 切换到特定版本
openapi-generator-cli version-manager set 7.19.0

# 查看当前版本
openapi-generator-cli version
```

## 七、参考资源

- [OpenAPI Generator 官方文档](https://openapi-generator.tech/docs/)
- [OpenAPI 3.0 规范](https://spec.openapis.org/oas/v3.0.3)
- [Swagger Editor](https://editor.swagger.io/) - 在线编辑 OpenAPI 规范
- [GitHub 仓库](https://github.com/OpenAPITools/openapi-generator)

## 八、项目实际使用的命令

```bash
# 安装 OpenAPI Generator
npm install -g @openapitools/openapi-generator-cli

# 安装 Java 运行时（必需）
apt-get install -y default-jre

# 生成 Go Gin 服务端代码
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g go-gin-server \
  -o server

# 验证规范
openapi-generator-cli validate -i todo-api.yaml

# 查看所有可用生成器
openapi-generator-cli list
```
