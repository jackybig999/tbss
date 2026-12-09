# 铁板神数系统项目规则

继承：GLOBAL_ENGINEERING_RULES.md（v1.2.4）
language: go

## 职责

单体 Go HTTP 服务，提供铁板神数排盘、考刻、条文检索、用户与管理功能。

## 版本来源

版本唯一来源为 Git tag，格式 `vMAJOR.MINOR.PATCH`。`cmd/server/main.go` 中显示的版本仅为展示常量，不能作为发布版本依据；发布构建须从 tag 注入版本信息并与 tag 一致。

## 业务专有规则

- 四柱、起卦、元堂、天旋地转、附录P加则、张椿来大运、坤集、十四表流年及皇极易数为不同推演阶段；皇极太玄配数与铁板八卦加则号必须保持隔离。
- 核心算理与数据表属于业务真值。没有明确的命例或权威口径依据，不改 `internal/engine/` 中配数、口诀、常数和映射表。
- `storage.SelfCheckP4()` 的 5838 自检与 `Test13ClassicCases` 是现有算理门禁。改动算理前须先建立可运行基线，改动后须通过 `go test -v ./cmd/server` 的经典命例回归。
- `mingli.md` 是命例说明资料；`backtest_test.go` 是可执行回归依据。规则文档、数据库规则、CSV 与代码不一致时，先记录差异，不自行推断哪一份为真值。
- 前端是原生 HTML/CSS/JavaScript，经 Go `embed` 提供；不得引入运行时前端框架或 Python 脚本。

## 当前架构与迁移约束

- 模块名为 `tbgo`。服务入口位于 `cmd/server/`，非对外 Go 包位于 `internal/api/`、`internal/engine/`、`internal/storage/`；嵌入式前端资源位于 `cmd/server/public/`。目录迁移须保持 HTTP 路由、JSON 字段、命理输出与数据库格式兼容。
- 当前使用两个 SQLite 文件：`database/mldata.db` 为规则与条文数据，`database/userdata.db` 为账号及业务记录。前者逻辑上只读，后者承载写入；运行时连接权限和 schema 迁移尚待核验。
- 十四表 CSV 位于 `database/liunian_14biao/`。迁移不得改动数据内容、编码或既有哈希基线。

## 分层与模块边界（有守卫测试的条款）

