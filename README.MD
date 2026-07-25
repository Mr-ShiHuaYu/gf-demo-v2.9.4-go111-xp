# gf-demo-v2.9.4-go111-xp

基于 GoFrame v2.9.4 的示例项目，专门针对 **Go 1.11.13** 进行兼容性适配，支持编译出可在 **Windows XP** 系统下运行的 32 位二进制可执行文件。

## 项目特性

- **框架基础**: 基于 [GoFrame](https://goframe.org) v2.9.4 开发
- **定制框架**: 使用适配后的 GoFrame 版本 [Mr-ShiHuaYu/gf](https://github.com/Mr-ShiHuaYu/gf)，确保对旧版 Go 和 Windows XP 的兼容性
- **Go 版本兼容**: 最低兼容 Go 1.11.13，同时支持高版本 Go
- **系统兼容**: 编译产物可在 Windows XP 系统下正常运行
- **数据库支持**:
  - SQLite (通过 sqlitecgo 驱动，CGO 模式)
  - MySQL
- **内置功能**:
  - 管理员后台管理 (`/admin`)
  - 角色权限管理 (`/role`)
  - Swagger API 文档 (`/swagger`)
  - 静态资源服务
  - 模板引擎渲染

## 环境要求

### 编译环境

- **Go 版本**: Go 1.11.13 386（推荐）或更高版本
- **GCC 环境**: 需要提前配置 **32位 GCC** 编译环境（用于 sqlitecgo 的 CGO 编译）
- **GoFrame CLI**: `gf` 命令行工具（用于代码生成和项目构建）
- **g 工具**: 用于管理多版本 Go（可选，用于快速切换 Go 版本）

### 运行环境

- **Windows XP** 及以上版本的 Windows 系统
- 数据库文件（SQLite 模式下使用项目自带的 `gf-demo1.db`）

## 目录结构

```
gf-demo-v2.9.4-go111-xp/
├── api/                  # API 接口定义
│   └── hello/           # Hello 模块 API
├── hack/                # 开发工具配置
│   ├── config.yaml      # gf cli 配置
│   ├── hack-cli.mk      # CLI 相关 Makefile
│   └── hack.mk          # 主 Makefile
├── internal/            # 内部代码（不可导出）
│   ├── cmd/             # 命令行入口
│   ├── consts/          # 常量定义
│   ├── controller/      # 控制器层（HTTP 处理）
│   │   ├── admin/       # 管理员控制器
│   │   └── role/        # 角色控制器
│   ├── dao/             # 数据访问对象层（Data Access Object）
│   ├── logic/           # 业务逻辑层
│   ├── model/           # 模型层
│   │   ├── do/          # 数据操作模型（Data Object）
│   │   └── entity/      # 实体模型（对应数据库表）
│   ├── packed/          # 打包资源（静态文件嵌入）
│   └── service/         # 服务接口层
├── manifest/            # 配置与静态资源清单
│   └── config/          # 配置文件目录
│       └── config.yaml  # 主配置文件
├── public/              # 公开静态资源（Web 访问根目录）
│   ├── admin/           # 后台管理前端资源
│   ├── component/       # UI 组件库
│   ├── html/            # HTML 页面
│   └── plugin/          # 第三方插件
├── template/            # 模板文件（后端渲染）
│   └── admin/           # 管理后台模板
├── tmp/                 # 临时文件（日志、缓存等）
├── utility/             # 公共工具函数
├── build.bat            # Windows 编译脚本
├── go.mod               # Go 模块定义
├── go.sum               # 依赖校验
├── main.go              # 程序入口
├── Makefile             # Makefile 构建脚本
└── gf-demo1.db          # SQLite 数据库文件（示例数据）
```

## 快速开始

### 1. 安装 Go 环境

推荐使用 [g](https://github.com/voidint/g) 工具管理多版本 Go：

```bash
# 安装并切换到 Go 1.11.13 32位版本（推荐，确保 XP 兼容性）
g use 1.11.13-386

# 也可以使用高版本 Go，同样兼容
```

### 2. 配置 32 位 GCC 环境

确保系统中已安装 32 位 MinGW GCC，并将其 `bin` 目录添加到 PATH 环境变量中。

例如（根据实际安装路径调整）：

```
D:\5CPP\RedPanda-CPP\mingw32\bin
```

### 3. 编译项目

在项目根目录下直接运行编译脚本：

```bash
build.bat
```

脚本会自动执行以下操作：

1. 切换 Go 版本到 1.11.13-386（如已安装 g 工具）
2. 配置 GCC 环境变量
3. 拉取 sqlitecgo 驱动依赖
4. 执行 `go mod tidy` 整理依赖
5. 使用 `gf build` 构建 Windows 32 位可执行文件
6. 将 SQLite 数据库文件复制到输出目录

> **注意**: 如果没有安装 `g` 工具，可以注释掉 `build.bat` 中的 `g use` 命令，手动确保 Go 版本和架构正确。

### 4. 运行项目

编译成功后，可执行文件位于 `bin/windows_386/` 目录下：

```bash
cd bin/windows_386
demo1.exe
```

服务启动后，访问以下地址：

| 服务 | 地址 | 说明 |
|------|------|------|
| 主服务 | http://localhost:8199 | 网站首页 |
| 管理后台 | http://localhost:8199/admin/ | 管理员相关接口 |
| 角色管理 | http://localhost:8199/role/ | 角色权限相关接口 |
| Swagger 文档 | http://localhost:8199/swagger | API 接口文档（支持 Try it out） |
| OpenAPI JSON | http://localhost:8199/api.json | OpenAPI 规范 JSON |

## 配置说明

项目配置文件位于 `manifest/config/config.yaml`：

### 服务配置

```yaml
server:
  address: ":8199"              # 服务监听端口
  openapiPath: "/api.json"      # OpenAPI JSON 路径
  swaggerPath: "/swagger"       # Swagger UI 路径
```

### 数据库配置

默认使用 SQLite 数据库：

```yaml
database:
  default:
    link: "sqlite::@file(./gf-demo1.db)"
    debug: true
```

如需切换到 MySQL，修改 `link` 配置即可：

```yaml
database:
  default:
    link: "mysql:用户名:密码@tcp(127.0.0.1:3306)/数据库名"
    debug: true
```

### 日志配置

```yaml
logger:
  level: "all"      # 日志级别
  stdout: true      # 是否输出到控制台

database.logger:
  path: "./tmp/log/gf-demos/sql"  # SQL 日志路径
  level: "all"
  stdout: true
```

### 模板引擎配置

```yaml
viewer:
  paths: ["template"]          # 模板文件目录
  DefaultFile: "index.html"    # 默认模板文件
  Delimiters: ["${", "}"]      # 模板变量分隔符
  AutoEncode: true             # XSS 自动编码
```

## 开发相关

### gf CLI 配置

`hack/config.yaml` 中配置了 `gf` 命令行工具的参数：

```yaml
gfcli:
  gen:
    dao:
      - link: "mysql:root:root@tcp(127.0.0.1:3306)/webman21_admin_swow"
        descriptionTag: true
  build:
    name: "demo1"              # 输出文件名
    arch: "386"                # 目标架构（32位，XP 兼容）
    system: "windows"          # 目标系统
    cgo: true                  # 启用 CGO（SQLite 需要）
    packSrc: "manifest/config,public,template"  # 打包资源
    path: "./bin"              # 输出目录
```

### Go 模块说明

`go.mod` 中的关键依赖：

- **github.com/Mr-ShiHuaYu/gf/v2**: 适配 Go 1.11 的定制版 GoFrame 框架
- **github.com/Mr-ShiHuaYu/gf/contrib/drivers/sqlitecgo/v2**: 适配后的 SQLite CGO 驱动
- **github.com/mattn/go-sqlite3**: SQLite 底层驱动

为了兼容 Go 1.11，`go.mod` 中对多个依赖进行了版本降级（replace）处理。

## Windows XP 兼容性说明

本项目的核心目标之一是确保在 Windows XP 系统上的可用性。为实现这一目标，采取了以下措施：

1. **Go 版本选择**: 使用 Go 1.11.13 编译，这是原生支持 Windows XP 的最后一个 Go 版本
2. **架构选择**: 编译目标设置为 `386`（32位），Windows XP 不支持 64 位 Go 运行时
3. **框架适配**: 使用 [Mr-ShiHuaYu/gf](https://github.com/Mr-ShiHuaYu/gf) 定制框架，移除了不兼容的 API 调用
4. **依赖降级**: 通过 `replace` 指令将多个依赖库降级到兼容 Go 1.11 的版本
5. **CGO 支持**: 启用 CGO 编译 sqlite3，使用 32 位 GCC 确保兼容性

## 常见问题

### Q: 编译时提示 CGO 相关错误

**A**: 请检查：
1. 是否安装了 32 位 MinGW GCC
2. `build.bat` 中的 GCC 路径是否正确
3. 环境变量 PATH 中是否包含 GCC 的 bin 目录

### Q: 编译的 exe 在 XP 上运行报错 "不是有效的 Win32 应用程序"

**A**: 请检查：
1. 是否使用了 386 架构编译（`go env GOARCH` 应为 `386`）
2. 是否使用了过高版本的 Go 编译（推荐 Go 1.11.x）
3. 确认编译时启用了正确的系统目标

### Q: 如何切换到 MySQL 数据库

**A**: 
1. 修改 `manifest/config/config.yaml` 中的 `database.default.link` 为 MySQL 连接串
2. 确保引入了 MySQL 驱动（在 `main.go` 或相关文件中 import）
3. 使用 `gf gen dao` 重新生成 DAO 层代码

## 许可证

本项目作为示例项目，请遵循 GoFrame 及相关依赖的开源协议使用。
