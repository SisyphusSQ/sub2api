# 版本记录

## 2026-12-18 v0.2.30 同步候选（未合入 stable，未部署）

- 从最新 `origin/suqing/stable` 的 `421756125bbf972e84bf3e9107fca241a05cf814` 合入正式标签 `v0.2.30`（`bbdd6de93857a7c3c1a678488f9a963ba4406896`），代码合并提交为 `8f91074e8f324102e54217c1f03c53c25f0c1e21`。使用独立控制克隆、共享锁和 `/Users/suqing/Coding/golang/00_self/sub2api-sync-worktrees/v0.2.30`；无合并冲突，未更改开发克隆或推送 stable。
- 上游新增默认关闭的 OpenAI OAuth 内存 MP4 `/v1/files` 与非流式 `video_read` 桥接，按账号、渠道、全局顺序选择开关；启用多副本部署时需按 Authorization 保持会话亲和。每轮视频使用量与档位独立计费，生产规模内存和实际供应商计量未验收。
- Anthropic 非流式客户端断开后默认继续等待上游并计费，最多 1800 秒，期间占用并发槽位；`gateway.non_stream_client_disconnect_timeout=0` 恢复断开即取消。另包含 Codex 提示词缓存和模型目录、WebSocket ID/压缩/失败事件、推理强度记账、Vertex count_tokens 回退、Gemini/智谱/Kimi 限流及余额阈值修复；用量清理界面改为明确预览实际范围。
- 保留 Decisions、生图计费、百炼 TTS、用量记账和审计补丁，无重复实现移除或无关重构。依赖锁与上游正式标签一致，Go 版本仍为 1.27.5；迁移文件相对上游前版和 stable 均无变化，本轮未连接 PostgreSQL/Redis 或执行迁移。
- 使用已有 Go 1.27.5、上一版私有模块缓存及私有 GOCACHE，保持 GOTOOLCHAIN=local、GOPROXY=off、GOSUMDB=off、GOWORK=off、-mod=readonly、最多两个编译并发；未安装工具或下载 Go 依赖。全量单测入口通过 63 个包，14416 项顶层用例、19019 项子用例通过，41 项显式跳过（数据库、真实服务及专用运行条件），跳过项不计为通过。完整列表见私有 go-unit-summary.json。
- 前端冻结锁、私有 store、禁用安装脚本安装；构建、lint、399 个文件的 3393 项测试通过。发布矩阵 13 项通过。静态检查 0 issues；定向 race 共 544 项顶层用例与 585 项子用例通过，覆盖断连计费、视频内存配额/租约/取消、路由、协议及本地补丁；无匹配用例而仅编译的包不计入 race 用例通过。
- 前端构建后，通过项目 Makefile 和 embed 标签显式传入 VERSION=0.2.30。产物回读版本 0.2.30、提交 `8f91074e8f324102e54217c1f03c53c25f0c1e21` 一致，SHA-256 `4930cb6ef2607c3d5a6195fe104d9547fe1c08391dbf8d398e4279729fdfc987`。后续维护记录提交不改变业务代码；提交和推送收尾不重复测试。
- 阻塞：现有隔离 Docker runtime 未运行，完整 Docker/testcontainers 集成 NOT RUN；数据库作用域、Prompt Audit 等被跳过用例仍未补验。未启动虚拟机、未安装 Docker；Actions 保持关闭，不报告 CI 通过。候选保持 Draft，需准备或授权启用隔离环境并补齐集成，审查断连计费和视频功能风险后再决定合入。真实付费上游、供应商账单和生产验收未运行；未发 GitHub Release、镜像或部署。
- 私有证据：`/Users/suqing/.local/share/sub2api/sync/environment/v0.2.30-20261218/`。本任务已核对 ACTIVE 与每日 09:00 规则，按 Asia/Shanghai 执行；历史验收不替代本版验收。

## 2026-12-13 v0.2.29 后续验收、合并及 GitHub Release 结案

