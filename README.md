[中文](README.md) | [English](README.en.md)

# Data-Center

一个前后端一体的数据中心管理服务：Go/Gin 后端 + Vue 3 前端，构建时通过 `go:embed` 将前端产物与 i18n 资源嵌入单一二进制，支持安装为系统服务，并可通过 GitHub Releases 自更新。

## 功能模块

| 模块 | 说明 |
| --- | --- |
| 用户 | 登录 / 注册 / 快速登录（AutoLogin）、JWT 鉴权、用户中心 |
| Frp | Token 管理、端口规则管理、客户端 / 映射查询、frpc 配置生成；frps Webhook 回调（Login / NewProxy）校验 token 与端口规则 |
| 邮件 | 域名管理、邮箱列表、邮件管理（对接 Outlook / Teable API） |
| OpenVPN | 用户管理、IP 组管理、客户端管理（对接 iKuai API） |
| PVE | 节点管理、QEMU 管理、LXC 管理 |
| 管理员 | 用户 / 用户组 / 权限管理、系统设置（站点名、注册确认等）、版本管理 |
| 通用 | 配置读取（`site.name` 等）、中英文 i18n、Swagger 接口文档（`/swagger`） |

## 技术栈

- **后端**：Go 1.26+、Gin、Cobra、go-resty、golang-jwt、go-sql-driver（MySQL）、go-redis、kardianos/service、swaggo
- **前端**：Vue 3、Vite（rolldown）、Naive UI、Pinia（含持久化）、vue-router、axios、vite-plugin-pwa
- **存储**：MySQL（业务数据）、Redis（缓存）

## 目录结构

```
cmd/            CLI 命令（cobra）：run / init / db / service / download / version / test
internal/
  handler/      HTTP 处理层
  service/      业务逻辑层
  repository/   数据库访问层
  models/       数据模型与请求/响应结构
  router/       路由注册
  server/       Gin 服务启动、中间件、静态资源与 Swagger
pkg/            公共工具（配置加载、JWT、响应封装等）
src/            Vue 前端源码（api / components / stores / views / utils）
i18n/          中英文语言包（en.yaml / zh.yaml，嵌入二进制）
config/         配置文件目录
main.go         入口（嵌入 dist 前端产物与 i18n）
Makefile        多平台构建脚本
```

## 配置

运行时从工作目录读取 `config/config.yaml`（参见 `config/example-config.yaml`）：

```yaml
mysql:
  host: 127.0.0.1
  port: 3306
  user: root
  pass: 123456
  name: root
server:
  host: 0.0.0.0
  port: 49180
  debug: false
  ssl:
    enable: false
    port: 443
    cert: ""
    key: ""
redis:
  host: 127.0.0.1
  port: 6379
  pass: redispass
  index: 0
jwt:
  key: <签名密钥>
  issuer: data-center
frps-web:            # frps 的 Web API（用于查询客户端/映射）
  host: 127.0.0.1
  port: 7500
  token: <frps-web token>
ikuai:              # OpenVPN 模块对接的 iKuai API
  address: https://<ikuai>
  key: <ikuai api key>
  verify-tls: false # true 时校验 TLS 证书（默认 false，兼容自签证书）
pve:                # PVE API
  address: https://<pve>
  id: <api id@pve!tokenname>
  token: <api token>
  verify-tls: false # true 时校验 TLS 证书（默认 false，兼容自签证书）
```

## 构建

前置依赖：Go、Node.js（^22.18.0 || >=24.12.0）、Yarn；可选 `swag`、`upx`。

```sh
make prepare      # 建 build 目录、yarn install && yarn build、swag init 生成 docs
make all          # clean + prepare + 构建 linux/windows/darwin 全平台二进制（upx 压缩）
make linux        # 仅构建 Linux（amd64/386/arm64/arm）
make darwin       # 仅构建 macOS（含 universal）
make windows      # 仅构建 Windows
```

产物输出到 `build/`。注意：`main.go` 通过 `//go:embed dist` 嵌入前端产物，**必须先执行前端构建**（`yarn build` 生成 `dist/`），且 `docs/` 由 `swag init` 生成后才能编译通过。

## 运行

```sh
make run                      # 开发模式：yarn dev + go run . run（前端代理 /api → 127.0.0.1:49180）
./data-center run             # 直接启动服务
./data-center init            # 初始化数据库并创建默认 admin 用户（密码随机生成并打印；写入 install.lock 防止重复初始化）
./data-center db create <表名|all>   # 建表（user/permission/group/frp-rule/frp-token/mail-domain/settings/auto-login）
./data-center db drop <表名|all>     # 删表
./data-center service <install|uninstall|start|stop>   # 安装/管理系统服务
./data-center download        # 从 GitHub Releases 下载最新版本自更新
./data-center version         # 查看版本信息
```

接口文档：启动后访问 `http://<host>:<port>/swagger`。

## 鉴权说明

除登录/注册外，API 均需在请求头携带 `Authorization: Bearer <token>`；管理员功能额外校验管理员身份与权限。frps Webhook 回调（Login / NewProxy）通过 frpc 配置的 `metadatas.token` 校验 token 合法性。

## 仓库

<https://github.com/schlibra/data-center>
