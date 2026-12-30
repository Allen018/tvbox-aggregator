# tvbox-aggregator

高性能 TVBox 聚合订阅源系统：**Go 高并发 TTFB 连接探测 + GitHub Actions 定时调度 + Cloudflare Pages 全球边缘分发**，零服务器成本，输出按连接速度排序的订阅配置。

## 特性

- **多入口自动发现**：GitHub 代码搜索 + clbug 聚合页 + 公开索引站自动发现新源，连续 2 轮验证成功才晋升，产物标注 `[新发现]`
- **TTFB 连接探测**：100 协程并发，仅测量 HTTP 首字节时间（不对视频分片做带宽测速），单源 5 秒熔断
- **强类型防崩**：Go 编译期类型检查 + 自定义宽容 JSON 解析，上游脏数据不中断流水线
- **纯净筛选**：名称/key/api/ext/分类多层识别，自动排除网盘、哔哩、推送、搜索、应用商店、急救、教程、直播、DJ、听书、养生、儿童等非点播源，并屏蔽成人色情源
- **成人色情源屏蔽**：源池、白名单、订阅提取、自动发现与最终产物全链路拦截色情站点，被屏蔽源不参与测速、不落盘
- **双轨分发**：探测成功的源按 TTFB 评分排序；国内保底白名单免测置顶，标注 `[国内直连]`
- **防跑路**：spider jar 本地托管 + 配置直链重写，Cloudflare 自定义域名毫秒级响应
- **可诊断**：每轮输出 `dist/status.json`，全量 TTFB 探测与存活探测结果一目了然

## 目录结构

```text
tvbox-aggregator/
├── .github/workflows/
│   ├── auto-update.yml        # 每三天定时调度，产物发布到独立 dist 分支
│   └── keepalive.yml          # 每月一次心跳提交，防止 schedule 被禁用
├── config/
│   ├── sources.yaml           # 人工维护源池（采集站 API + 爬虫站）
│   ├── whitelist.yaml         # 国内专属保底源白名单
│   ├── discover.yaml          # 自动发现配置（通道开关与限额）
│   └── discovered.yaml        # 自动生成的发现源池（勿手改，每轮刷新）
├── internal/
│   ├── model/                 # 强类型数据结构与宽容解析
│   ├── filter/                # 成人色情源识别与屏蔽（关键词、域名、URL 多层规则）
│   ├── fetcher/               # 并发抓取器（连接池复用、自定义请求头、脏数据隔离）
│   ├── tester/                # TTFB 连接速度探测器（不做 m3u8/分片测速）
│   ├── discover/              # 全网发现：双通道候选收集、端点验证、分层入池
│   └── builder/               # 结果清洗、智能打标、JAR 本地化、多版本产物
├── dist/                      # 自动生成的产物（tvbox.json 单一订阅版 / status.json 诊断）
├── jar/                       # 本地托管的 spider.jar（防上游失效与篡改）
├── go.mod
├── main.go
└── README.md
```

## 本地运行

需要 Go 1.22+：

```bash
go build -o tvbox-aggregator .
./tvbox-aggregator -sources config/sources.yaml -whitelist config/whitelist.yaml -out dist
```

> Windows cmd 下若日志中文显示乱码，先执行 `chcp 65001` 切换到 UTF-8 代码页即可（不影响产物文件，产物均为 UTF-8）。

可选参数：

| 参数 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `-sources` | `config/sources.yaml` | 源池配置文件 |
| `-whitelist` | `config/whitelist.yaml` | 白名单配置文件 |
| `-discover` | `config/discover.yaml` | 自动发现配置（不存在则跳过发现） |
| `-discovered-out` | `config/discovered.yaml` | 发现源池输出路径 |
| `-out` | `dist` | 产物输出目录 |
| `-jar-base` | 环境变量 `TVBOX_JAR_BASE_URL` | 本地托管 jar 的 CF 基础地址（如 `https://你的域名/jar`），为空则不重写 |

GitHub 代码搜索通道需要认证：本地运行前设置环境变量 `GITHUB_TOKEN`（未设置时该通道自动跳过，不影响其余流程）。

## 订阅直链

> **产物发布机制**：`main` 分支只放代码；GitHub Actions 每三天把生成的 `dist/` 以单快照提交发布到独立的 **`dist` 分支**。Cloudflare Pages 的生产分支应设为 `dist`，输出目录 `/`。这样本地 `main` 与远端永远不会因产物更新而分叉，上传代码不需要 rebase 或 force push。

部署到 Cloudflare Pages 并绑定自定义域名后（见下文），将以下地址复制到 TVBox / 影视仓 / FongMi 客户端的「订阅地址」：

| 版本 | 主直链（Pages 自定义域名） | 兜底直链（jsDelivr） |
| :--- | :--- | :--- |
| 单一订阅版 | `https://你的域名/dist/tvbox.json` | `https://cdn.jsdelivr.net/gh/<用户>/<仓库>@dist/dist/tvbox.json` |

