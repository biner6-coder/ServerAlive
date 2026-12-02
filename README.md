# ServerAlive（测试版 v0.1.0-beta）

<p align="center">
  <img src="./image/logo.png" alt="ServerAlive Logo" width="96" />
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Release-v0.1.0--beta%20(%E6%B5%8B%E8%AF%95%E7%89%88)-f59e0b?style=flat-square" alt="Beta Version" />
  <img src="https://img.shields.io/badge/Stage-Beta-orange?style=flat-square" alt="Beta Stage" />
  <img src="https://img.shields.io/badge/Docker-amd64%20%7C%20arm64-0ea5e9?style=flat-square" alt="Multi-Arch" />
</p>

<p align="center">
  <strong>让每一台设备与自建服务一目了然，告别“浏览器书签吃灰”与“自建资产遗忘”</strong>
</p>

> [!WARNING]
> **Beta 测试版说明**：当前版本为 **测试版 `v0.1.0-beta`（Beta）**。Web 拓扑面板、分组卡片视图与 Web 服务存活巡检已可用，跨平台主机监控客户端（Agent）当前为预留状态，功能仍在持续迭代优化中，欢迎试用并在 Issues 反馈建议！

---

## 核心特性

- **双视图主页设计**：
  - **UniFi 风格白板网络拓扑视图（默认）**：融合 draw.io 与 Obsidian 白板的自由拖拽连线体验，开箱自带**预设家用网络拓扑模板**（`光猫 ➔ 主路由 ➔ 客厅电视 / 主力电脑 / 家用 NAS ➔ Jellyfin / qBittorrent / Portainer`），支持分组区域框与备注便签。
  - **经典分组卡片视图（参考 Sun-Panel v1）**：顶部一键切换清爽分组导航卡片。
- **可拖动、可左右停靠的画布工具栏**：支持自由拖动与左/右边缘磁吸停靠，内置 **放大、缩小、重置缩放（100%）、总览全局、撤销（Undo）、重做（Redo）、锁定/解锁画布**。
- **Web UI 服务存活监控与内外网切换**：
  - 服务端直接发起 HTTP/HTTPS 可达性巡检（**默认每 1 小时一次**，可按服务自定义频率或手动立即检测）；
  - **绿灯**代表正常在线，**红灯**代表异常或已关闭；
  - 支持填写内网与公网双地址，首页顶栏一键切换「内网 / 外网」打开模式。
- **精细节点交互**：
  - **左键点击主体**：直接跳转打开服务网页；
  - **左键点击尾端倒三角 `▼`**：原位展开备注说明与详细检测状态；
  - **右键点击节点**：呼出「打开页面 / 编辑 / 删除」菜单，删除操作带二次确认防误删。
- **初始化引导与完全私有安全模式**：首次进入可自定义应用名称、界面语言、管理员用户名及密码（二次确认校验），或跳过不设密码；一旦设置密码则启用完全私有登录保护。
- **丰富个性化设置**：多功能时钟组件（开关/时区/4 种样式/5 个位置）、分组管理、纯色/自定义背景图片上传与毛玻璃调节、自定义图标库与 Favicon 抓取、明暗模式与 5 套主题配色、简/繁/英多语言。
- **原生双架构支持**：同时提供 **`linux/amd64`（x86_64）** 与 **`linux/arm64`（ARM64）** Docker 镜像（跨平台监控客户端 Agent 接收端口 `10101` 已预留）。

---

## 快速部署（Docker 测试版 `v0.1.0-beta`）

### 1. 前往 Releases 下载双架构镜像包导入（推荐）

前往本仓库 **[Releases (测试版 v0.1.0-beta)](https://github.com/biner6-coder/ServerAlive/releases/tag/v0.1.0-beta)** 下载对应架构的离线 Docker 镜像包：
- **x86_64 架构（Intel / AMD 软路由、群晖、飞牛 fnOS、威联通、Unraid、云服务器）**：`serveralive-v0.1.0-beta-linux-amd64.tar`
- **ARM64 架构（树莓派、RK3588、ARM NAS、甲骨文 ARM）**：`serveralive-v0.1.0-beta-linux-arm64.tar`

加载镜像：

```bash
docker load -i serveralive-v0.1.0-beta-linux-amd64.tar
```
（也可直接在 **飞牛 fnOS / 群晖 Container Manager / Portainer** 网页端的「镜像 -> 导入」中上传 `.tar` 文件。）

### 2. 使用 Docker Compose 启动

在任意目录创建 `docker-compose.yml`：

```yaml
services:
  serveralive:
    image: serveralive/serveralive:v0.1.0-beta
    container_name: serveralive
    restart: unless-stopped
    ports:
      - "10100:10100" # Web UI 端口（默认 10100）
      - "10101:10101" # 状态信息接收端口（默认 10101，预留）
    environment:
      - TZ=Asia/Shanghai
      - SA_UI_PORT=10100
      - SA_AGENT_PORT=10101
    volumes:
      - ./data:/app/data
```

启动服务：

```bash
docker compose up -d
```

启动后浏览器访问：`http://<宿主机IP>:10100`

---

### 3. 自定义端口部署示例

如果宿主机 `10100` 或 `10101` 端口已被占用，可通过环境变量或端口映射自由修改（例如改为 `8088` 与 `8089`）：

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
  serveralive/serveralive:v0.1.0-beta
```

---

## 环境变量说明

| 变量名 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `SA_UI_PORT` | `10100` | Web UI 管理界面与前端实时推送监听端口 |
| `SA_AGENT_PORT` | `10101` | 客户端状态信息接收端口（预留客户端通信端口） |
| `SA_DATA_DIR` | `/app/data` | SQLite 数据库及上传背景图、自定义图标持久化目录 |
| `SA_JWT_SECRET` | 自动生成并持久化 | 可选固定 JWT 签名密钥 |
| `TZ` | `Asia/Shanghai` | 容器运行默认时区 |

---

## 相关文档

- [PRD.md](./PRD.md) — 产品需求文档
- [ARCHITECTURE.md](./ARCHITECTURE.md) — 系统架构设计文档
