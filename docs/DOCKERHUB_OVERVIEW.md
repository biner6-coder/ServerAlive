# ServerAlive（测试版 v0.1.0-beta | Beta）

![辅助开发 - Google Antigravity](https://img.shields.io/badge/%E8%BE%85%E5%8A%A9%E5%BC%80%E5%8F%91-Google%20Antigravity-4285F4?style=for-the-badge&logo=google&logoColor=white) ![Built with Google Antigravity](https://img.shields.io/badge/Built%20with-Google%20Antigravity-34A853?style=for-the-badge&logo=google&logoColor=white)

![Version](https://img.shields.io/badge/Release-v0.1.0--beta%20(%E6%B5%8B%E8%AF%95%E7%89%88%20%2F%20Beta)-f59e0b?style=flat-square) ![Arch](https://img.shields.io/badge/Arch-linux%2Famd64%20%7C%20linux%2Farm64-0ea5e9?style=flat-square&logo=docker&logoColor=white) ![I18N](https://img.shields.io/badge/I18N-%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87%20%7C%20%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87%20%7C%20English-10b981?style=flat-square)

> **✨ 本软件使用 Google Antigravity 辅助开发。**
> **✨ This software was developed with the assistance of Google Antigravity.**

- **GitHub 开源仓库 / GitHub Repository**: https://github.com/biner6-coder/ServerAlive
- **当前阶段 / Current Stage**: **公开测试版 `v0.1.0-beta` (Public Beta)**

---

## 实机使用截图 / Live Screenshots

### 1. UniFi 风格白板网络拓扑视图（浅色科技蓝 + 节点 `▼` 详情展开）
*UniFi-Style Topology Whiteboard (Light Mode + Expanded Node Remarks & Status Drawer)*

![Topology Whiteboard Light Mode](https://raw.githubusercontent.com/biner6-coder/ServerAlive/main/docs/screenshots/topology-light-zh.png)

### 2. 深色脉冲翠绿模式与英文界面
*Dark Mode (Pulse Emerald Brand Palette) & English Interface*

![Topology Whiteboard Dark Mode English](https://raw.githubusercontent.com/biner6-coder/ServerAlive/main/docs/screenshots/topology-dark-en.png)

### 3. 经典分组卡片视图（参考 Sun-Panel 风格）
*Classic Grouped Card Navigation View (Inspired by Sun-Panel)*

![Classic Group Cards View](https://raw.githubusercontent.com/biner6-coder/ServerAlive/main/docs/screenshots/group-cards-zh.png)

### 4. 系统设置中心（多语言、明暗模式与多套配色主题）
*System Settings Center (Multi-Language, Light/Dark Mode & Accent Palettes)*

![System Settings Center](https://raw.githubusercontent.com/biner6-coder/ServerAlive/main/docs/screenshots/settings-center-zh.png)

---

## 中文说明

> **Beta 测试版提示**：当前镜像标签为 `v0.1.0-beta` / `beta`。Web 白板拓扑面板、分组卡片视图与 Web 服务存活巡检已完整可用；跨平台主机监控客户端（Agent）接收端口 `10101` 当前为预留状态，欢迎体验并在 [GitHub Issues](https://github.com/biner6-coder/ServerAlive/issues) 提交反馈！

### 核心特性
- **双视图主页设计**：默认提供融合 draw.io / Obsidian 白板与 UniFi 动态流光连线的**网络拓扑白板**（首次进入自带 `光猫 ➔ 主路由 ➔ 客厅电视 / 主力电脑 / 家用 NAS ➔ Jellyfin / qBittorrent / Portainer` 预设家用拓扑模板），顶部可一键切换为清爽的**经典分组卡片视图**。
- **可拖动、可左右停靠工具栏**：支持放大、缩小、重置缩放（100%）、总览全局、撤销（Undo）、重做（Redo）、锁定/解锁画布。
- **Web UI 服务存活巡检与内外网双地址**：服务端定时直连检测（默认每 1 小时一次，绿灯正常 / 红灯异常），支持内外网双地址一键切换打开。
- **精细节点交互**：左键点击主体打开网页，左键点击尾端 `▼` 展开备注与检测耗时，右键呼出「打开页面 / 编辑 / 二次确认删除」菜单。
- **初始化引导与个性化设置**：首次进入可自定义名称、语言、账号密码（或跳过免密直进，设置密码后启用完全私有保护）；内置时钟组件、分组管理、背景图与毛玻璃调节、自定义图标库、明暗模式与 5 套主题配色、简/繁/英三语切换。
- **原生多架构镜像**：自动适配 **`linux/amd64`（x86_64）** 与 **`linux/arm64`（ARM64）**。

### 快速部署（Docker Compose）

```yaml
services:
  serveralive:
    image: biner6/serveralive:v0.1.0-beta # 或 biner6/serveralive:beta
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

### Docker CLI 一键启动（自定义端口示例）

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

---

## English Documentation

> **Beta Pre-release Notice**: Current tags are `v0.1.0-beta` and `beta`. The interactive topology canvas, grouped card dashboard, and Web UI reachability prober are ready for daily testing; host monitoring Agent receiver port `10101` is reserved for upcoming releases.

### Key Features
- **Dual-View Homepage**: **UniFi-Style Topology Whiteboard** (with starter home network template, group frames & sticky notes) + 1-click switch to **Classic Group Cards View** (Sun-Panel style).
- **Draggable & Dockable Toolbar**: Snap left/right or float; includes Zoom In/Out, Reset Zoom (100%), Fit View, Undo, Redo, and Lock/Unlock Canvas.
- **Web UI Reachability Probing & LAN/WAN Switch**: Periodic HTTP/HTTPS health checks (default every 1h; Green = online, Red = unreachable) + global 1-click LAN/WAN URL toggle.
- **Rich Personalization & i18n**: First-run setup wizard (optional Private Mode credentials or skip), clock widget (4 styles, 5 positions), wallpaper blur & solid colors, custom icons & favicon fetcher, Light/Dark mode with 5 accent palettes, and `zh-CN` / `zh-TW` / `en-US`.
- **Multi-Arch Manifest**: Supports both `linux/amd64` and `linux/arm64` automatically.

### Environment Variables / 环境变量

| Variable / 变量名 | Default / 默认值 | Description / 说明 |
| :--- | :--- | :--- |
| `SA_UI_PORT` | `10100` | Web UI & REST/WebSocket port / Web 界面端口 |
| `SA_AGENT_PORT` | `10101` | Agent receiver port (reserved) / 状态接收端口（预留） |
| `SA_DATA_DIR` | `/app/data` | Persistent SQLite & uploads directory / 数据持久化目录 |
| `TZ` | `Asia/Shanghai` | Container timezone / 容器时区 |
