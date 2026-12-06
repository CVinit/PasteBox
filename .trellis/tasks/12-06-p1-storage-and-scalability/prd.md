# Phase 2: 后端连接池保护、大文件存储升级与性能扩容

## Goal

围绕确认的 **方案 A（服务端 S3 分片流式上传 + 预签名下载直链 / HTTP Range 断点续传）**，消除 PasteBox 在大文件并发传输、高频列表读取与多实例部署下的核心架构瓶颈：解除 `pgxpool` 连接池饥饿与同用户重复上传浪费，升级 S3 大文件分片上传与直链/Range 下载，消除千级 N+1 SQL 与双倍会话查库，收敛进程内无界内存增长，并真正启用已部署的 Redis 承载分布式限流、探活缓存与 SSE 跨实例即时广播。

## Requirements

1. **R1 数据库连接池保护、秒传跳过与上传临时空间门控**
   * 显式配置 `pgxpool` 连接池参数（如支持 `PASTEBOX_DB_MAX_CONNS`，默认提升至合理并发上限而非低核机器默认的 4 连接）；在 `WithObjectRefLock` 中若 `pg_advisory_unlock` 失败则主动销毁该连接（`conn.Hijack().Close()`），防止带锁脏连接回到连接池造成死锁。
   * **两阶段引用预留解耦网络 I/O**：`reserveAndStorePreparedObject` 仅在毫秒级短锁内递增 `object_refs` 引用计数并立即释放数据库连接；S3 上传在锁外无连接占用下执行；若 `ref.RefCount > 1` 且对象已在存储中存在（`HeadObject`），直接跳过 S3 上传实现**同用户大文件毫秒级秒传**；若上传失败则在短锁内安全回退引用计数。
   * 为本地临时上传缓冲（`PrepareAttachmentUploadWithLimit`）增加全局并发度与总字节预算控制，超限时快速返回 `503 upload_busy`（带 `Retry-After`），避免并发大文件撑爆容器 `/tmp`。

2. **R2 S3 分片上传（Multipart）+ 预签名下载直链（Presigned GET）+ HTTP Range 断点续传**
   * **S3 Multipart Upload**：在 `internal/objectstore` 中基于现有 `aws-sdk-go-v2/service/s3` 实现大文件自动分片上传（超过分片阈值如 `8 MiB` 自动走 `CreateMultipartUpload` -> `UploadPart`（支持单分片重试）-> `CompleteMultipartUpload`，失败或取消自动 `AbortMultipartUpload`），突破单次 PUT 脆弱性与超时瓶颈。
   * **HTTP `Range` 断点续传**：在 `S3Store` 与下载 Handler（所有者下载与分享下载）端到端支持 `Range: bytes=start-end`（返回 `206 Partial Content`、`Content-Range`、`Accept-Ranges: bytes` 与 `ETag`）；同一文件的后续分片续传请求（`start > 0`）仅按实际切片字节计入每日流量，不重复扣减分享 `MaxDownloads` 次数上限。
   * **预签名下载直链（Presigned GET）**：支持 `PresignGetObject`（携带安全 `response-content-disposition` 与短期过期时间）；当开启直链下载配置（`PASTEBOX_S3_PRESIGN_DOWNLOADS=true` 或后台 S3 配置项，且为非阅后即焚流守卫场景及 `https://` 端点）时返回 `307 Temporary Redirect` 直连对象存储（卸载 R2/S3 出站带宽），阅后即焚会话流与本地开发默认保持流式代理以确保随时中断销毁语义与现有接口测试兼容。

3. **R3 消除 N+1 SQL 查询、请求级会话复用与配额字节修正**
   * **消除双倍会话查库**：在 `httpserver` 请求 `Context` 中缓存当前请求首次解析出的 `UserView`/未登录结果，使 `rateLimit` 与 `requireUser` / `optionalUserID` 共享同一次查询。
   * **消除千级 N+1 查询与大字段拉取**：在 `internal/postgres` 中提供按 `paste_ids` 批量读取附件（`ANY($1)`）与按用户/Paste 批量聚合能力，重构 `ListPastesWithContext`、`AdminPastesWithContext`、`AdminAttachmentsWithContext`、`AdminUsersWithContext` 中的逐行循环查库；优化 `ShareStatusWithContext` 仅查询 Paste 状态元数据而不每 2 秒拉取完整 `text_body`。
   * **修正多字节 UTF-8 文本配额计数**：将 `UserContentMetrics` 中的 `length(p.text_body)` 修正为 `octet_length(p.text_body)`，与 Go 层 `len(text)` 字节计量严格一致。

4. **R4 收敛进程内无界内存缓存与全局锁内 Argon2**
   * 将 `guestUserForToken` 中的 `argon2id` 派生移出 `s.mu.Lock()`（或改用快速 HMAC/SHA-256 派生访客内部占位密码哈希，因为访客账号从不通过密码登录，仅凭高熵 `guestToken` SHA-256 寻址！），彻底消除新访客上传时全局锁阻塞 30~80ms 的抖动。
   * 当持久化 PostgreSQL Store 已启用时，停止向 `s.auditLogs`、`s.webhookEvents`、`s.mails` 无界追加历史流水，并为进程内对象缓存施加容量上限保护；在 `RefreshRuntimeConfig` 周期同步中一并刷新跨实例 `Catalog`（套餐与价格配置）。