- 用户另行授权补齐 Go 1.27.5 与隔离 Colima 验收后，候选 `177913d358297b6f8ded38aa87813705c61bd2b5` 通过 62 包单测、56 包 Docker 集成及补充数据库/race 验收；临时容器清理、Colima 停机。原工具链与集成缺口已由后续验收结案，不改写早间记录，也不降低后续版本门槛。
- [PR #17](https://github.com/SisyphusSQ/sub2api/pull/17) 合入 stable，提交 `421756125bbf972e84bf3e9107fca241a05cf814`；附注标签 `sq/v0.2.29` 解引用一致，GitHub Release 已发布，五个平台压缩包和 checksums.txt 共六件于 12 月 13 日下载核对 SHA-256。未发布 GHCR 镜像，未部署。
- 验收证据：`/Users/suqing/.local/share/sub2api/sync/environment/v0.2.29-20261213/acceptance/`；发布回执：`/Users/suqing/.local/share/sub2api/checks/sq-v0.2.29-github-20261213/publication-receipt.json`。后续日检仅回读元数据，未重复附件下载校验或生产验收。以下保留候选准备阶段记录。

## 2026-12-13 v0.2.29 同步候选（未合入 stable，未部署）

- 从 `origin/suqing/stable` 的 `8f6e670eb7dd942b6def0530613a6121c8e10079` 合入上游正式标签 `v0.2.29`（`b0d97176144fddc6e860a011bb43e10397650165`）。继续使用独立控制克隆、共享锁和 `/Users/suqing/Coding/golang/00_self/sub2api-sync-worktrees/v0.2.29` 工作树，分支为 `suqing/sync/v0.2.29`。
- 上游新增 GPT-6.3 Astra 模型、官方元数据与定价、自定义 OpenAI 中转的 default 档位降级忽略开关，以及 OAuth 重置卡 5h/7d 独立触发窗口；完善推理上限在 HTTP、WebSocket 和组合分组中的应用，并修复模型映射后的冷却。需审查 Fast/Ultrafast、长上下文附加费和订阅豁免；中转计费开关默认关闭，开启后可能按出站高档位计费；`max` 对新模型默认保留，旧模型继续按上游规则归一化。
- 保留 Decisions、生图计费、百炼 TTS、用量记账和审计补丁，未移除实现。唯一冲突在创建账号表单的平台切换重置：同时保留上游新计费开关清理及本地 Decisions 能力。未夹带重构，依赖与前端锁文件按上游标签保留。
- 前端使用冻结锁、私有 store、禁用安装脚本安装；构建、lint、396 个文件的 3359 项测试通过。发布矩阵 13 项通过。
- 后端阻塞：正式版要求 Go 1.27.5，本机已检查的工具链最高为私有 Go 1.27.4，未找到 1.27.5 安装或缓存。`GOTOOLCHAIN=local`、离线及只读依赖下执行 `make test-unit`，入口因版本要求失败，未执行任何后端测试包；不计为测试通过。已检查的模块缓存还缺少 `golang.org/x/net@v0.64.0` 和 `golang.org/x/term@v0.48.0`，未下载依赖或安装工具链。补齐后仍需核对完整依赖可用性。
- 后端构建、内嵌产物版本核对、lint、race 和完整 Docker/testcontainers 集成均 NOT RUN；现有隔离 Docker runtime 未运行，未启动虚拟机或安装软件。未来须先复用同工作树前端资源，在项目入口显式传入 `VERSION=0.2.29`、`-tags=embed`，并回读真实产物版本；当前没有 0.2.29 后端产物通过结论。
- 相对 stable 及上游 v0.2.28 均无迁移文件变化；本轮未连接 PostgreSQL/Redis 或执行迁移，专用库 307 条记录仅沿用此前清单，不描述为本轮验证。真实付费上游、供应商账单及生产验收未运行；未发 GitHub Release、镜像或部署，不把缺失 CI checks 视为通过。
- 候选保持 Draft，待准备或授权补齐 Go 1.27.5、锁定依赖和隔离 Docker 环境后，完成后端及本地补丁回归，再审查兼容性和计费变化决定是否合入。私有证据：`/Users/suqing/.local/share/sub2api/sync/environment/v0.2.29-20261213/`。提交与推送收尾复用本轮证据，不重复测试。

## 2026-12-08 v0.2.28 后续验收与源码标签结案

- 用户另行授权后，对候选 `2c7d633f15a936819755065d6565f4dde91abae6` 完成 Go 1.27.4 全量单测 62 包、隔离 Colima Docker 集成 56 包、额外 9 项 Prompt Audit PostgreSQL/Redis 和协议/缓存计费定向 64 项；临时容器清理完成，Colima 已停机。此前固定桶数断言失败及 Docker 缺口已由后续验收解除，不改写早间记录。
- [PR #16](https://github.com/SisyphusSQ/sub2api/pull/16) 于上海时间 2026-12-08 10:40 合入 stable，提交 `8f6e670eb7dd942b6def0530613a6121c8e10079`；附注源码标签 `sq/v0.2.28` 解引用一致。原同步任务已于当日手动对账结案并保留日报和通知回执。
- 验收及合并回读证据：`/Users/suqing/.local/share/sub2api/sync/environment/v0.2.28-20261208/acceptance/`。截至本轮复查，该标签没有 GitHub Release；真实付费上游、供应商账单与生产验收未运行，未部署。以下保留候选准备阶段记录。

## 2026-12-08 v0.2.28 同步候选（未合入 stable，未部署）

- 从 `origin/suqing/stable` 的 `27df3b4577607c51fc337d3cf6ec999a1fbd8bfd` 合入上游正式标签 `v0.2.28`（`aa5d53fe81509314f371d53e3b3aa6495ac88b00`），候选分支为 `suqing/sync/v0.2.28`。合并及构建源码为 `fc09cc0f81e3e7129853af616b95e632b30c9bfd`，继续使用独立控制克隆、共享锁和版本工作树。
- 上游新增跨平台账号池、Ollama Cloud 独立平台、Codex zstd 与白名单上游 gzip 压缩、Gemini Responses 会话及搜索兼容，并升级前端安全依赖。需要审查：自定义 API Key 不可用统一为 `400 API_KEY_UNAVAILABLE`；失效的 WebSocket `previous_response_id` 显式报错或以 1008 关闭；Chat 转 Claude API Key 默认开启自动提示词缓存，会改变缓存用量与计费构成；跨协议账号池需核对现有分组配置。
- 保留 Decisions、生图计费、百炼 TTS 和用量记账补丁。12 个冲突文件仅涉及新增平台登记、账号探测分流及测试夹具，合并后前后端均登记 15 个平台，同时保留 Ollama Cloud 和百炼。上游新增调度测试中固定 30 桶的断言不适用于自有平台清单，改为保留总数关系、唯一性检查，并明确检查百炼的 single/forced 桶；未改生产调度逻辑。
- 前端依赖按冻结锁、私有 store、禁用安装脚本安装；构建、lint、395 个文件的 3326 项测试通过，锁文件与上游正式标签一致。
- Go 1.27.4 初轮默认缓存缺少 `x/image v0.45.0`，随后复用 12 月 4 日已有私有模块缓存，保持 `GOPROXY=off`、`GOSUMDB=off`、`GOWORK=off`、`GOTOOLCHAIN=local`、只读依赖及最多两个编译并发，未下载 Go 依赖。完整单测 61 包通过，service 仅上述固定桶数断言失败；修正后 4 项 Ollama Cloud 定向测试通过，未重跑全量，不描述为完整套件通过。handler/service/repository 的本地补丁及组合池定向 race 三包通过；静态检查 0 issues（后续仅改测试断言及本文档）；发布矩阵 13 项通过。
- 前端构建后，通过项目构建入口显式传入 `VERSION=0.2.28`、`-tags=embed` 与源码提交。产物回读版本 `0.2.28`、提交 `fc09cc0f81e3e7129853af616b95e632b30c9bfd`，SHA-256 为 `46e0960e8ea59a693087e582fb1785879876ee913e8c232078ef5d1a5e2c893c`。
- 专用 PostgreSQL 实际数据库名及 306 条迁移历史摘要与私有清单一致，项目迁移器完成 306 → 307，仅新增 `243_ollama_cloud_channel_monitor_provider.sql`。两个监控 provider CHECK 扩为包含 Ollama Cloud 的超集，均 validated；重复执行无新增。迁移后摘要 `ffa404d5334ad9d402b30ff01fc9a903`、候选源码及迁移树已原子记入私有清单。此为候选测试库状态，未修改生产库；生产规模的锁等待与旧版本回退未验收。
- 阻塞：现有隔离 Docker runtime 未运行，完整上游 Docker/testcontainers 集成 NOT RUN；未启动虚拟机或安装软件。候选保持 Draft，需准备可用隔离环境并补齐完整集成，审查兼容性与计费变化后再决定合入。v0.2.26 单版豁免不用于本版。未发起真实付费调用；Actions 未作为通过证据，未发 GitHub Release、镜像或部署。
- 私有证据：`/Users/suqing/.local/share/sub2api/sync/environment/v0.2.28-20261208/`。提交、推送及 PR 收尾复用上述证据，不重复测试。

## 2026-12-04 v0.2.27 合并前验收

- [PR #15](https://github.com/SisyphusSQ/sub2api/pull/15) 同步上游正式版，修复源码为 `d1b402508fe2327f4a4c44e22b6f6d9c8d26940d`。Decisions 的关键词检查和语义审核共用协议证据。百炼实时语音按已选账号逐段审核，长文本分窗，保留跨段关键词后再按原段预占和转发。
- Go 1.27.4 在私有模块缓存中加载锁定的 `golang.org/x/image v0.45.0`，校验与 `go.sum` 一致。后端 `make test-unit` 通过 62 个包，handler、service、repository 定向 race 通过，golangci-lint 报告 0 项问题。Decisions 和百炼 HTTP 的回归均验证被拒绝时返回 403 且业务上游调用为零。
- sqmc05 的隔离 Docker 虚拟机中，PostgreSQL 18.1 和 Redis 8.4 实际运行，`make test-integration` 通过 56 个包。冻结代码后又核对了受影响的 handler 和 service，service 复用有效 Go 测试缓存。清理完成后虚拟机已停止。
- 修正自有标签测试夹具，锁定的 PyYAML 6.0.3 环境中发布矩阵 13 项通过。前端沿用 12 月 3 日同一工作树的构建、lint 和 3270 项测试结果。
- 使用项目构建入口、`VERSION=0.2.27` 与 `-tags=embed` 生成内嵌前端的后端。产物回读版本 `0.2.27` 和上述完整源码 SHA，SHA-256 为 `5b984191d8b5fce3760a443d78039cccc6d18f715cf7973998729ec1bf4952f2`。
- 沿用上游 Gemini 4 Argon/Carbon 调价、账户排除后的审计时序和同账号连接重置重试。供应商真实账单未核验。本轮交付到自有源码标签 `sq/v0.2.27`，实际合并提交和标签指向以远端记录为准。GitHub Release 附件、镜像和部署单独处理。
- 私有证据目录为 sqmc05 的 `/Users/suqing/.local/share/sub2api/checks/sq-v0.2.27-20261204/`。以下保留 12 月 3 日候选准备时的历史记录。

## 2026-12-03 v0.2.27 同步候选（未合入 stable，未部署）

- 从 `origin/suqing/stable` 的 `2c54a5cc131a4b59ebb86d2b79ee0cd1a87d3f91` 合入上游正式标签 `v0.2.27`（`4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5`）；继续使用独立控制克隆、版本工作树及持续持有的共享锁，不修改开发克隆。
- 上游新增内容审计排除账户、Codex 隐藏自动模式开关与 Chat 会话身份头，改善 Retry-After、连接重置重试、调度缓存及流式审查脱敏。破坏性变化包括 Gemini 4 Argon/Carbon 输入、输出和缓存读取正式价翻倍；配置排除账户后改为选号后审计且被拦截的 RPM、预占额度与并发占用按上游契约不回滚；出字前连接重置同账号重试可能产生供应商重复计费。另有 thinking 默认最大输出预算、Codex 配置模板和 Antigravity system 消息位置变化，须人工审查。
- 保留 Decisions、生图计费、百炼 TTS 和用量记账实现。仅版本文件出现合并冲突，按正式标签解决为 `0.2.27`；本地两个入口补接上游既有选号后审计门，避免账户排除功能导致漏审，复用现有错误格式和资源释放流程，并新增入口回归。
- Go 工具链仍为已安装的 1.27.4；上游将 `golang.org/x/image` 从 0.41.0 升至 0.45.0。前端锁文件及迁移文件相对 stable 均无变化，本轮未连接数据库或执行迁移。
- 前端按冻结锁文件、私有 store 和禁用安装脚本安装，构建、lint 及 394 个文件的 3270 项测试通过。
- 离线 `make test-unit` 中 47 个包通过、17 个包因缺少 `golang.org/x/image v0.45.0` 无法初始化，整体失败。补丁定向回归同样在初始化阶段受阻，新增审计修复尚未编译或执行；不得将它写成已验证。未下载依赖、未修改依赖锁定。
- 后端内嵌构建、产物版本核对、服务/仓储定向 race 和 lint 未运行：缺少上述模块。未来构建须先复用本工作树前端资源，再在项目入口显式传入 `VERSION=0.2.27`、`-tags=embed` 并核对实际产物；当前没有候选后端产物通过结论。
- 发布矩阵测试入口因 Python 环境缺少 PyYAML 无法导入，未安装依赖。Docker/testcontainers 完整集成因本机没有 Docker 未运行；v0.2.26 的单版跳过授权不适用于本版。真实付费上游、运行环境和部署未验证，Actions 保持关闭，不报告 CI 通过。
- 候选保持 Draft，待用户准备或授权补齐锁定依赖、验证工具和隔离 Docker 环境后，再完成后端及补丁回归；另须审查价格、风控与重试语义。未合并、未部署。
- 私有日志：`/Users/suqing/.local/share/sub2api/sync/environment/v0.2.27-20261203/`。提交和推送收尾复用本轮证据，不重复测试。

## 2026-11-29 v0.2.26 后续接受与 GitHub Release

- 用户另行授权后，[PR #14](https://github.com/SisyphusSQ/sub2api/pull/14) 合入 `suqing/stable`，提交 `2c54a5cc131a4b59ebb86d2b79ee0cd1a87d3f91`；附注标签 `sq/v0.2.26` 指向该提交，正式 GitHub Release 已发布，五个平台压缩包和校验文件共六件附件下载核对 SHA-256。
- 发布回执：`/Users/suqing/.local/share/sub2api/checks/sq-v0.2.26-github-20261129/publication-receipt.json`。Docker/testcontainers 为用户仅对该版同意跳过的 NOT_RUN / USER_EXCLUDED，不记为 PASS；无后续版本豁免。该次未部署，历史回执不代表当前运行状态。

## 2026-11-29 v0.2.26 同步候选（未合入 stable，未部署）

- 基线为 `origin/suqing/stable` 的 `745b58d6750e912fd5696c46c395c9302759282a`；合入上游正式标签 `v0.2.26`（`9494105c7e350937a61bd78b3f913a5a10867f58`）。源码合并提交 `3d36ab51db80b7ce5fe68550fdd05a7fa971d5f0`，保留 Decisions、生图计费、百炼 TTS 及用量记账补丁。
- 上游修复 Chat / Responses / Anthropic 工具调用、截断收尾和用量统计，新增账号图片输入模型声明、上游错误统计与渠道实际响应模型展示开关（默认关闭）。
- 需审查的上游变化：Chat→Responses 因 length 截断改用 `response.incomplete`；Antigravity 全池耗尽改为 503/502；Anthropic 中断流将 message_start 的输出 token 纳入计费；Kimi `k3.1-pro` 裸模型 ID 从零价改用参考价。
- 唯一合并冲突位于账号提示测试，同时保留本地链接关联断言和上游布局断言。源码 `VERSION` 从标签中滞后的 `0.2.25` 修正为 `0.2.26`。依赖锁和迁移文件相对 stable 均无变化；本轮未连接数据库或执行迁移。
- 前端按锁文件、私有 store 安装并禁用安装脚本；构建、lint 和 392 个文件的 3252 项测试全部通过。
- Go 1.27.4 离线单元测试 62 个包通过；审核队列并发与会话绑定的服务层/仓储层定向 race 通过。静态检查首轮发现 Decisions 测试直接以小写键读取 `http.Header`，复用已有 `headerValuesFold` 后该定向用例通过，静态检查复验为 0 issues；未重跑全量单元。
- 同工作树前端构建后，以项目入口显式传入 `VERSION=0.2.26` 和 `-tags=embed` 构建后端；产物回读版本 `0.2.26`、提交 `3d36ab51db80b7ce5fe68550fdd05a7fa971d5f0` 一致。最后仅更新维护文档，提交和推送收尾不重复测试。
- 本机没有 Docker，完整 Docker/testcontainers 集成未运行；未发起真实付费上游调用，运行环境未核验。Actions 保持关闭，无 CI 通过结论；候选保持 Draft，等待隔离集成环境与用户审查，不自动合并或部署。
- 验证日志保存在 sqmc05 `/Users/suqing/.local/share/sub2api/sync/environment/v0.2.26-20261129/`。

## 2026-11-26 v0.2.25 后端复验与发布准备

- 用户授权联网补齐依赖、后端构建与相关回归，通过后合并 [PR #13](https://github.com/SisyphusSQ/sub2api/pull/13)、打附注标签 `sq/v0.2.25` 并按上一版方式发布 GitHub Release，Actions 保持关闭；部署不在本轮范围内。
- 在候选 `be8a289cb741c7535724fc43e6ba7903c53f588f` 上下载锁定的 `github.com/gorilla/websocket@v1.5.4-0.20240701034025-d67f41855da4`，模块校验和与 `go.sum` 一致，未修改 `go.mod` 或 `go.sum`。随后恢复离线、只读依赖和私有构建缓存。
- Go 1.27.4 的 `make test-unit` 完成，62 个包通过，覆盖 Decisions、生图计费、百炼 TTS 及本次上游相关回归。带内嵌前端的后端构建通过，显式传入 `VERSION=0.2.25`，产物版本和候选提交读回一致。
- 服务层请求头身份变量与 WebSocket 握手身份隔离的定向 `-race` 回归通过。对抗式复查未发现新的合并阻塞；相对 stable 的迁移文件仍无变化。
- 复用 2026-11-25 已构建的前端资源并记录 181 个文件的 SHA-256；沿用前端构建和 lint 通过、全量首轮 3205 项通过/1 项失败、修正断言后相关 10 项定向通过的既有结果，未重跑前端全量。
- 验证日志及后续打包、远端发布回执保存在 sqmc05 `/Users/suqing/.local/share/sub2api/checks/sq-v0.2.25-github-20261126/`。提交、合并、打标签及发布收尾复用本轮结果，不重复测试；实际发布状态以 GitHub 回执为准。
- Actions 保持关闭，无 CI 通过结论；完整 Docker/testcontainers 集成、数据库迁移及真实付费上游调用未运行。本轮只发布 GitHub 二进制附件，不发布 GHCR 镜像，不操作运行服务。

## 2026-11-25 v0.2.25 同步候选（未合入 stable，未部署）

- 基线为 `suqing/stable` 的 `52c6caffaa9c4258fd252137ca652190fe51feea`；合入上游正式标签 `v0.2.25`（`348997267d756eab5729bb6b78a275a15d18796a`），保留 Decisions、生图计费、百炼 TTS 和原有用量记账补丁。
- 上游新增请求头身份变量和账号上游分组同步，改进 OpenAI 错误透传与脱敏，并升级 `gorilla/websocket`。配置身份变量可能向上游发送用户 ID、API Key ID、分组 ID 或请求 ID，应按实际用途审查。
- 上游相对 v0.2.24 及本候选相对 stable 均无迁移文件变化；本轮未连接数据库或运行迁移。源码 `VERSION` 从上游标签中滞后的 `0.2.24` 修正为 `0.2.25`。
- Go 1.27.4 离线单元检查首轮 47 个包通过、17 个包未能构建或初始化；检查同时发现本地 Decisions 未适配上游 `ApplyHeaderOverrides` 新签名，现已传入出站请求上下文并补充身份变量回归。缺少 `github.com/gorilla/websocket@v1.5.4-0.20240701034025-d67f41855da4`，修复后的后端构建和回归未运行、产物版本未核对，不将部分结果记为全套通过。
- 前端使用私有 store、锁定依赖并禁用安装脚本，构建及 lint 通过；全量测试首轮 3205 项通过、1 项因上游布局变更导致旧 CSS 断言失败，调整为检查链接与提示的关联后，受影响文件的 10 项定向测试通过，未重跑全量。
- 本机没有 Docker，完整 Docker/testcontainers 集成未运行；本轮未发起真实付费上游调用。本候选尚未合并或部署。

## 2026-11-21 v0.2.24 同步候选阶段（当时未合入 stable，未部署）

- 后续 [PR #11](https://github.com/SisyphusSQ/sub2api/pull/11) 已于 2026-11-22 合入 stable；自有 fork 的 `sq/v0.2.24` GitHub Release 随后发布，历史 Release 不代表本轮核验了运行状态。

- 基线为 `suqing/stable` 的 `555bcb140792a73979d2f9d6bc3be95b224104f3`；合入上游正式标签 `v0.2.24`（`5c2982a81b46e2142d0143d2f83c1ce9c4da1d24`）。
- 上游拒绝请求体和 WebSocket 帧中的重复字段以防止模型与计费不一致，修复模型白名单绕过和 Codex 检索 403 导致账号停调；本地保留 Decisions、生图计费、百炼 TTS，以及已有缓存和音频字符量入账修复。
- 冲突处理保留 Decisions 路由，使用上游分组层请求体上限；百炼 HTTP 路由加入重复字段检查，百炼 WebSocket 首帧和后续文本帧在规范化前拒绝重复字段。
- 前端使用锁定依赖、私有 store 和禁用安装脚本；构建、lint 及 387 个文件的 3187 项测试通过。
- Go 1.27.4 离线单元测试首轮 61 个包通过，路由包因百炼入口缺少上游重复字段检查失败；修复后路由及处理器完整包测试、百炼定向测试通过，未重跑整个套件。带内嵌前端的后端构建显式传入 `VERSION=0.2.24`，产物版本核对为 `0.2.24`。
- 上游相对 v0.2.23 及候选相对 stable 均无迁移文件变化；本轮未连接数据库或执行迁移，既有 306 条迁移记录只作为历史证据。本机没有 Docker，完整 Docker/testcontainers 集成未运行；真实付费调用未获本任务授权。本候选尚未合并或部署。

## 2026-11-19 v0.2.23 同步候选阶段（当时未合入 stable，未部署）

- 后续 [PR #10](https://github.com/SisyphusSQ/sub2api/pull/10) 已于 2026-11-19 合入 `suqing/stable`，合并提交 `555bcb140`。同日另行授权部署的回执位于 sqmc05 `/Users/suqing/.local/share/sub2api/checks/v0.2.23-release-20261119-555bcb14/deployment-receipt.json`；该历史回执不代表本轮核验了运行状态。

- 从 `suqing/stable` 的 `6f9121d4a258f930e0d391249a852a0468158004` 合入上游正式标签 `v0.2.23`（`5af9afb588c4b014b3df9db7d4073af1f8ae01b6`），包含 v0.2.22 的批量扣费、分组 Ultra Fast 和 Vertex 区域能力，以及 v0.2.23 的 GPT-6.2 定价、流式处理和缓存写入 TTL 修复。
- 保留 Decisions、生图计费、百炼 TTS 及 `249_bailian_audio_usage.sql`。计费冲突保留上游统一计费入口和本地图片 Token 定价与模式标记，内存测试沿用本地隔离进程助手。候选将上游标签内滞留的 `VERSION` 从 `0.2.22` 改为 `0.2.23`。
- Antigravity JSON 和 SSE 的缓存写入总量按现有计费口径写入用量日志和扣费指纹。上游总量为零、缺失或 `null` 时，使用 5m 和 1h 明细回退所得的计费总量。正总量仍作为计费上限，原始响应与明细保留。
- JSON、SSE 及迟到 SSE 明细均有回归覆盖。修复后用 Go 1.27.4 重跑全量单测，62 个包通过。
- 隔离 PostgreSQL 对账中，JSON 与 SSE 各记 `50 = 20 + 30` 个缓存写入 token，各重放一次后共 2 条账单和 2 条去重记录，余额与 Key 配额均变动 USD 0.00049920。测试使用模拟上游。
- 用量日志批量写入 SQL 的 `SELECT` 补齐 `audio_input_characters`。隔离 PostgreSQL 回归读回字符数 `0、17、42`，三条记录共享同一个 PostgreSQL 事务 ID。修复前相同用例通过三个单条事务写入。修复后重新执行六项定向集成，含上述 Antigravity 对账，均通过且没有单条回退记录。
- `feb9dd80` 的隔离验证已通过 Go 1.27.4 嵌入构建、前端构建与 lint、Vitest 全量 3148 项及 PostgreSQL 定向集成 22 项。项目迁移器在 v0.2.21 等价基线上完成 303 → 306，原校验和不变，重跑无新增。分组日汇总迁移遇锁超时，释放锁后重试成功。本次修复未改变迁移文件，对账前后复核 306 条迁移历史一致。
- 候选阶段 PR 保持 Draft。当时完整 Docker/testcontainers 集成、真实供应商调用、生产快照规模和旧镜像回退仍待验证；后续独立发布验收以部署回执为准。

## 2026-11-12 v0.2.21 已部署 sqmc03（TOO-703）

- [PR #8](https://github.com/SisyphusSQ/sub2api/pull/8) 已合入 `suqing/stable`，运行源码固定为 `2b5b6b67d7b05189412cfb3c8008ecd9a2b311e0`，版本 `0.2.21+sq.2b5b6b67`。在 sqmc05 交叉构建 Linux arm64 后端，复用此前完整验证的嵌入前端，在 sqmc03 按既有固定基础镜像打包。
- 镜像 `localhost/sub2api:v0.2.21-2b5b6b67`，镜像 ID `61e76ac8fe84afc3c6d44de5a71944c120746b1893da9da01777aee43afd7a01`；运行二进制 SHA-256 `2f589e678db02653bb655f2299c2420202f464231f0a7ccd625331ff6e597f78`。
- 生产快照在独立内部网络演练 301 → 303；新增覆盖索引与缓存 TTL 两份迁移，原校验和不变，索引 valid/ready。新镜像首次启动含迁移约 11.938 秒，重复启动历史不变；旧生产镜像 `v0.2.20-ceb7c47a` 可读取升级后的账号及账单，余额、配额、账单和去重基线一致。
- 2026-11-12 11:09（Asia/Shanghai）暂停 8080 入口、等待在途归零，备份配置、应用卷、PostgreSQL dump、Redis RDB 和业务基线后，仅替换应用；维护窗口约 17.349 秒，入口已恢复。生产迁移为 303，维护前后余额、Key 配额、账单和去重基线不变；PostgreSQL/Redis 未重启，三个命名卷未变化，保留应用 1 GiB 内存及显式 512 MiB 请求体预算。
- sqmc05 回读生产健康接口、首页及 6 份前端入口资源成功，资源 SHA-256 与固定构建产物一致；管理版本、账号、用量和并发接口可读取。临时演练容器、网络及生成的 JWT 文件已清理，生产配置和备份留在 sqmc03 私有目录。
- 发版收尾复用 11-11 的整体回归和 9 次真实上游验收，没有重复运行回归套件或发起付费请求。候选与合并提交均未产生 GitHub Actions run；用户明确授权后继续合并部署，不将检查缺失记为 CI 通过。供应商账单、真实 ChatGPT OAuth/WS 生图及生产负载仍未验收。
- 私有回执：sqmc03 `/Users/suqing/.local/share/sub2api/deployments/v0.2.21-20261112-2b5b6b67/deployment-receipt.json`；备份 `/Users/suqing/.local/share/sub2api/backups/v0.2.21-20261112-2b5b6b67/`。旧固定镜像保留；回退仅替换应用并保留升级后的数据库，不用旧库覆盖后续账本。步骤见 [上线与回退流程](v0.2.21-deployment.md)。

## 2026-11-11 v0.2.21 同步候选（未合入 stable，未部署）

- 从稳定提交 `ceb7c47a0` 合入上游正式标签 `v0.2.21`（`10ba8f9b4`），保留生图计费、Decisions、百炼 TTS；处理 10 个冲突文件，合并百炼字符量与 30m/12h 缓存用量的 Ent、SQL 写入/读取和测试，复用既有独立进程内存测试助手。
- 修正标签内滞留的源码版本标识为 `0.2.21`；新增集成断言同时读回百炼字符量与两种缓存 TTL。没有新增依赖或修改已应用迁移。
- 前端 384 个文件、3111 项测试及 lint/typecheck/build 通过；Go 全量 unit 62 个包通过，关键 race、lint、嵌入前端构建通过。服务器集成首轮仅并发迁移的 30 秒期限失败，使用仓库外服务器覆盖文件延长至 180 秒后单项通过；权限/密钥和审计 PostgreSQL/Redis 补测通过。未把首轮退出 1 或被跳过用例记为通过。
- 在此前服务器专用测试库完成项目迁移器演练：生产等价的 301 条历史升级至 303 条，原校验和不变，重复启动历史不变。并发索引以非事务执行；生产规模建索引耗时和旧生产镜像回退演练仍需上线前完成。
- 9 次真实上游调用全部 HTTP 200，5 份音频可解码、2 张 1024×1024 PNG 有效；9 条账单、9 条去重及余额/Key 配额复算一致，网关内部扣费 USD 0.01367413，供应商账单未核对。另有 3 次确定性 TTL HTTP E2E 通过，与真实调用费用分开记录。
- 官方隐藏后台 `iab` 验证登录、账号列表、使用记录与 TTL 价卡字段。详细覆盖、跳过项和私有证据入口见 [TOO-703 验证记录](too-703-verification.md)，部署与回退步骤见 [v0.2.21 上线流程](v0.2.21-deployment.md)。源码 PR、远端 CI 和部署状态以实际回执为准。

## 2026-11-08 v0.2.20 同步与 Review 修复（未部署）

### Review 修复与补充实测

- 从 PR #5 的 `084239cf` 建立 `suqing/fix/pr5-sync-regressions`，修复位于开发目录 `/Users/suqing/Coding/golang/00_self/sub2api`。用户已授权通过 ensure / ship 记录并交付，源码合入与远端 CI 状态以该修复分支的实际 PR 回执为准；生产部署仍单独决定。
- 图片流超限和原样透传测试按本地生图计费契约校验 `ImageOutputTokens`，保留实际计费逻辑，以及原始帧、终止事件、上游资源释放等断言。
- 百炼统一语音和两个原生 HTTP 入口复用请求体公共错误处理；覆盖超限 413、超时 408、截断 400、内存预算不足 503 / `Retry-After` 和取消 499。新增用例先复现原错误，再验证修复。
- 全量回归期间发现两项既有内存断言受到进程内其他后台分配干扰：账号映射的堆增量测试与大转义字符串的零分配测试。两者改在独立测试进程运行，保留原 8 MiB 上限、零分配要求及全部业务断言；未修改业务实现。
- 已补齐锁定版本 Go 依赖，未修改 `go.mod` / `go.sum`。前端按锁离线安装且禁用安装脚本，重新构建前端及嵌入前端的后端；产物版本标识为 `0.2.20+pr5fix.084239cf`，不作为发版。
- Go 1.27.3 的 `GOFLAGS='-mod=readonly -p=1' make test-unit` 完整通过；百炼、图片流、图片计费和 Decisions 定向测试及 race 通过。内存测试辅助函数最后改为使用 `os.Executable()` 定位自身后，两项内存测试各连续 3 次通过；最终源码静态检查为 `0 issues`。
- 真实验收使用 sqmc03 新建的临时 PostgreSQL 容器、sqmc05 独立 Redis 与回环网关 `127.0.0.1:8087`。项目迁移器从 300 条历史迁移升级到 301 条，仅增加 `249_mcp_oauth.sql`；原 300 条校验和全部匹配，重复启动后历史不变。同步专用库仍为 299 条，未写入生产数据库。
- 9 次真实上游调用全部 HTTP 200：百炼 plus/flash 各非流式及流式、next 非流式共 5 次；Decisions 的 predicate/choice/score 组合 2 次；Flare 非流式图片及 Sunburst SSE 图片各 1 次。5 份 MP3 均可解码，2 张 PNG 均为 1024×1024。Decisions 本轮两次均未报告缓存命中，不将其计为真实缓存验收。
- 9 条账单、9 条扣费去重记录及余额 / Key 配额逐笔核对一致；图片输出只计入图片输出费用，百炼字符与 Token 分别按显式价卡复算。网关内部扣费合计 USD 0.01351728；供应商实际账单未核对。真实 ChatGPT OAuth、WS 生图及本轮未调用的其他协议仍未实测。
- 测试账号和 Key 已停用，账号中的上游凭据已清除；账单、数据库备份与私有证据保留在 sqmc05 `/Users/suqing/.local/share/sub2api/checks/pr5-sync-regressions-20261108/`。临时网关、Redis、SSH 转发和 PostgreSQL 容器均已停止，sqmc03 原容器状态与启动时间未变。
- `make test-integration` 退出成功，但 Docker/testcontainers 相关测试因本机缺少 Docker 而自行跳过，本地集成仅记为部分覆盖；远端 CI 以平台回执为准，生产部署未执行。

### 初始候选记录

- 从 `suqing/stable` 提交 `89bae09db` 合入上游正式标签 `v0.2.20`（提交 `dab829a4e`）；上游包含 MCP OAuth、管理密钥范围、请求资源限制和图片尺寸路由等变化。
- 保留 Decisions、生图计费和百炼 TTS 本地实现；账户表单冲突同时保留 Decisions 默认端点与上游图片尺寸档位。前端依赖锁与上游正式版一致；已回迁 OAuth 修复的后端等价回归仍待执行。
- 首个候选的 GitHub 安全检查发现 Decisions 调用了上游已删除的 `extractMaxBytesError`；现已改用上游统一的请求体错误处理，并增加超限、超时、截断和内存预算回归用例。这些 Go 用例尚未在本机运行，新的 CI 结果须另行核对。
- 前端依赖按锁安装且未执行安装脚本。修复上游配额测试缺少本地百炼平台及管理员密钥页面的百炼名称语言适配后，前端构建通过；完整 Vitest 384 个文件、3090 项测试通过。
- 专用测试库的 299 条迁移记录及摘要与既有基线一致；两份 `249` 迁移在单事务内执行并检查预期表与列，随后回滚并确认迁移历史未变。此项未运行项目迁移器，也不是部署迁移；上线前仍须核对数据库状态、迁移与回退风险。
- Go 缓存缺少 `github.com/MoeForge/moego@v0.1.0-alpha.1`、`github.com/andybalholm/brotli@v1.2.7` 和 `github.com/klauspost/compress@v1.20.2`，离线后端构建和回归阻塞。Docker/testcontainers 集成、真实付费上游调用及运行环境验收未执行。
- 本条仅记录候选验证；PR 审查、稳定分支接受和部署需另行完成。

## 2026-11-01 百炼 TTS 补丁（TOO-680）

- 基线 `eaf9d0e7b`；新增百炼 API Key 平台、HTTP/SSE/原生 WS 和统一语音入口，plus、flash、next 实际上游调用通过；next 仅开放非流式。
- 字符与 Token 用量按实际 usage 分别结算，迁移 249 新增字符量列；按 1 USD = 7 CNY 固定换算生产价卡。音频转发或临时预览，不永久归档。
- 全量 Go 单元、WS 定向 race、源码 lint、前端 lint/typecheck/577 项关键测试通过；扩展价卡和模型广场回归另有记录。真实账本与余额复算一致，详见 [TOO-680 验证记录](too-680-verification.md)。
- sqmc03 部署前备份已完成，原数据库迁移至 248；本次新增列兼容旧二进制，回退保留该列。固定自有镜像、最终源码 SHA、部署与配置验收结果统一回写 [TOO-680](https://linear.app/sisyphus-sq/issue/TOO-680) 交付评论，避免在构建前预写镜像摘要。

## 2026-10-31 上游修复回迁（源码记录）

- 上游正式版基线仍为 `v0.2.19`；从尚未发布的上游 `main` 定向回迁 OAuth 非流式响应修复 `6b2fdfcac`、`9b5407449`、`4db8402b5`，以及前端安全修复 `d851a3847`。未合入整个上游开发分支。
- 前端依赖更新 `vue-i18n` / `@intlify/message-compiler` 至 `11.4.16`、`decode-uri-component` 至 `0.5.1`；同时将 `follow-redirects` 升至 `1.16.2` 以修复 GHSA-mrwp-f3q8-3g9p。CI 的前端 Node 版本与上游一致调整为 24。
- 前端构建、ESLint 和全部 Vitest 测试通过（375 个文件、3012 个测试）；本机 Node 为 26.8.1。隔离静态预览在禁止 `unsafe-eval` 的 CSP 下显示中文登录页且无浏览器控制台错误，公共设置接口为模拟数据。
- Go `1.27.3` 全量单元测试中 58 个包通过；另有 3 个仓储测试被本次隔离代理错误拦截，在移除代理后分别重跑通过。OAuth 6 项回归和定向 race、`internal/service` 静态检查通过；嵌入前端的后端构建及 `0.2.19` 版本标识核对通过。
- 获用户授权后，以模拟 OAuth 账号和测试传输适配器向 OpenAI 官方 Responses API 发起 3 次真实流式请求，覆盖透传非流式、非透传非流式及透传流式；均通过，共 36 个输入 token、6 个输出 token。按[公开标准单价](https://developers.openai.com/api/docs/models/gpt-4.1-mini)且假设输入均未命中缓存估算约 USD 0.000024，实际供应商账单未核对。真实 ChatGPT OAuth 授权及完整网关数据库记账链路未验证。
- 生产依赖安全审计仍有 2 项既有 `xlsx` 高危公告，项目例外按仅用于导出、不得解析不可信表格的条件生效至 `2027-01-06`；安全门禁通过。全依赖审计另有既有开发工具告警，包括 Vitest / Tinypool 的 3 项 critical；未在本次扩大处理范围。上游 Docker/testcontainers 集成套件未运行，本次没有数据库迁移或部署。源码合并状态以 GitHub PR 为准。

## 2026-10-29 初始化

适用机器：sqmc03 + sqmc05。

- 稳定源码基线：上游 v0.2.19；main 单独跟踪上游开发分支。
- sqmc03 初始化前运行镜像：docker.io/weishaw/sub2api:0.2.19；本次不重建、不升级、不重启。
- 本次只迁移源码目录、外置配置、建立 fork 分支和维护文档，并为 sqmc05 准备同一仓库。
- 尚未产生自有业务版本、完成业务补丁或启用定时任务。
- 不将初始化当成构建、测试或部署验收；提交收尾按约定不重复测试。
- sqmc03 配置迁移前备份：/Users/suqing/.local/share/sub2api/backups/path-migration-20261029/deploy.env，仅本机私有存放。

后续每版记录上游标签、源码提交、补丁增删、已有验证证据、镜像摘要、部署机器和数据迁移/回退限制。
