# ServerAlive 系统架构设计文档（ARCHITECTURE）

| 文档属性 | 内容 |
| :--- | :--- |
| **项目名称** | ServerAlive |
| **关联需求文档** | [PRD.md](./PRD.md) |
| **架构版本** | v1.0 |
| **核心技术栈** | Go (无 CGO 纯原生编译) + Vue 3 + TypeScript + Vite + Tailwind CSS + Vue Flow + SQLite |

---

## 一、架构设计目标与核心原则

1. **零 CGO 纯原生跨平台编译（`CGO_ENABLED=0`）**
   - 服务端 SQLite 驱动选用纯 Go 实现的 `modernc.org/sqlite`，客户端硬件采集选用 `shirou/gopsutil/v4`。
   - 无需依赖复杂的 C 交叉编译工具链，即可在任意构建机上一键编译服务端（`linux/amd64`、`linux/arm64`）及全平台客户端（Linux / Windows / macOS / NAS 的 `amd64` 与 `arm64` 单文件二进制）。
2. **前后端单二进制内嵌交付（Single-Binary Embed）**
   - 利用 Go `embed.FS` 将前端构建产物（`web/dist`）以及内置品牌视觉资产（`image/logo.png`、`image/Background.jpg`、内置设备与服务图标库）直接打包进服务端可执行文件，Docker 镜像极度精简且开箱即用。
3. **双端口职责隔离架构**
   - **Web UI 与管理 API 端口（默认 `10100`）**：承载前端 SPA 页面、RESTful 管理接口以及面向浏览器的实时状态推送 WebSocket。
   - **客户端状态接收端口（默认 `10101`）**：专为跨平台 Agent 设计的轻量级上报通道，支持独立配置端口映射、防火墙策略或公网穿透。
4. **单目录状态收敛（Volume-Friendly）**
   - 数据库文件、上传的自定义背景图、上传的自定义图标全部收敛在单一数据目录（默认 `./data`，容器内 `/app/data`），备份与容器升级零心智负担。

---

## 二、系统总体拓扑与组件交互架构

```mermaid
flowchart TB
    subgraph Browser["浏览器端 (Vue 3 + TypeScript)"]
        Views["双视图渲染层\n(UniFi 白板拓扑视图 / Sun-Panel 分组卡片视图)"]
        Toolbar["悬浮可停靠工具栏\n(缩放/总览/Undo/Redo/锁定画布)"]
        Widgets["个性化组件层\n(多样式时钟 / 内外网切换 / 主题 & i18n)"]
        Pinia["状态与历史栈中心\n(Pinia Stores + Snapshot Undo/Redo)"]
        Views <--> Pinia
        Toolbar <--> Pinia
        Widgets <--> Pinia
    end

    subgraph ServerContainer["ServerAlive 服务端容器 (Go, amd64 / arm64)"]
        subgraph Port10100["UI 服务监听 (默认 :10100, 可自定义)"]
            EmbedUI["embed.FS 静态资源服务"]
            RestAPI["RESTful API + JWT 鉴权中间件"]
            BrowserWS["前端实时推送 WS (/api/v1/ws)"]
        end

        subgraph Port10101["状态接收监听 (默认 :10101, 可自定义)"]
            AgentEndpoint["Agent 接入网关 (/agent/v1/stream)\nToken 鉴权 / 心跳保活 / 指标解包"]
        end

        subgraph CoreEngine["核心业务引擎"]
            EventHub["实时事件总线 (Hub)\n状态变更与实时指标广播"]
            Prober["Web 服务存活检测调度器\n(默认 1h 周期 / 内外网策略 / 立即检测)"]
            HostTracker["主机在线跟踪器\n(内存实时指标缓存 + 离线红灯判定)"]
            Seeder["开箱预设种子引擎\n(默认家用网络拓扑模板)"]
        end

        subgraph Storage["持久化存储层 (/app/data)"]
            SQLite[("SQLite 数据库\n(serveralive.db)")]
            Uploads[("自定义静态资源目录\n(uploads/backgrounds & icons)")]
        end
    end

    subgraph Agents["跨平台客户端 Agent (Go 原生单文件, amd64 / arm64)"]
        Collector["硬件采集器 (gopsutil)\nCPU / 内存 / 实时网速与流量 / Uptime"]
    end

    subgraph TargetServices["已部署 Web UI 服务"]
        Apps["qBittorrent / Jellyfin / Komga / Portainer ..."]
    end

    Browser <-->|"HTTP REST & WebSocket (:10100)"| Port10100
    Collector -->|"WebSocket/TCP 长连接上报 (:10101)"| AgentEndpoint
    AgentEndpoint --> HostTracker
    HostTracker --> EventHub
    Prober -->|"HTTP/HTTPS 探测"| Apps
    Prober --> EventHub
    EventHub --> BrowserWS
    RestAPI <--> SQLite
    RestAPI <--> Uploads
    Prober <--> SQLite
    HostTracker <--> SQLite
    Seeder --> SQLite
```