5. **R5 启用 Redis 承载跨实例分布式限流、`/readyz` 短缓存与 SSE 事件唤醒**
   * 实现轻量零外部依赖的原生 Go RESP 客户端 `internal/redisstore`（对接 `PASTEBOX_REDIS_ADDR` 及可选 `PASTEBOX_REDIS_PASSWORD`，无需新增第三方 `go.mod` 依赖即可离线构建）：
     1. `/readyz` 使用真实 Redis `PING` 校验，并对完整下游探活结果做短暂内存/Redis 缓存（如 3 秒），防止高频监控探针打爆下游 TCP 连接；
     2. HTTP 限流器优先使用 Redis 原子固定窗口计数（`INCR` + `PEXPIRE`），多 API 实例共享限流配额，Redis 不可达时自动优雅降级为进程内限流；
     3. 新增事件通知总线（进程内通知 + Redis `PUBLISH/SUBSCRIBE` 跨实例广播），在传输创建/发布/领取/销毁、内容保存、会话注销时即时唤醒对应账号或分享的 SSE 订阅协程立即推送快照，同时保留低频兜底轮询确保零丢包。

## Acceptance Criteria

* [x] 慢速 S3 上传期间不持有 `pgxpool` 连接；`pg_advisory_unlock` 失败时连接被销毁不回池；同用户上传相同 SHA-256 文件命中已存在对象时跳过重复 S3 上传。
* [x] 超过分片阈值的文件通过 S3 Multipart Upload 完成上传，中途失败自动触发 `AbortMultipartUpload`；下载支持 `Range` 返回 `206 Partial Content` 且续传切片不重复扣减 `downloadCount`；开启 `presignDownloads` 时对合规下载返回 `307` 预签名直链，阅后即焚流仍走实时守卫流。
* [x] 同一认证 HTTP 请求仅查询一次会话用户；`ListPastes` 与后台列表消除 N+1 附件查询；中文/多字节 UTF-8 文本在 `UserContentMetrics` 中按字节数（`octet_length`）精确统计。
* [x] 访客请求不再在 `s.mu` 锁内运行慢速 Argon2；PostgreSQL 模式下连续写入审计日志/Webhook/邮件不再导致进程内切片无限增长；跨实例修改套餐价格后对端实例自动同步生效。
* [x] 对接真实/模拟 RESP Redis 服务通过分布式限流、`/readyz` 探活与跨实例 SSE 即时唤醒测试；未配置 Redis 时全部现有单测无感降级通过。

## Definition of Done

* 单元、并发（`-race`）与模拟 S3 Multipart / Range / Presign / RESP Redis 测试齐备
* `make test-web`、`make build`、`go vet ./...`、`go test -race` 与生产预检全部通过
* 更新 `.trellis/spec/backend/` 相关规范文档

## Technical Approach

分四个内聚批次推进验证：
1. **Batch 1（连接池保护、两阶段对象锁解耦、同用户秒传与临时空间预算）**：`cmd/pastebox/main.go`、`internal/postgres/content_metadata.go`、`internal/app/attachment_streams.go`。
2. **Batch 2（S3 分片上传、HTTP Range 断点续传与预签名下载直链）**：`internal/objectstore/s3.go`、`dynamic.go`、`internal/config/config.go`、`internal/app/attachment_streams.go`、`internal/httpserver/server.go`。
3. **Batch 3（N+1 批量查询、请求级会话缓存、`octet_length` 修正与无界内存/锁优化）**：`internal/postgres/content_metadata.go`、`internal/app/{pastes,admin,status,runtime_control,audit,operations_repository}.go`、`internal/httpserver/server.go`。
4. **Batch 4（原生 Redis 客户端接入：分布式限流、`/readyz` 探活短缓存与 SSE Pub/Sub 即时唤醒）**：`internal/redisstore/`、`internal/httpserver/{server,status}.go`、`cmd/pastebox/main.go`。

## Decision (ADR-lite)

* **Context**：大文件传输与多实例扩容同时面临 DB 连接池饥饿、公网下载出站带宽、N+1 SQL 与闲置 Redis 问题。
* **Decision**：采用服务端 S3 Multipart 上传 + 可配置 Presigned GET 直链 + 全路径 HTTP `Range` 续传（方案 A），并以原生 Go RESP 客户端启用已部署的 Redis（零外部新依赖，离线可编译，故障自动降级）。
* **Consequences**：无需强制生产 Bucket 改动浏览器跨域 CORS，完整保留服务端 SHA-256 去重、MIME 安全嗅探与阅后即焚流实时熔断能力，同时实现跨实例限流与毫秒级 SSE 同步。

## Out of Scope

* 浏览器端直接向 S3 发起 Multipart PUT（需 Bucket CORS 改造）
* `web/src/App.tsx` 与 `internal/httpserver/server.go` 目录重构拆分（Phase 3）
* 二维码、打包 ZIP 下载、代码高亮与真实支付下单 API（Phase 4）