**单一订阅版规则**（`dist/tvbox.json`）：

- **客户端兼容**：每个站点输出必填 `key`（优先保留上游原始值，缺失时稳定生成并保证唯一）；`type=3` 站点写入客户端实际读取的 `jar` 字段，并在顶层输出全局 `spider` 作为默认 JAR；`lives`/`parses` 输出为空数组
- **保底直连源**：`config/whitelist.yaml` 中配置了若干免 JAR 的 type 0/1 采集站，海外探测失败也不影响置顶保留，确保即使爬虫 JAR 失效仍有线路
- **数量**：固定收录 **80 条**源（`config/sources.yaml` 的 `top_n` 可调）
- **清洗**：自动剔除探测失败/海外封锁源；按名称+key+api+ext+分类排除网盘、哔哩、推送、搜索、应用商店、急救、教程、直播、DJ/听书/养生/儿童/儿歌等非点播源；全链路屏蔽成人色情源（最终产物再次兜底）；白名单源仅保留存活探测通过者
- **排序与名额**：白名单源（`[国内直连]`）置顶，TTFB 探测成功的源按评分（100ms 满分、5s 归零）降序填充，爬虫站（未测速）只填剩余名额
- **标注**：每个源带状态标签（`🚀 120ms` / `[未测速]` / `[国内直连]` / `[新发现]` 等），一眼识别连接质量

## 部署步骤

### 1. GitHub 仓库

1. 新建公开仓库（公开仓库 Actions 分钟数免费），推送本工程代码。
2. 进入 `Settings -> Actions -> General -> Workflow permissions`，勾选 **Read and write permissions**（工作流自动提交产物所需）。
3. （可选）`Settings -> Environments and variables -> Variables` 添加 `TVBOX_JAR_BASE_URL = https://你的域名/jar`，用于产物中 jar 地址的本地化重写。

### 2. Cloudflare Pages

1. Cloudflare 控制台 → **Workers & Pages → Create → Pages → Connect to Git**，选择该仓库。
2. 构建配置保持默认（构建命令留空，输出目录 `/`）。
3. **绑定自定义域名**（`*.pages.dev` 免费域名在国内可能被间歇干扰，自定义域名是可达性关键）。
4. 每次 GitHub Actions 更新 `dist/` 后，Pages 将在约 10 秒内自动同步至全球 CDN。

### 3. jar 本地托管

将确认可自由分发的 spider jar 放入仓库 `jar/` 目录并推送，全量版与多仓版中的爬虫源 `spider` 字段会自动重写为 `TVBOX_JAR_BASE_URL` 下的本地地址，防上游失效与篡改。

## 配置说明

### config/sources.yaml

| 字段 | 必填 | 说明 |
| :--- | :--- | :--- |
| `top_n` | 否 | 单一订阅版收录数量，默认 25 |
| `name` | 是 | 站点名称 |
| `url` | 是 | 采集站 API 地址、爬虫站主页，或订阅式源的配置地址 |
| `api` | 否 | 站点 api 地址（采集站 API / 爬虫站 spider 名或 JS 地址）；缺省用 url |
| `type` | 是 | `collect`=采集站（测速参与排序）；`spider`=爬虫站（免测，订阅中保底保留）；`subscription`=订阅式源（抓取配置提取内部站点合并入池，组本身不输出） |
| `category` | 否 | 分组标注（预留） |
| `spider` | 爬虫站必填 | spider jar 原始地址 |
| `headers` | 否 | 按站点自定义请求头（反爬校验，如 `Referer`/`Cookie`） |
| `skip` | 否 | 跳过测速（仍参与配置输出） |
| `local_jar` | 否 | 爬虫站 spider 地址是否重写为本地托管（需 jar 已放入仓库 jar/ 目录；订阅提取的第三方 jar 不重写） |

### config/whitelist.yaml

命中白名单的采集站**免测速**，仅做存活探测（GET 首页/API），自动标注 `[国内直连]` 并置顶。海外返回 403/503 属预期内（国内可直连），不计为失效；网络层失败才计为疑似失效。白名单仅收录综合影视点播源，纯成人色情采集站（如已知的 奶香、鸡坤 等）已移除并加入成人域名黑名单。

### config/discover.yaml（全网自动发现）

| 字段 | 说明 |
| :--- | :--- |
| `enabled` | 发现总开关，关闭时沿用上轮发现池 |
| `max_sources` | 每轮最多收录的发现源数量，控制测速耗时 |
| `github.enabled` / `github.queries` / `github.per_page` | GitHub 代码搜索通道（官方 Search API，需 `GITHUB_TOKEN`），按关键词逐条搜索公开仓库中的采集 API 地址 |
| `index_sites` | 社区聚合索引站列表，抓取页面并提取其中的采集站链接（按需维护） |