- **依赖方向**：`cmd/server` → `internal/api` → `internal/engine` → (`internal/pillars`、`internal/storage`)，只许向右依赖，禁止反向和跨层引用（`storage` 与 `pillars` 不依赖任何项目内包；`pillars` 只依赖第三方历法库 lunar-go；`engine` 只依赖 `storage` 的规则/条文缓存与 `pillars`）。守卫：`cmd/server/architecture_test.go` 的 `TestPackageDependencyDirection`。
- **四柱模块独立，出生时间只有一个入口**：“钟表出生时间 + 出生地 → 最终四柱”由 `internal/pillars` 单独承担（校验、出生地、真太阳时、23 时进位、节气与立春比对、四柱、农历、冬夏半年、大运），入口是 `pillars.Compute`，产出 `pillars.Chart`（含按立春换年的立春干支年数 `LiChunYear`）；铁板神数（`engine`）只吃 `Chart`（`engine.CalculateFromChart`），不自己取年份、不碰时间换算。`api` 只经 `internal/api/birth.go` 的 `BirthInput.Resolve`（转交 `pillars.Compute`）进入，排盘、皇极、坤集考刻等所有按出生时间排盘的接口都必须经它，`api` 其他文件不得直接调用 `engine.CalculateFull / CalculateFullAt / ListDaYun` 与 `pillars.Compute / ChartAt / ComputeSolarTime / NoCorrection / GetSiZhu / GetSiZhuAt / ListDaYunAt`。守卫：`TestBirthTimeHasSingleEntry`。`engine` 里的 `SiZhu / Pillar / BirthMoment` 是 `pillars` 同名类型的别名，只为命例回测等调用点沿用旧名。
- **四柱的两套时间与立春年**（口径见 `docs/TRUE_SOLAR_TIME.md`）：年柱、月柱及大运按出生的绝对时刻（北京时间）与节气交接时刻比对，必须用 lunar-go 的 `…Exact`（精确到秒）版本；日柱、时柱及起卦、元堂等后续排盘用真太阳时，真太阳时 ≥ 23:00 算第二天子时。**凡是“年”的取数口径（元运三元分界、六亲起卦与亲卦出刻的元运、流年基年）一律用立春干支年数 `Chart.LiChunYear`——立春之前算前一年，不得用真太阳时或钟表的公历年**；岁数一律虚岁（出生所在的立春年为 1 岁，岁 a 的流年 = 立春年 + a − 1，大运各步岁数同一锚点，见 `Chart.DaYun`）；系统不考虑夏令时，所填钟表时间一律当作标准时间（界面提示使用者自己减 1 小时）；农历月日、十四表、1968 命例标注等不依赖年份口径的地方不在此列。
- **数据访问**：新增代码中 HTTP 处理函数不得直接写 SQL，须经 `internal/storage` 的数据访问函数（查不到统一返回 `storage.ErrNotFound`，数据库错误不得丢弃）。账号表已迁入 `storage/accounts.go`；测算记录与考刻记录的读写已迁入 `storage/records.go`，后台统计、用户与管理员管理已迁入 `storage/stats.go`、`storage/accounts.go`，后台规则库与考刻列表已迁入 `storage/rulebrowse.go`。**例外**：超级管理员的“数据库浏览器”（`admin.go` 的库浏览/编辑接口）与“SQL 控制台”（`admin_sql.go`）本身就是对任意表的通用操作，允许在 handler 内直接访问数据库，但必须保持既有守卫（表名白名单、标识符校验、只读连接、行数与超时封顶、仅限超管并回库复核）；是否改为经 storage 封装，另行决定。
- **路由**：按模块文件注册（`routes_calc / routes_reference / routes_auth / routes_admin`，静态资源在 `static.go`）；`router.go` 只做中间件装配与模块挂载。守卫：`TestRouteSnapshot` 固化每条路由与“未登录是否被拦”，`TestRouteGateSnapshot`（`testdata/route_gates.golden`）固化“普通管理员访问每条管理路由是 403 还是放行”和“是否挂测算限流”；有意改路由须 `UPDATE_GOLDEN=1` 重新生成快照并在提交里说明原因（L0 §4.1，契约不顺手改）。
- **令牌与密码指纹**：令牌携带签发时密码哈希的指纹（`PwFp`）；`AuthMiddleware` 每次请求、续期接口都回库比对（`checkTokenPasswordFingerprint`），缺指纹或对不上（改过密码）一律 401，账号被删同样 401——改密后旧令牌立即失效。测试里造令牌必须用库里账号的真实 id 与密码哈希签发。守卫：`TestAuthMiddlewareChecksPasswordFingerprintEveryRequest`。
- **登录类限流**：登录、注册、改密按来源 IP 限流（`AuthRateLimit`，默认每 IP 每分钟 10 次，共用额度），超额 429 + `Retry-After`；与测算限流一样取 `RemoteAddr`，放在反向代理后时需让代理透传真实来源（否则所有人共用一个额度）。守卫：`TestAuthEndpointsRateLimitedPerIP`、`TestRouteGateSnapshot`。
- **前端共享代码**：用户页、后台、考刻页共用的逻辑只放 `cmd/server/public/js/`（`common.js` 工具、`session.js` 会话与改密、`birth.js` 出生地与真太阳时卡片），页面通过 `SESSION_CONFIG / BIRTH_CONFIG` 配置，不得再复制一份；`.js` 与 `.html` 一样不被浏览器长期缓存。守卫：`TestSharedScriptsReferencedAndNotDuplicated`、`TestFrontendFreeTextIsEscaped`。后台页面专用逻辑在 `js/admin-core.js`、`admin-verify.js`、`admin-panel.js`、`admin-db.js`（按此顺序加载，不是共享脚本，不得与共享函数重名）；`admin.html` 不再放内联业务脚本，新增后台逻辑写进对应文件，并加进上述两个守卫的文件清单。
- **响应结构**：`/api/calculate`、`/api/calculation/result`、`/api/calculation/full` 的响应已改为有类型结构体（`internal/api/calc_response.go`），对外键集合由 `testdata/calc_response.golden` 键路径快照守住；新增或改动大响应（键数多、嵌套深）须用有类型结构体，并先固化键路径快照。其余键数少的小响应暂用 `gin.H`。

## 剖面参数与服务运行约定