---

## 三、工程目录结构设计（Monorepo）

```text
ServerAlive/
├── cmd/
│   ├── server/                  # 服务端主程序入口 (main.go)
│   └── agent/                   # 跨平台客户端 Agent 主程序入口 (main.go)
├── internal/
│   ├── config/                  # 环境变量 (SA_UI_PORT, SA_AGENT_PORT, SA_DATA_DIR) 与参数解析
│   ├── database/                # SQLite 连接池、WAL 模式配置与自动 Schema 迁移
│   ├── model/                   # 数据库实体与 DTO 定义
│   ├── auth/                    # Onboarding 状态检查、bcrypt 哈希、JWT 签发与私有模式拦截中间件
│   ├── hub/                     # 服务端内部 Pub/Sub 总线，向浏览器推送主机指标与服务红绿灯变更
│   ├── agentserver/             # 10101 端口监听器：处理客户端注册握手、指标流接收与离线超时检测
│   ├── prober/                  # Web 服务 HTTP/HTTPS 定时探测引擎（支持自定义间隔与并发控制）
│   ├── seed/                    # 首次启动预设数据（默认家用网络拓扑节点、UniFi 连线与默认分组）
│   └── api/                     # 10100 端口路由、控制器（Nodes/Edges/Groups/Settings/Assets/Agents）
├── pkg/
│   └── protocol/                # 服务端与客户端共享的数据包结构定义（Handshake, MetricReport, Ack）
├── agent/
│   ├── collector/               # 跨平台 CPU、内存、网卡速率差值计算、Uptime 采集模块
│   └── client/                  # 自动重连（指数退避）状态发送客户端
├── web/                         # 前端工程 (Vue 3 + TypeScript + Vite + Tailwind CSS)
│   ├── src/
│   │   ├── api/                 # Axios/Fetch 封装与实时 WebSocket 重连管理
│   │   ├── assets/              # 内置设备与常用自建服务 SVG 图标集
│   │   ├── components/
│   │   │   ├── canvas/          # 白板拓扑画布、UniFi 流光连线、节点卡片（含 ▼ 折叠抽屉）、右键菜单、可停靠工具栏
│   │   │   ├── card-view/       # 仿 Sun-Panel v1 经典分组卡片视图
│   │   │   ├── widgets/         # 多样式时钟组件、内外网一键切换器、视图切换器
│   │   │   └── settings/        # 系统设置弹窗（账户、分组、背景、图标、时钟、主题、多语言、客户端管理）
│   │   ├── composables/         # useCanvasHistory (Undo/Redo)、useDockableToolbar、useTheme
│   │   ├── i18n/                # 国际化语言包 (zh-CN.ts, zh-TW.ts, en-US.ts)
│   │   ├── stores/              # Pinia 状态仓库 (auth, topology, settings, runtimeMetrics)
│   │   └── views/               # SetupWizardView.vue, LoginView.vue, DashboardView.vue
├── image/                       # 内置默认品牌素材 (logo.png, Background.jpg)
├── scripts/
│   ├── install-agent.sh         # Linux / macOS / NAS 一键安装与 systemd/launchd 服务配置脚本
│   ├── install-agent.ps1        # Windows 一键安装与后台服务注册脚本
│   └── build-agents.ps1         # 跨平台多架构 Agent 批量交叉编译脚本
├── Dockerfile                   # 多阶段多架构构建文件 (linux/amd64, linux/arm64)
├── docker-compose.yml           # 标准生产部署编排文件
├── PRD.md                       # 产品需求文档
└── ARCHITECTURE.md              # 系统架构设计文档（本文档）
```

---

## 四、数据库模型设计（SQLite Schema）

数据库启用 `PRAGMA journal_mode=WAL;` 与外键约束，兼顾并发读写性能与数据一致性。