**发现与入池机制**：双通道收集候选 → 去重并排除人工源/白名单 → 探测标准 API 端点验证（要求 HTTP 200 + 合法 JSON + 有视频列表）→ 与上轮发现池合并复验（淘汰失效源）→ 验证通过的源写入 `config/discovered.yaml` 并参与本轮测速，产物中标注 `[新发现]`。

**合规边界**：仅探测公开 HTTP 端点，不突破反爬、不绕过 robots、不访问需认证内容；全局限速、低频率运行。搜索引擎结果页不做抓取（如需搜索引擎通道，应走官方 Search API 而非解析结果页）。

### 成人色情源屏蔽

- **识别维度**：站点的 `name`、`key`、`api`、`ext`、`jar`、`spider`、分类、来源 URL，以及订阅地址的 host/path；白名单与源池配置中的名称、URL、备注、请求头同样参与检查。
- **匹配规则**：中文色情特征词与成人品牌按子串匹配；英文成人词按单词/分隔符边界匹配，避免误伤 `avatar`、`java`、`nav` 等正常名称；域名额外识别 `av`、`av99` 等独立标签；文本会先做 URL 解码再匹配，识别编码后的关键词；已收录 `naixxzy`、`jkunzy` 等伪装成普通采集站的成人域名。
- **拦截环节**：源池与白名单加载入口、订阅抓取与子订阅展开、自动发现候选验证/观察池合并/落盘、build 最终产物生成均会过滤（`tvbox.json` 与 `status.json` 均不输出成人源）。发现阶段若订阅配置内含成人站点或成人子地址会整条拒绝；人工订阅则逐站剔除并保留正常站点。
- **非影视点播过滤**：除成人源外，DJ/FM、听书/有声书、养生/健康、儿童/儿歌/少儿、音乐、戏曲、体育、网盘、工具等非点播站点也会在订阅提取阶段剔除，不进入测速与状态诊断；规则位于 `internal/filter/category.go`。
- **词表维护**：规则集中在 `internal/filter/adult.go` 与 `internal/filter/category.go`，新增关键词或品牌后运行 `go test ./internal/filter/...` 验证不误伤现有源。

### 定时调度

`auto-update.yml` 每三天 UTC 0 点（北京时间早 8 点）自动执行一次，日期为 1/4/7/10/13/16/19/22/25/28，另支持 `workflow_dispatch` 手动触发。如需调整频率，修改 cron 即可（GitHub Actions cron 最小粒度为 1 小时）。

## 日常维护

1. **巡检**：每月查看一次 `dist/status.json`，核对失效/海外封锁源，更新 `config/sources.yaml`、`config/whitelist.yaml` 或索引站列表。
2. **源池更新**：人工源直接追加到 `sources.yaml`；自动发现源由 `discover` 模块每轮刷新至 `config/discovered.yaml`，失效源会在复验中自动淘汰。可将稳定发现源提升为人工源（复制到 `sources.yaml`）以获得最高信任级。
3. **发现通道**：GitHub 通道依赖 `GITHUB_TOKEN`（CI 中自动注入，本地需自行设置）；索引站通道按 `discover.yaml` 维护，失效的索引站会自动跳过。
4. **合规安全**：仓库公开时，切勿在配置或代码中硬编码个人隐私、付费账号 Token 或私有代理密码；`GITHUB_TOKEN` 在 CI 中通过 `github.token` 注入，无需写入仓库。

## 技术说明

- **TTFB 口径**：对全部源统一发 GET 请求，测量首字节时间（TTFB），读取前 4KB 触发完整响应；单源 5 秒熔断，100 协程并发。不再解析 m3u8、不下载分片、不做带宽测速。
- **评分**：`Score = 100 × (1 - min(TTFB, 5000)/5000)`，100ms 记为 98 分，5 秒及以上记 0 分。
- **订阅清洗与排序**：单一订阅版剔除探测失败/海外封锁源与成人色情源；按名称+key+api+ext+分类排除网盘/哔哩/推送/搜索/工具站及 DJ/听书/养生/儿童/儿歌等非点播源；白名单源置顶，TTFB 探测成功源按评分降序填充，爬虫站（未测速）只填剩余名额，总截取前 `top_n` 个。
- **订阅式源提取**：抓取订阅配置（兼容 `sites` 与 `urls` 两种格式，自动处理 GBK 编码与顶部 `//` 注释），提取内部站点时逐站屏蔽成人色情源并过滤成人子订阅地址，跨订阅合并去重，一层展开子订阅地址；订阅地址本身也做 TTFB 探测用于诊断（诊断统计口径为过滤后站点数）。
- **爬虫站标注**：type 3 站点服务端无法播放，统一标 `[未测速]`，排在实测源之后；spider 地址自动重写为本地托管 jar，探测结果纳入 `status.json` 诊断。

## 测试

```bash
go test ./...
go vet ./...
```