- **SQLite（L0 §6.10）**：用户库配置 WAL、`busy_timeout=5000ms`、`synchronous=NORMAL`、每连接 `foreign_keys=ON`；用户库连接池上限为 1 个打开连接、1 个空闲连接，以串行化读写。规则库连接池上限为 10 个打开连接、5 个空闲连接，DSN 配置 `busy_timeout=5000ms` 与每连接 `foreign_keys=ON`。
- **入站请求（L0 §7.3、§7.5）**：请求体上限默认 64 KiB，可由 `REQUEST_BODY_LIMIT_BYTES` 配置；测算接口默认每个来源 IP 每 60 秒 30 次（出生地表、农历/闰月提示等历法辅助查询单独计数，默认每 60 秒 120 次，不占测算额度），可用 `CALCULATION_RATE_LIMIT` 与 `CALCULATION_RATE_WINDOW_SECONDS` 配置。超限返回 413 或 429，限流响应含 `Retry-After`。限流状态表最多保留 4096 个来源地址；超出时淘汰最久未访问项。限流依据 TCP 对端地址；反向代理部署时同一代理出口会共享配额，需在可信网络边界处理客户端分流。跨域默认不授权任何 Origin，可用逗号分隔的 `CORS_ALLOWED_ORIGINS` 设置精确来源白名单；不发送 `Access-Control-Allow-Credentials`。当前接口使用 Bearer JWT；`JWT_SECRET` 必须经环境注入且不少于 32 字节；仅在尚无 `superadmin` 时要求 `ADMIN_INITIAL_PASSWORD`。不使用 Cookie 会话，因此 Cookie 属性不适用。
- **服务关闭（L0 §8.6）**：接受 SIGINT/SIGTERM；HTTP 排空上限当前为 5 秒，配置位置为 `cmd/server/main.go`。HTTP Server 读头/读/写/空闲超时分别为 10/30/60/120 秒，按服务端请求体与计算接口的保守初始估值设置，尚未以生产负载测量校准；最大请求头为 1 MiB。
- **服务资源预算（L0 §9.1）**：目标部署资源、CPU/内存预算与压测基线尚未确定；任何吞吐量和压缩率数字在获得可复现实测前均不作为承诺。部署前须记录基准负载和资源曲线。
- **后台任务（L0 §9.2）**：API 异步后台任务并发上限为 64，每项最多运行 5 秒；HTTP 停止接收并排空请求后，进程最多等待 5 秒让任务结束，超时则记录错误并继续退出。
- **超时（L0 §8.1）**：当前没有已核实的出站网络调用；SQLite 操作应使用请求上下文并设置有限等待。未来增加外部调用时，先在此列明超时值及测量或估算依据。
- **回滚（L0 §15.5）**：发布回滚阈值尚未定义。至少应以经典命例回归失败、服务健康检查失败、关键错误率或数据完整性异常作为停止发布信号，并在首次部署前明确数值与回退步骤。
- **值班（L0 §17.2）**：当前无值班安排；服务仅可按有人主动维护的单实例部署运行，不视为有 24×7 响应能力。
- **前端（L0 §5.5）**：当前无构建时公开环境变量注入机制；新增配置须显式列出公开变量白名单，服务端密钥不得嵌入页面。
- **个人信息（L0 §6.5、§6.11）**：系统处理账号、联系方式、生辰与测算记录，剖面声明 `pii: true`。账号删除请求目标时限为 30 日内完成主库删除；游客记录默认保留 90 日，注册用户记录默认保留至用户删除或账号删除流程完成。现有自动过期清理与完整删除审计尚未核实；不得将当前实现描述为已满足保留政策。备份介质过期后不得恢复已到期删除的数据。

## 已有测试与验证门禁

- 核心业务包：`internal/engine`、`internal/storage`；端到端/HTTP 回测位于 `cmd/server/backtest_test.go`。
- 经典命例必须由 `Test13ClassicCases` 全部通过；其他门禁覆盖附录P 5838、皇极核心、张椿来与十四表流年。
- 常规验证命令：`go test -v ./cmd/server`、`go test ./...`、`go test -race ./...`、`go vet ./...`。因依赖缓存、工具链或环境导致未执行时，报告中必须注明阻塞原因和退出码，不得写成通过。
- 当前 Go 模块声明 `go 1.27.1`；正式构建应使用受支持的 Go 工具链，并在 CI 中记录实际版本。

## 对 L0 的收紧项

- 任何核心算理改动均须附对应的命例依据，并通过完整经典命例回归；不得通过降低断言或跳过用例来放行。
- 数据库、CSV 与规则文档迁移须保持原始数据可校验；涉及 schema 的改变须按 L0 §6.3 提供版本化迁移及回滚路径。