```mermaid
erDiagram
    GROUPS ||--o{ NODES : "包含"
    NODES ||--o{ EDGES : "source / target"

    SYS_SETTINGS {
        string key PK "配置键名"
        string value "配置值 (字符串或 JSON)"
        datetime updated_at "更新时间"
    }

    GROUPS {
        string id PK "UUID"
        string name "分组名称"
        string icon "分组图标"
        int sort_order "排序权重"
        datetime created_at "创建时间"
    }

    NODES {
        string id PK "UUID"
        string node_type "device | host | service | group_frame | note"
        string group_id FK "所属分组 ID (可空)"
        string name "节点显示名称"
        string icon "图标标识或资源路径"
        string remark "备注信息 (点击 ▼ 展开展示)"
        float pos_x "白板 X 坐标"
        float pos_y "白板 Y 坐标"
        float width "节点宽度 (分组框/便签适用)"
        float height "节点高度"
        int sort_order "卡片视图内排序"
        string lan_url "内网访问地址"
        string wan_url "外网访问地址"
        string open_method "_blank | _self"
        bool probe_enabled "是否启用服务端存活检测"
        string probe_target "lan | wan | both"
        int probe_interval_sec "检测周期秒数 (默认 3600)"
        bool skip_tls_verify "忽略自签名证书错误"
        string status "online | offline | unknown"
        int last_latency_ms "最近一次 HTTP 检测耗时(ms)"
        datetime last_check_at "最近一次检测/上报时间"
        string last_error "异常原因摘要"
        string agent_secret "主机节点专属通信密钥"
        string host_meta_json "系统版本/架构/CPU型号元数据"
        string extra_json "扩展样式配置"
    }

    EDGES {
        string id PK "UUID"
        string source_id FK "起点节点 ID"
        string target_id FK "终点节点 ID"
        string source_handle "起点锚点方向"
        string target_handle "终点锚点方向"
        string edge_type "unifi | smoothstep | straight"
        bool animated "是否启用动态流光"
        string label "连线备注标签 (如 2.5GbE / Wi-Fi)"
    }

    ASSETS {
        string id PK "UUID"
        string category "background | icon"
        string name "显示名称"
        string url_path "访问路径"
        string disk_path "磁盘相对路径"
        bool is_builtin "是否为内置资源"
        datetime created_at "上传时间"
    }
```

> **设计要点说明**：主机高频实时指标（每秒/每数秒变化的 CPU%、内存占用、上下行网速、Uptime）保存在**服务端内存缓存（`HostTracker`）**并通过 WebSocket 实时推送给前端，避免高频写盘损耗 NAS/宿主机硬盘寿命；仅在主机上下线状态翻转或元数据变更时更新 SQLite `nodes` 表。

---

## 五、关键子系统与核心机制设计

### 5.1 初始化向导（Onboarding）与完全私有鉴权流程

```mermaid
sequenceDiagram
    participant U as "用户浏览器"
    participant API as "服务端 (:10100)"
    participant DB as "SQLite"

    U->>API: GET /api/v1/bootstrap
    API->>DB: 读取 initialized & auth_enabled
    alt 首次启动 (initialized == false)
        API-->>U: 返回 { initialized: false, defaultLang, appName }
        U->>U: 渲染首次启动向导 (语言 / 应用名 / 账号密码二次验证 / 跳过)
        U->>API: POST /api/v1/onboarding/complete (设置密码 或 skipAuth=true)
        API->>DB: 保存设置 + 写入默认家用网络拓扑种子数据 (Seed)
        API-->>U: 返回成功 (若设密码则同时签发 JWT Token)
    else 已初始化且开启了密码保护 (auth_enabled == true)
        alt 未携带有效 JWT
            API-->>U: 返回 { initialized: true, authenticated: false }
            U->>U: 强制跳转至登录页 (完全私有模式)
            U->>API: POST /api/v1/auth/login
            API-->>U: 校验 bcrypt 密码通过，签发 JWT
        else 已携带有效 JWT
            API-->>U: 返回完整拓扑、分组与个性化设置
        end
    else 已初始化但跳过密码 (auth_enabled == false)
        API-->>U: 直接放行并返回完整数据，拥有编辑与设置权限
    end
```

