# 贡献指南

感谢你愿意为 Data-Center 做出贡献！在提交 Issue 或 Pull Request 之前，请先阅读本指南。

## 开始之前

- 使用 GitHub Issues 反馈 Bug 或提出功能建议，尽量附上复现步骤、日志与运行环境（OS、Go/Node 版本、数据库版本）。
- 涉及安全漏洞的问题请不要公开提交 Issue，请通过仓库主页的联系方式私下告知维护者。
- 提交代码前请先搜索是否已有相关 Issue / PR，避免重复工作。

## 开发环境

| 依赖 | 版本 / 说明 |
| --- | --- |
| Go | 1.26+ |
| Node.js | ^22.18.0 或 >=24.12.0 |
| Yarn | 1.x |
| MySQL | 业务数据存储 |
| Redis | 缓存与登录/注册临时密钥 |
| swag | 生成 Swagger 文档（`make prepare` 会自动安装） |

### 本地启动

```sh
# 0. 生成 Swagger 包（docs/ 不入库，首次必须执行，否则 Go 编译会缺少 data-center/docs 包）
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g main.go -o docs

# 1. 安装前端依赖
yarn install

# 2. 准备配置：复制示例并按需修改（不要提交 config/config.yaml）
cp config/example-config.yaml config/config.yaml

# 3. 初始化数据库（生成默认 admin 用户并打印随机密码）
go run . init
# 如缺少 Outlook / 快速登录数据表，可单独建表：
go run . db create outlook-domain
go run . db create auto-login

# 4. 开发模式启动（前端 Vite dev server + 后端 go run）
make run
```

- 前端开发服务器启动后，`/api` 请求会代理到后端 `127.0.0.1:49180`。
- 后端直接运行：`go run . run`；前端单独构建：`yarn build`。
- `docs/`（Swagger 生成物）与 `dist/`（前端构建产物）不入库，需要时自行生成：`swag init -g main.go -o docs`、`yarn build`。

## 分支与提交流程

1. 从最新 `master` 创建分支，分支名使用以下前缀：
   - `feature/<简述>`：新功能，例如 `feature/mail-copy-address`
   - `fix/<简述>`：Bug 修复，例如 `fix/mail-message-preview`
   - `docs/<简述>`：文档更新，例如 `docs/update-readme`
2. 尽量保持每次 PR 只做一件事，避免混入无关格式化或重构。
3. 提交信息采用 Conventional Commits 风格，使用中文简述改动内容：
   - `feat: 邮件管理页面增加复制邮箱地址按钮`
   - `fix: 修复邮件预览丢失首字符的问题`
   - `docs: 更新 README 模块说明、技术栈与配置示例`
   - 可选 scope：`feat(mail): ...`、`fix(openvpn): ...`
4. 推送分支并在 GitHub 上创建 Pull Request，说明改动内容、关联 Issue（如有）及验证方式。

## 代码规范

### 通用

- 不要提交本地配置、密钥、证书、构建产物和大型二进制/设计源文件：`config/config.yaml`、`key/`、`build/`、`dist/`、`docs/`、`node_modules/`、`*.ai` 等。
- 修改接口或结构体时同步更新 Swagger 注释与相关 README 文档。

### 后端（Go）

- 提交前执行 `gofmt`、`go vet ./...`，确保 `go build ./...` 通过。
- 错误处理：所有返回 `error` 的调用必须显式处理；在鉴权、参数校验、数据绑定失败等分支中，写出错误响应后必须立即 `return`，不要继续执行后续业务逻辑。
- 新增接口需要补充 Swagger 注释（与现有 `handler` 保持一致），并运行 `swag init -g main.go -o docs` 验证可生成文档。
- 新增数据表或修改表结构时，同步更新 `cmd/db.go` 中的 `tableList` 以及 `cmd/init.go` 的初始化逻辑。
- 新增用户可见文案时，同时更新 `i18n/zh.yaml` 和 `i18n/en.yaml`。

### 前端（Vue）

- 技术栈：Vue 3 `<script setup>` + Vite + Vuetify 4 + Pinia + vue-router；格式化配置见 `.prettierrc.json`（无分号、单引号、行宽 100）。
- 提交前执行 `yarn build`；建议对改动文件运行 Prettier（`yarn format` 会格式化整个 `src/`，注意不要提交无关格式化）。
- 接口请求统一放在 `src/api/`，状态放在 `src/stores/`，消息/弹窗/加载条统一使用 `src/utils/feedback.js` 的 `useMessage` / `useDialog` / `useLoadingBar`。
- 图标优先使用 `mdi-*`（如 `prepend-icon="mdi-content-copy"`）或 `@vicons/ionicons5`，保持与现有页面风格一致。
- 页面功能受权限或功能开关控制时，沿用现有 `settings` 开关（`frp.enable` 等）与 `hasPermission` / `isAdmin` 判断。

## 自测与验证清单

提交 PR 前请至少确认：

- [ ] 后端：`go build ./...`、`go vet ./...` 通过
- [ ] 前端：`yarn build` 通过
- [ ] 涉及接口变更：Swagger 文档生成正常
- [ ] 涉及前端交互：已在浏览器中实际操作验证（建议在 PR 中附截图或录屏）
- [ ] 涉及数据库：已在全新数据库或本地库验证建表/初始化流程
- [ ] 没有提交敏感信息、生成产物或无关文件

## 行为准则

- 保持友善、尊重与建设性的沟通，就事论事。
- 欢迎在 Issue / PR 中提出不同意见，请尽量给出具体场景或依据。
