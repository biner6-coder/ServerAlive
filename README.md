# ServerAlive（测试版 v0.1.0-beta | Beta）

<p align="center">
  <img src="./image/logo.png" alt="ServerAlive Logo" width="96" />
</p>

<p align="center">
  <a href="https://antigravity.google">
    <img src="https://img.shields.io/badge/%E8%BE%85%E5%8A%A9%E5%BC%80%E5%8F%91-Google%20Antigravity-4285F4?style=for-the-badge&logo=google&logoColor=white" alt="本软件使用 Google Antigravity 辅助开发" />
  </a>
  <a href="https://antigravity.google">
    <img src="https://img.shields.io/badge/Built%20with-Google%20Antigravity-34A853?style=for-the-badge&logo=google&logoColor=white" alt="Built with Google Antigravity" />
  </a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Release-v0.1.0--beta%20(%E6%B5%8B%E8%AF%95%E7%89%88%20%2F%20Beta)-f59e0b?style=flat-square" alt="Version v0.1.0-beta" />
  <a href="https://hub.docker.com/r/biner6/serveralive">
    <img src="https://img.shields.io/badge/Docker%20Hub-biner6%2Fserveralive-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker Hub" />
  </a>
  <img src="https://img.shields.io/badge/Arch-linux%2Famd64%20%7C%20linux%2Farm64-0ea5e9?style=flat-square" alt="Multi-Arch Docker" />
  <img src="https://img.shields.io/badge/I18N-%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87%20%7C%20%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87%20%7C%20English-10b981?style=flat-square" alt="Languages" />
</p>

> [!IMPORTANT]
> **✨ 本软件使用 Google Antigravity 辅助开发。**
> **✨ This software was developed with the assistance of Google Antigravity.**

<p align="center">
  <strong>让每一台设备与自建服务一目了然，告别“浏览器书签吃灰”与“自建资产遗忘”</strong><br/>
  <em>Keep every homelab device and self-hosted service visible, alive, and within reach — say goodbye to forgotten browser bookmarks.</em>
</p>

<p align="center">
  <a href="https://biner6-coder.github.io/ServerAlive/">
    <img src="https://img.shields.io/badge/%F0%9F%9A%80%20%E5%9C%A8%E7%BA%BF%E4%BD%93%E9%AA%8C%20Live%20Demo-biner6--coder.github.io%2FServerAlive-10b981?style=for-the-badge" alt="Live Demo" />
  </a>
</p>

<p align="center">
  <a href="#中文说明">📖 中文说明</a> ·
  <a href="https://biner6-coder.github.io/ServerAlive/">🧪 在线体验 / Live Demo</a> ·
  <a href="#实机使用截图--live-screenshots">🖼️ 实机截图 / Screenshots</a> ·
  <a href="#english-documentation">🌐 English Documentation</a> ·
  <a href="https://github.com/biner6-coder/ServerAlive/releases/tag/v0.1.0-beta">📦 下载测试版 / Download Beta</a>
</p>

---

## 实机使用截图 / Live Screenshots

### 1. UniFi 风格白板网络拓扑视图（浅色科技蓝 + 节点 `▼` 详情展开）
*UniFi-Style Topology Whiteboard (Light Mode + Expanded Node Remarks & Status Drawer)*

![Topology Whiteboard Light Mode](./docs/screenshots/topology-light-zh.png)

### 2. 深色脉冲翠绿模式与英文界面
*Dark Mode (Pulse Emerald Brand Palette) & English Interface*

![Topology Whiteboard Dark Mode English](./docs/screenshots/topology-dark-en.png)

### 3. 经典分组卡片视图（参考 Sun-Panel 风格）
*Classic Grouped Card Navigation View (Inspired by Sun-Panel)*

![Classic Group Cards View](./docs/screenshots/group-cards-zh.png)

### 4. 系统设置中心（多语言、明暗模式与多套配色主题）
*System Settings Center (Multi-Language, Light/Dark Mode & Accent Palettes)*

![System Settings Center](./docs/screenshots/settings-center-zh.png)

---

<a id="中文说明"></a>

## 中文说明