### 5.2 `10101` 端口客户端（Agent）通信协议设计
1. **传输层选择**：采用基于 HTTP Upgrade 的轻量级 **WebSocket 长连接**（路径 `/agent/v1/ws`），兼具原生 TCP 的极低帧开销与良好的跨网/防火墙穿透能力。
2. **安全握手**：Agent 连接时在 Header（`X-Agent-Secret`）或首包 `Handshake` 报文中提交服务端分配的 `agent_secret` 及静态主机信息（主机名、OS、架构、CPU 型号、总内存）。服务端校验匹配后将该主机置为 `online`（绿灯）。
3. **指标采集与上报周期**：
   - Agent 默认每 `3 秒` 采集一次宿主机快照并发送 JSON 帧：
     ```json
     {
       "type": "metrics",
       "timestamp": 1796227200,
       "cpu_percent": 14.6,
       "mem_used_bytes": 6871947673,
       "mem_total_bytes": 17179869184,
       "mem_percent": 40.0,
       "net_rx_speed_bps": 1258291,
       "net_tx_speed_bps": 204800,
       "net_rx_total_bytes": 98273491823,
       "net_tx_total_bytes": 19283749182,
       "uptime_seconds": 1296000
     }
     ```
4. **断线重连与离线判定**：
   - Agent 内置指数退避自动重连（`1s -> 2s -> 5s -> 最大 15s`）；
   - 服务端 `HostTracker` 每 `5 秒` 巡检心跳，若某主机超过 `15 秒` 未收到心跳/指标帧或连接断开未重连，立即将其状态置为 `offline`（红灯）并通过 `EventHub` 实时推送给前端。

### 5.3 服务端 Web UI 存活检测调度器（Prober）
1. **独立计时调度**：每个开启 `probe_enabled` 的 Web 服务节点拥有独立的下次检测时间戳（默认间隔 `3600 秒` = 1 小时，支持节点级自定义覆盖，最小可设 `30 秒`）。
2. **检测策略执行**：
   - `probe_target = "lan"`（默认）：请求 `lan_url`（若为空则回退 `wan_url`）；
   - `probe_target = "wan"`：请求 `wan_url`；
   - `probe_target = "both"`：并发检测内外网两个地址，均可达时显示绿灯，否则标记异常详情。
3. **HTTP 客户端调优**：默认单次请求超时 `10 秒`，先尝试轻量请求（或 `GET` 并限制读取响应体前 `4KB` 以兼容不支持 `HEAD` 的自建 Web 服务如部分 NAS/媒体面板），状态码 `< 500`（含需认证的 `401`/`403` Web 登录门户）判定为**绿灯正常**，连接失败/超时/`5xx` 判定为**红灯异常**。

### 5.4 白板拓扑前端引擎与交互架构
1. **UniFi 风格视觉与默认拓扑模板**：
   - 自定义 SVG 连线组件 `UniFiEdge`：底层为细腻轨道线，上层叠加沿路径匀速流动的荧光脉冲虚线/光点；当目标节点为**红灯异常**时，连线自动切换为柔和告警红，直观定位故障链路。
   - **开箱默认拓扑种子（Seed）**：首次初始化自动生成层次清晰的家庭拓扑树：
     - 顶层：`光猫 (Optical Modem)`
     - 核心层：`主路由 (Main Router)`（连接自光猫）
     - 终端与服务层：从主路由扇出连接至 `台式电脑 (PC)`、`客厅电视 (Smart TV)`、`家用 NAS 服务器`，并从 `NAS` 引出 `Jellyfin`、`qBittorrent`、`Portainer` 示例服务卡片。
2. **节点精细化事件分发**：
   - **主体点击区**：触发 URL 跳转（读取全局 `networkMode`：`lan` 优先取 `lan_url`，`wan` 优先取 `wan_url`）。
   - **尾部倒三角折叠按钮 `▼`**：`@click.stop` 阻止冒泡，切换节点局部的 `expanded` 状态，平滑展开备注与详细运行指标。
   - **右键菜单（`@contextmenu.prevent`）**：呼出悬浮菜单「打开页面 / 编辑 / 删除」，点击「删除」唤起模态确认框二次确认。
