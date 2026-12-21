# Newport（新港）

Newport（新港） 基于 [Sub2API v0.2.30](https://github.com/Wei-Shaw/sub2api/tree/v0.2.30) 做二次开发，保留上游 [LGPL-3.0 许可证](sub2api/LICENSE) 和[合规文件](sub2api/docs/legal/admin-compliance.zh.md)。基线提交为 `bbdd6de93857a7c3c1a678488f9a963ba4406896`。这是独立维护的版本。

## 启动和更新本地代码

准备 Docker、Compose v2 或更高版本、OpenSSL。在仓库根目录运行以下命令。

```sh
sh scripts/init-env.sh
docker compose up -d --build --wait
docker compose ps
```

打开 [Newport（新港）](http://127.0.0.1:8080/) 或 [登录页](http://127.0.0.1:8080/login)。初始管理员凭据保存在本地 `.env` 中。首次登录后在站内改密，重复执行初始化脚本会保留已有凭据。端口冲突时可在 `.env` 中设置 `NEWPORT_PORT=18080`。

- [Dockerfile](Dockerfile) 先用 pnpm 构建 Vue 前端，再把网页嵌入 Go 服务，生成本地镜像 `newport-local:dev`。前端和后端都有源码，可以分别修改、一起发布。
- [compose.yaml](compose.yaml) 管理应用、PostgreSQL 和 Redis 三个服务。只有应用监听宿主机的回环地址。全新部署的 Compose 项目名为 `newport`。上游 `sub2api/deploy/` 的其他模板可能引用官方镜像，运行 Newport（新港） 时用根目录配置。
- 修改源码后执行 `docker compose up -d --build --no-deps --wait sub2api`。仅重启容器不会编译代码。暂停服务用 `docker compose stop`，再次启动用 `docker compose start`。
- 请备份 `.env`、数据库、应用数据和 Redis 数据。不要对实际实例运行 `docker compose down -v`，该命令会删除卷。

## 旧站升级

原有部署如果使用 `orbital` 作为 Compose 项目名，首次更新前在已有的 `.env` 保留或添加 `COMPOSE_PROJECT_NAME=orbital`，让 Compose 复用原有卷和网络。使用过 `-p` 或自定义项目名的部署请保持原值。端口优先读取 `NEWPORT_PORT`，也兼容 `ORBITAL_PORT`。已有管理员邮箱和登录凭据保持原样。

商城历史迁移、数据库表名以及库存密钥派生时使用的标识保持不变，避免旧订单和加密库存失效。后台配置的自定义站名和标志优先于默认品牌。

## 首次打开

管理员可以先预览[仪表盘](http://127.0.0.1:8080/admin/dashboard)和[分组](http://127.0.0.1:8080/admin/groups)。如果需要确认，页面会显示提示条，点击「查看并确认」打开原文。关闭弹窗不代表接受。保存配置、管理账号及其他受保护接口仍需本人完成确认，否则返回 HTTP 423。确认记录按管理员和声明版本保存。新手引导可在用户菜单中手动启动。

[注册页](http://127.0.0.1:8080/register) 遵循后台的「系统设置 → 安全与认证 → 注册设置 → 开放注册」。管理员登录中访问注册页会回到管理后台，可用无痕窗口查看访客页面。自定义站名和图标优先于 Newport（新港） 默认值。部署脚本不会自动开放注册、接入上游或启用支付。

## 二次开发入口

[用户首页](http://127.0.0.1:8080/home)、[登录页](http://127.0.0.1:8080/login)、[用量查询](http://127.0.0.1:8080/key-usage)和[个人控制台](http://127.0.0.1:8080/dashboard)沿用上游布局。[首页母版](newport/overrides/frontend/src/views/HomeView.vue)保留终端动画，增加商城入口、[快速接入](newport/frontend/QuickSetup.vue)和用量查询。设置了自定义首页内容或开启极简首页时，继续使用上游的首页逻辑。接入地址优先读取站点的 `api_base_url`，留空时使用浏览器当前站点地址。

### 自有代码和上游源码

| 目录 | 修改范围 |
| --- | --- |
| [sub2api/](sub2api/) | 原始上游代码，升级时整体同步 |
| [newport/frontend/](newport/frontend/) | 快速接入、[账号商城](newport/frontend/shop/)，构建时放在前端 `src/newport/` |
| [newport/backend/](newport/backend/) | [商品与交付](newport/backend/internal/shop/shop.go)、接口、支付适配、数据库迁移和测试 |
| [newport/overrides/](newport/overrides/) | 与上游同路径的完整源码文件，含路由、菜单、收银页、订单履约等接入点 |

从根目录运行 Compose。Docker 先复制上游，核对 [上游文件摘要](newport/upstream.sha256)，再复制覆盖文件和自有模块。整个过程不回写 `sub2api/`。直接在 `sub2api/` 内构建只会得到原版。对已有覆盖文件做二次开发时只编辑覆盖目录，添加或删除覆盖文件后需核对并更新摘要。

### 商城开通和交付

1. 在[商城管理](http://127.0.0.1:8080/admin/shop)新增商品，设置售价和币种，先保持下架。仅导入有权销售的账号或激活码，每行是一个订单的完整发货内容，每批最多 200 行。仅对完全相同的内容去重，不识别同一账号的不同写法。
2. 库存使用由 `TOTP_ENCRYPTION_KEY` 派生的密钥加密。务必安全备份原密钥和数据库，直接更换密钥会导致历史库存无法解密。管理端不展示明文，导入请求体不记录到操作审计。
3. 在原有支付设置中启用支付，配置与商品币种匹配的支付渠道、金额限制、费率和回调地址，再上架商品。未配置支付时买家仍然可以查看已购订单。当前支持 CNY 和 USD 定价，不做换汇。
4. 登录后进入[账号商城](http://127.0.0.1:8080/shop)。每笔购买一份，下单锁定库存，服务端校验价格和渠道币种。复用上游支付订单、收银页和验签回调。成功后到[我的购买](http://127.0.0.1:8080/shop?tab=orders)领取。内容展示 60 秒，原买家可再次查看。商城不使用 API 账号池，不发送邮件，也不会向买家充值余额。
5. 取消、过期或支付创建失败的未付款订单可释放库存。迟到付款如果已无库存，管理端会显示已付款待发货，补货后在发货记录中重试。退款沿用支付后台，商城订单不会扣除 API 余额，已交付的内容不会重新上架。退款无法收回已复制的内容，需另行处理账号权限。

### 原有模块入口

| 模块 | 前端 | 后端 |
| --- | --- | --- |
| 注册与登录 | [注册页](newport/overrides/frontend/src/views/auth/RegisterView.vue) · [登录页](sub2api/frontend/src/views/auth/LoginView.vue) | [认证接口](sub2api/backend/internal/handler/auth_handler.go) · [注册逻辑](sub2api/backend/internal/service/auth_service.go) |
| 管理员首次访问 | [页面布局](newport/overrides/frontend/src/components/layout/AppLayout.vue) · [状态管理](newport/overrides/frontend/src/stores/adminCompliance.ts) | [预览范围](newport/overrides/backend/internal/server/middleware/admin_compliance.go) · [确认记录](sub2api/backend/internal/service/admin_compliance.go) |
| 账号池和分组 | [管理界面](sub2api/frontend/src/views/admin) | [路由](sub2api/backend/internal/server/routes/admin.go) · [业务逻辑](sub2api/backend/internal/service) |
| 站点与计费 | [系统设置](newport/overrides/frontend/src/views/admin/SettingsView.vue) | [公开设置](newport/overrides/backend/internal/service/setting_public.go) · [支付接口](newport/overrides/backend/internal/server/routes/payment.go) |

## 维护子目录

本仓库用 Git 的 subtree 合并策略管理 [sub2api/](sub2api/)，保留上游历史。克隆 Newport（新港） 后源码直接可用，无需初始化子模块。上游文件（含工作流）留在子目录，根目录维护部署、脚本与本说明。

精简页面时优先使用「系统设置 → 功能开关」。前端的 [featureFlags.ts](sub2api/frontend/src/utils/featureFlags.ts) 已处理模型广场、可用渠道、订阅、插件管理等开关。菜单隐藏只影响界面，停用功能还需确认服务端设置和权限。独立业务模块和删除操作宜分别提交，方便单独回退。不要删除已经执行过的迁移。

在 [IP 管理](http://127.0.0.1:8080/admin/proxies) 添加、检测代理，然后在账号编辑页选择代理。多个账号可以共用代理，绑定代理不会强制独享公网 IP。插件管理菜单可以在功能开关里显示，安装包和能力范围见[插件开发文档](sub2api/docs/PLUGIN_DEVELOPMENT.md)。

## 跟进上游

`origin` 保留给 Newport（新港）。其他机器首次克隆后如缺少 upstream，可运行 `git remote add upstream https://github.com/Wei-Shaw/sub2api.git`。

1. 保存并提交改动，确保工作区干净。执行 `git fetch upstream --tags`，再运行 `sh scripts/check-upstream.sh upstream/main` 预览开发分支。脚本需要支持 `git merge-tree -X` 的 Git 版本，只对已提交的代码检查冲突，不切换分支、不部署。
2. 发布时从 `git tag --list 'v*' --sort=-version:refname` 中选定稳定标签，先运行 `sh scripts/check-upstream.sh <新标签>`。确认迁移影响后创建独立分支 `git switch -c codex/upgrade-sub2api-<新版本>`，执行 `git merge --no-ff --no-commit -Xsubtree=sub2api <新标签>`。普通根目录合并会把上游文件放错位置。
3. 检查 `git status`，确保上游修改仅位于 `sub2api/` 下。处理冲突，复核注册、管理员确认、数据库迁移和许可。执行下面的回归测试，并用数据库副本验证迁移。若有覆盖冲突，逐一比较新上游文件与 `newport/overrides/` 的同名文件，把上游修复合入覆盖版。检查 `python3 scripts/check-overrides.py` 报告，在复核后执行 `python3 scripts/check-overrides.py --record` 更新基线，再构建测试。更新本文基线后提交合并结果。
4. 发布前保存当前应用镜像和数据库备份。源码版关闭后台直接替换二进制的更新和回滚，以免覆盖本地修改。回退时使用对应源码和匹配的数据库备份。

## 回归测试

```sh
docker compose build sub2api
docker build --target newport-tests --build-arg COMMIT=newport .
docker build --target shop-tests -t newport-shop-check:dev .
python3 scripts/check-fresh.py --shop
```

构建会运行前端相关测试、语言包检查、类型检查和打包。第二条命令运行 Go 相关测试。后两条命令构建商城测试并使用随机项目名、独立凭据、回环地址随机端口和临时卷，验证首次访问、受限写入、注册、角色权限、并发抢购和模拟支付通知。不会连接真实支付渠道。结束时只清理该测试项目。其他上游开发说明见 [DEV_GUIDE.md](sub2api/DEV_GUIDE.md) 与 [README_CN.md](sub2api/README_CN.md)。
