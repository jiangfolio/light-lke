<div align="center">

# light-gozero

**基于 go-zero 的国密友好全栈脚手架**

组织与权限 · 登录与审计 · 国密传输 · 可扩展业务服务 · 门户端公开站点

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![go-zero](https://img.shields.io/badge/go--zero-1.9.2-blue)](https://go-zero.dev/)
[![GORM](https://img.shields.io/badge/GORM-MySQL-red)](https://gorm.io/)
[![Redis](https://img.shields.io/badge/Redis-Session-DC382D?logo=redis&logoColor=white)](https://redis.io/)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](./LICENSE)

</div>

---

## 界面预览

<div align="center">

**登录页**

![登录页](docs/screenshots/login.png)

</div>

| 首页 | 用户管理 |
|:---:|:---:|
| ![首页](docs/screenshots/home.png) | ![用户管理](docs/screenshots/user.png) |

| 角色管理 | 操作日志 |
|:---:|:---:|
| ![角色管理](docs/screenshots/role.png) | ![操作日志](docs/screenshots/oper-log.png) |

**门户端**

| 门户首页 | 个人中心 |
|:---:|:---:|
| ![门户首页](docs/screenshots/portal-home.png) | ![个人中心](docs/screenshots/portal-profile.png) |

## 开箱能力

- 账号与登录：账密/邮箱验证码、忘记密码、验证码、失败锁定、密码策略、空闲超时、并发会话上限、会话踢出；传输国密密文，存储 bcrypt；Redis 不透明 Token
- 组织与权限：资源树（目录 / 菜单 / 按钮）、RBAC、数据范围
- 系统管理：组织、用户、角色、资源、字典、动态配置、通知公告
- 门户端：公开站点 + 自助注册 + 个人中心；独立 `biz_user` 体系
- 通知公告：管理端 CRUD；登录用户可读已发布列表与详情
- 审计：登录日志、操作日志、中文摘要、敏感字段脱敏、CSV 导出
- 运行时防护：公开接口限流（含门户注册）；请求体积 / 超时 / 熔断 / 卸载；批量上限
- 管理端：登录、工作台、个人中心；侧边 / 顶部布局；菜单与按钮权限跟资源树走
- 扩展：`system` 底座 + `portal` 门户 + `demoservice` 示例；公共能力在 `common/`；前端工具在各 app 的 `src/lib`

## 安全与等保（应用侧 · 三级基线）

**测评边界**：`system`（管理端）+ `portal`（门户）。`demoservice` 仅为扩服务样例，**不纳入**等保测评边界；生产勿对其公网裸暴露。

- 身份鉴别：账密或邮箱验证码一步登录；图形验证码；密码策略/历史/过期/弱口令拒绝；失败锁定（锁定即吊销会话）；忘记密码邮箱找回；个人中心绑定邮箱
- 会话控制：绝对有效期 + 空闲超时 + 并发上限；可配 IP/UA 绑定；敏感操作需密码二次确认（`X-Reauth-Ticket`）
- 访问控制：RBAC、数据范围；三员角色种子（`sys_admin` / `sec_admin` / `audit_admin`）；用户解锁
- 安全审计：登录/操作日志、敏感字段脱敏、CSV 导出、SM3 哈希链与完整性巡检；应用**不提供**审计删改接口
- 通信保密：敏感字段国密（SM2）密文传输；TLS 由前置网关终止（`TrustProxy` 按部署开启）
- 入侵防范：公开鉴权/发码/找回限流、请求体积/超时/熔断/卸载、批量上限

部署侧：`deploy/sql/patch_mlps_l3_*.sql`、`scripts/backup_mysql.sh`、`scripts/archive_audit.sh`（默认留存 ≥180 天）、`scripts/e2e_mlps_l3.sh`。商用密码产品证书、国密 TLS、主机加固、集中告警等由环境另行满足。

应用侧基线，不构成测评结论。

## 技术选型

- 后端：Go 1.27 · [go-zero](https://github.com/zeromicro/go-zero) · GORM / MySQL · Redis · BIGINT 自增主键
- 前端：Vue 3 · TypeScript · Vite · Pinia · [antdv-next](https://antdv-next.com/)（管理端 + 门户端，pnpm workspace）
- 约定：[zeromicro/ai-context](https://github.com/zeromicro/ai-context)（`.api` → goctl → logic）

```text
.
├── common/              跨服务公共能力
├── deploy/sql/          初始化库表（含种子账号）
├── web/
│   ├── admin/           管理端
│   ├── portal/          门户端（公开站点 + 个人中心）
│   └── shared/          前端共享工具（http、auth-token、sm2 等）
└── service/
    ├── system/          账号、权限、字典、配置、审计
    ├── portal/          门户后端（注册、登录、资料、改密）
    └── demoservice/     扩服务时的最小样例
```

## 本地体验

本机需要 Go、MySQL、Redis，以及 Node（pnpm）。演示库名 `light_gozero`。

```bash
git clone git@github.com:jiangfolio/light-gozero.git
cd light-gozero
git submodule update --init --recursive

# 管理端
make init-sql          # 导入库表与种子数据（默认 docker 容器名 mysql）
make run-system        # 后端  :8888
make web-dev           # 管理端 :8081

# 门户端（另开终端）
make run-portal        # 门户后端 :8890
make portal-web-dev    # 门户前端 :8082
```

- 管理端 http://127.0.0.1:8081 ，演示账号 `superadmin` / `Admin@123456`
- 门户端 http://127.0.0.1:8082 ，游客可访问公开页，注册后进入个人中心

仓库内密钥仅供本地演示。更多命令见 `make help`。

CI：推送 / PR 自动扫描与测试，见 [`.github/workflows/ci.yml`](.github/workflows/ci.yml)。

新增接口：改 `.api` → goctl 生成 → 在 logic 写业务。约定见 [`.cursorrules`](.cursorrules/)。主配置：[`service/system/api/etc/system.yaml`](service/system/api/etc/system.yaml)。

## License

[Apache License 2.0](LICENSE) · 版权声明见 [NOTICE](NOTICE)

基于 [go-zero](https://github.com/zeromicro/go-zero) · 工程约定参考 [ai-context](https://github.com/zeromicro/ai-context)
