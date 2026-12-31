[中文](README.md) | [English](README.en.md)

# Data-Center

一个前后端一体的数据中心管理服务：Go/Gin 后端 + Vue 3 / Vuetify 前端，构建时通过 `go:embed` 将前端产物与 i18n 资源嵌入单一二进制，支持安装为系统服务，并可通过 GitHub Releases 自更新。

## 功能模块

| 模块 | 说明 |
| --- | --- |
| 用户 | 登录 / 注册（RSA 加密传输密码）、JWT 鉴权、用户中心、API Key 管理 |
| 快速登录 | 自动登录链接生成（加密凭据下发），配合 `public/data-center-script.user.js` 浏览器用户脚本实现 1Panel / v2rayA / 青龙 / OpenList 等站点的自动登录；管理员维护站点配置 |
| Frp | Token 管理、端口规则管理、客户端 / 映射查询、frpc 配置生成；frps Webhook 回调（Login / NewProxy）校验 token 与端口规则；管理员版 Frp 管理（Token / 规则 / 客户端 / 映射） |
| 邮件 | 域名管理、邮箱列表、邮件管理（邮箱记录对接 Teable API，邮件正文通过 POP3 拉取），支持一键复制当前邮箱地址 |
| Outlook | 邮箱分组（域名）管理、邮箱列表、邮件管理（邮箱记录对接 Teable API，邮件通过 Microsoft Graph API 拉取），支持一键复制当前邮箱地址 |
| OpenVPN | 用户管理、IP 组管理、客户端管理（对接 iKuai API） |
| PVE | 节点管理、QEMU / LXC 管理（状态查看、启动 / 关机 / 重启等） |
| 管理员 | 用户 / 用户组 / 权限管理、系统设置（站点名、注册确认等）、版本检查与更新 |
| 开发者 | API Key / Token 查看与复制、PWA 缓存清理、本地数据清理 |
| 通用 | 配置读取（`site.name` 等）、功能开关（见下）、中英文 i18n、Swagger 接口文档（`/swagger`） |

菜单显示受 `settings` 表中的功能开关控制：`frp.enable`、`openvpn.enable`、`mail.enable`、`outlook.enable`、`proxmox.enable`、`autologin.enable`（非 0 开启）。

## 技术栈

- **后端**：Go 1.26+、Gin、Cobra、go-resty、golang-jwt、go-sql-driver（MySQL）、go-redis、kardianos/service、swaggo
- **前端**：Vue 3、Vite 8（Rolldown）、Vuetify 4（Material Design，MDI 图标）、Pinia 4（含持久化）、vue-router、axios、jsencrypt、vite-plugin-pwa
- **存储**：MySQL（业务数据）、Redis（缓存与登录/注册临时密钥）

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
src/            Vue 前端源码（api / components / stores / views / utils / styles）
public/         前端静态资源与浏览器用户脚本（data-center-script.user.js）
i18n/           中英文语言包（en.yaml / zh.yaml，嵌入二进制）
config/         配置文件目录
main.go         入口（嵌入 dist 前端产物与 i18n）
Makefile        多平台构建脚本
```

## 配置

运行时从工作目录读取 `config/config.yaml`（示例见 `config/example-config.yaml`，**示例中的口令与密钥仅供占位，部署前请务必修改**）：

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
jwt:
  key: <签名密钥>
  issuer: data-center
redis:
  host: 127.0.0.1
  port: 6379
  pass: redispass
  index: 0
frps-web:            # frps 的 Web API（用于查询客户端/映射、清理离线代理）
  host: 127.0.0.1
  port: 7500
  token: <frps-web token>
frps:                # frpc 配置生成使用的 frps 服务地址（serverAddr / serverPort）
  host: 127.0.0.1
  port: 7000
teable:              # Teable API（邮件 / Outlook 邮箱记录存储）
  address: https://<teable>
  key: <teable api key>
ikuai:               # OpenVPN 模块对接的 iKuai API
  address: https://<ikuai>
  key: <ikuai api key>
  verify-tls: false  # true 时校验 TLS 证书（默认 false，兼容自签证书）
pve:                 # PVE API
  address: https://<pve>
  id: <api id@pve!tokenname>
  token: <api token>
  verify-tls: false  # true 时校验 TLS 证书（默认 false，兼容自签证书）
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

前端单独开发：

```sh
yarn dev          # 启动 Vite 开发服务器（/api 代理到 127.0.0.1:49180）
yarn build        # 构建前端到 dist/（之后需重新编译 Go 二进制以嵌入新产物）
```

## 运行

```sh
make run                      # 开发模式：yarn dev + go run . run（前端代理 /api → 127.0.0.1:49180）
./data-center run             # 直接启动服务
./data-center init            # 初始化数据库并创建默认 admin 用户（密码随机生成并打印；写入 install.lock 防止重复初始化）
./data-center db create <表名|all>   # 建表（user/permission/group/frp-rule/frp-token/mail-domain/outlook-domain/settings/auto-login）
./data-center db drop <表名|all>     # 删表
./data-center service <install|uninstall|start|stop>   # 安装/管理系统服务
./data-center download        # 从 GitHub Releases 下载最新版本自更新
./data-center version         # 查看版本信息
```

接口文档：启动后访问 `http://<host>:<port>/swagger`。

## 鉴权说明

登录/注册接口先获取 RSA 公钥，前端使用 jsencrypt 加密密码后再提交。除登录/注册外，API 均需在请求头携带 `Authorization: Bearer <token>`；管理员功能额外校验管理员身份与权限。frps Webhook 回调（Login / NewProxy）通过 frpc 配置的 `metadatas.token` 校验 token 合法性。

## 仓库

<https://github.com/schlibra/data-center>