3. **可拖动、左右吸附停靠工具栏 & Undo/Redo 历史栈**：
   - **停靠状态机**：工具栏拥有 `{ dock: 'left' | 'right' | 'floating', x, y }` 状态（持久化至 `localStorage` 与用户设置）。拖拽释放时若距离左边缘 `< 48px` 自动磁吸左停靠，距离右边缘 `< 48px` 自动磁吸右停靠。
   - **快照历史栈（`useCanvasHistory`）**：在节点拖拽结束（`onNodeDragStop`）、连线增删、节点增删时压入画布拓扑快照（最多保留 50 步），驱动工具栏的 **撤销（Undo）** 与 **重做（Redo）**，并在防抖 `500ms` 后同步持久化至服务端 API。
   - **画布锁定（Lock）**：一键锁定后禁用节点拖动、连线变更与框选删除，仅保留画布平移缩放、左键点击打开服务及 `▼` 折叠查看详情。

---

## 六、跨平台构建与容器化架构

### 6.1 Docker 多架构构建流水线（`linux/amd64` & `linux/arm64`）
采用三阶段 `Dockerfile` 配合 `docker buildx`：
1. **Stage 1 (`web-builder`)**：基于 `node:22-alpine` 构建前端 `web/dist`。
2. **Stage 2 (`server-builder`)**：基于 `--platform=$BUILDPLATFORM golang:1.23-alpine`，利用 Go 原生交叉编译环境变量 `GOOS=$TARGETOS GOARCH=$TARGETARCH CGO_ENABLED=0` 极速编译服务端二进制（避免 QEMU 模拟编译慢的问题）。
3. **Stage 3 (`runtime`)**：基于极简 `alpine:3.20`（仅安装 `ca-certificates` 与 `tzdata`），拷入单二进制文件，默认暴露 `10100` 与 `10101`，挂载点 `/app/data`。

### 6.2 客户端（Agent）全平台矩阵

| 目标操作系统 | 支持架构 | 产物形态 | 后台常驻方案 |
| :--- | :--- | :--- | :--- |
| **Linux / 各类 NAS** | `amd64`, `arm64` | `serveralive-agent-linux-*` | `install-agent.sh` 自动检测注册 `systemd` / `OpenRC` / `nohup` 自启服务 |
| **Windows** | `amd64`, `arm64` | `serveralive-agent-windows-*.exe` | `install-agent.ps1` 自动配置 Windows 服务或计划任务开机静默运行 |
| **macOS** | `amd64` (Intel), `arm64` (Apple Silicon) | `serveralive-agent-darwin-*` | `install-agent.sh` 自动配置 `launchd` (`plist`) 守护进程 |

---

## 七、分阶段工程实施路线图

| 阶段 | 阶段名称 | 核心交付物与里程碑验收标准 |
| :--- | :--- | :--- |
| **Phase 0** | **环境准备与工程脚手架** | 本地 Go & Node 工具链就绪；完成 Go 服务端 + Vue 3 前端工程骨架、内置资产（`logo.png`、`Background.jpg`）接入与前后端联调构建打通。 |
| **Phase 1** | **后端底座、初始化向导与私有认证** | 完成 SQLite 模型迁移、双端口配置、开箱预设家用拓扑种子数据、首次启动引导（语言/名称/二次密码校验/跳过）、完全私有登录鉴权、多语言（简/繁/英）与明暗多配色主题。 |
| **Phase 2** | **双视图主页、拓扑引擎与核心交互** | 完成 UniFi 风格白板拓扑画布、预设光猫/主路由/电视/PC/NAS 拓扑展示、节点左键跳转与 `▼` 折叠展开、右键菜单（含删除二次确认）、可拖动左右停靠工具栏（放大/缩小/重置/总览/撤销/重做/锁定画布）及经典分组卡片视图切换。 |
| **Phase 3** | **Web 服务探测与个性化设置中心** | 完成服务端定时存活检测（默认 1 小时、绿/红状态灯、内外网检测策略、立即检测）、内外网一键切换跳转，以及分组管理、时钟组件、背景图片管理、图标管理。 |
| **Phase 4** | **跨平台监控 Agent 与实时状态流** | 完成 `10101` 端口服务端接收器、跨平台 Go Agent（CPU/内存/网络/开机时间采集）、前端实时状态流刷新、主机管理界面及全平台一键安装脚本。 |
| **Phase 5** | **Docker 多架构打包与全流程验收** | 完成多架构 `Dockerfile`、`docker-compose.yml`、跨平台 Agent 编译脚本、GitHub Actions CI 配置、端到端集成测试与 `README.md` 部署手册。 |