> [!WARNING]
> **Beta 测试版提示**：当前版本为公开测试版 **`v0.1.0-beta`（Beta）**。Web 白板拓扑面板、分组卡片视图与 Web 服务存活巡检已完整可用；跨平台主机监控客户端（Agent）接收端口 `10101` 当前为预留状态，欢迎体验并在 [Issues](https://github.com/biner6-coder/ServerAlive/issues) 提交反馈！

### 解决的核心痛点
1. **搭好的服务放进浏览器书签后吃灰忘用**：通过直观的可视化网络拓扑与分组导航主页替代传统书签夹，成为日常高频入口。
2. **装过的服务太多容易遗忘**：一张白板拓扑清晰呈现家里/机房有哪些硬件设备、跑了哪些 Web 服务、各自端口与实时在线状态。

### 核心功能特性
- **双视图无缝切换**：
  - **白板网络拓扑视图（默认）**：融合 draw.io 与 Obsidian 白板的自由编排体验及 UniFi 动态流光连线；首次进入自带**预设家用网络拓扑模板**（`光猫 ➔ 主路由 ➔ 客厅电视 / 主力电脑 / 家用 NAS ➔ Jellyfin / qBittorrent / Portainer`），支持分组区域框与备注便签。
  - **经典分组卡片视图**：顶部一键切换清爽分组导航卡片（参考 Sun-Panel v1）。
- **可拖动、可左右停靠的工具栏**：按住手柄可自由拖动，靠近屏幕左/右边缘自动磁吸停靠；支持 **放大、缩小、重置缩放（100%）、总览全局、撤销（Undo）、重做（Redo）、锁定/解锁画布**。
- **Web UI 服务存活巡检与内外网双地址**：
  - 服务端直接发起 HTTP/HTTPS 可连接请求检测（**默认每 1 小时一次**，支持按服务自定义间隔或手动立即检测）；
  - **绿灯**代表服务正常在线，**红灯**代表异常或已关闭；
  - 支持同时配置内网 URL 与公网 URL，顶栏一键切换「内网 / 外网」跳转模式。
- **精细鼠标左/右键交互**：
  - **左键点击节点主体**：直接打开对应 Web 服务页面；
  - **左键点击尾端倒三角 `▼`**：原位展开备注信息与详细检测状态；
  - **右键点击节点**：弹出「打开页面 / 编辑 / 删除」菜单，删除操作带二次确认弹窗防误删。
- **首次引导与个性化中心**：首次开启支持设置自定义名称、语言、管理员账号与两次密码确认（也可跳过免密直进，设置密码后启用完全私有登录模式）；内置时钟组件（开关/时区/4 种样式/5 个位置）、分组管理、纯色与自定义壁纸背景（含毛玻璃模糊与暗化遮罩调节）、图标库与 Favicon 自动抓取、明暗模式与 5 套配色主题、简/繁/英三语实时切换。
- **原生双架构支持**：同时提供 **`linux/amd64`（x86_64）** 与 **`linux/arm64`（ARM64）** Docker 镜像。

### 快速部署（Docker 测试版 `v0.1.0-beta`）

#### 方式一：直接从 Docker Hub 拉取启动（推荐，自动识别 `amd64` / `arm64`）

```bash
docker pull biner6/serveralive:v0.1.0-beta
```

创建 `docker-compose.yml` 并一键启动：
```yaml
services:
  serveralive:
    image: biner6/serveralive:v0.1.0-beta # 也可使用 biner6/serveralive:beta
    container_name: serveralive
    restart: unless-stopped
    ports:
      - "10100:10100" # Web UI 访问端口（默认 10100，可自定义）
      - "10101:10101" # 状态接收端口（默认 10101，预留可自定义）
    environment:
      - TZ=Asia/Shanghai
      - SA_UI_PORT=10100
      - SA_AGENT_PORT=10101
    volumes:
      - ./data:/app/data
```

```bash
docker compose up -d
```
启动后浏览器访问：`http://<宿主机IP>:10100`

#### 方式二：自定义端口启动示例（如改为 `8088` 与 `8089`）
```bash
docker run -d \
  --name serveralive \
  --restart unless-stopped \
  -e TZ=Asia/Shanghai \
  -e SA_UI_PORT=8088 \
  -e SA_AGENT_PORT=8089 \
  -p 8088:8088 \
  -p 8089:8089 \
  -v $(pwd)/data:/app/data \
  biner6/serveralive:v0.1.0-beta
```

#### 方式三：离线 / NAS 导入 `.tar` 镜像包
若网络环境拉取 Docker Hub 较慢，也可前往 **[GitHub Releases (v0.1.0-beta)](https://github.com/biner6-coder/ServerAlive/releases/tag/v0.1.0-beta)** 下载离线镜像包：
- **x86_64 架构**：`serveralive-v0.1.0-beta-linux-amd64.tar`
- **ARM64 架构**：`serveralive-v0.1.0-beta-linux-arm64.tar`

```bash
docker load -i serveralive-v0.1.0-beta-linux-amd64.tar
```

### 环境变量表

| 变量名 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `SA_UI_PORT` | `10100` | Web UI 页面与管理接口监听端口 |
| `SA_AGENT_PORT` | `10101` | 客户端状态信息接收端口（预留） |
| `SA_DATA_DIR` | `/app/data` | SQLite 数据库、自定义背景图与图标持久化目录 |
| `SA_JWT_SECRET` | 自动生成并持久化 | 可选固定 JWT 签名密钥 |
| `TZ` | `Asia/Shanghai` | 容器默认时区 |

---

<a id="english-documentation"></a>

## English Documentation

> [!WARNING]
> **Beta Pre-release Notice**: This is **Beta `v0.1.0-beta`**. The interactive topology canvas, grouped card dashboard, and Web UI reachability prober are ready for daily testing; the cross-platform host monitoring Agent (receiver port `10101`) is currently reserved for upcoming releases. Feedback and [Issues](https://github.com/biner6-coder/ServerAlive/issues) are warmly welcome!

### Problems Solved
1. **Forgotten Bookmarks**: Self-hosted web apps often get buried inside browser bookmark folders and forgotten. ServerAlive turns your homelab into a visual, interactive startpage.
2. **Forgotten Services Inventory**: Keep a clear topology map of every router, NAS, host, and container Web UI you have deployed, along with ports, remarks, and live health indicators.

### Key Features
- **Dual-View Homepage**:
  - **UniFi-Style Topology Whiteboard (Default)**: Combines draw.io & Obsidian Canvas freeform layout with animated UniFi topology links. Ships with a ready-made **Starter Home Network Topology** (`Optical Modem ➔ Main Router ➔ Smart TV / Desktop PC / Home NAS ➔ Jellyfin / qBittorrent / Portainer`), plus group frames and sticky notes.
  - **Classic Group Cards View**: One-click switch to a clean grouped navigation panel inspired by Sun-Panel v1.
- **Draggable & Left/Right Dockable Toolbar**: Drag freely or snap to the left/right screen edges; includes **Zoom In, Zoom Out, Reset Zoom (100%), Fit View, Undo, Redo, and Lock/Unlock Canvas**.
- **Web UI Reachability Probing & LAN/WAN Switcher**:
  - Direct server-side HTTP/HTTPS health checks (**default every 1 hour**, customizable per service or triggered manually);
  - **Green dot** = online & reachable, **Red dot** = unreachable or offline;
  - Configure both LAN URL and WAN URL per service and switch globally with one click.
- **Refined Mouse Interactions**:
  - **Left-click node body**: Open the target Web UI;
  - **Left-click trailing `▼` chevron**: Expand remarks, latency, and health details inline;
  - **Right-click node**: Context menu (`Open Page`, `Edit`, `Delete` with secondary confirmation modal).
- **Onboarding & Personalization**: First-run setup wizard (language, custom app name, optional admin credentials with double-password check, or skip for open mode; setting a password enforces full Private Mode); customizable clock widget (4 styles, 5 positions, timezone), group manager, solid/wallpaper background manager with blur & overlay sliders, custom icon uploader & favicon fetcher, Light/Dark/System mode with 5 color palettes, and Simplified Chinese / Traditional Chinese / English i18n.
- **Multi-Architecture Docker Support**: Native **`linux/amd64` (x86_64)** and **`linux/arm64` (ARM64)** container images.

### Quick Start (`v0.1.0-beta`)

#### 1. Pull Multi-Arch Image from Docker Hub (`linux/amd64` & `linux/arm64`)
```bash
docker pull biner6/serveralive:v0.1.0-beta
```

Start with Docker Compose:
```yaml
services:
  serveralive:
    image: biner6/serveralive:v0.1.0-beta # or biner6/serveralive:beta
    container_name: serveralive
    restart: unless-stopped
    ports:
      - "10100:10100" # Web UI port (customizable)
      - "10101:10101" # Agent status receiver port (customizable, reserved)
    environment:
      - TZ=Asia/Shanghai
      - SA_UI_PORT=10100
      - SA_AGENT_PORT=10101
    volumes:
      - ./data:/app/data
```

```bash
docker compose up -d
```
Then open `http://<host-ip>:10100` in your browser.

#### 2. Offline Tarball Import (Optional)
Offline archives (`serveralive-v0.1.0-beta-linux-amd64.tar` & `serveralive-v0.1.0-beta-linux-arm64.tar`) are also available on **[GitHub Releases (v0.1.0-beta)](https://github.com/biner6-coder/ServerAlive/releases/tag/v0.1.0-beta)** via `docker load -i`.

### Environment Variables

| Variable | Default | Description |
| :--- | :--- | :--- |
| `SA_UI_PORT` | `10100` | Web UI and REST/WebSocket listen port |
| `SA_AGENT_PORT` | `10101` | Agent status receiver port (reserved) |
| `SA_DATA_DIR` | `/app/data` | Persistent directory for SQLite DB, uploaded wallpapers & custom icons |
| `SA_JWT_SECRET` | Auto-generated | Optional fixed secret for signing JWT sessions |
| `TZ` | `Asia/Shanghai` | Container default timezone |

---

## Project Documents / 项目文档

- [PRD.md](./PRD.md) — 产品需求文档 / Product Requirements Document
- [ARCHITECTURE.md](./ARCHITECTURE.md) — 系统架构设计文档 / System Architecture Design
