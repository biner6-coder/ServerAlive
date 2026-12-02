package seed

import (
	"serveralive/internal/database"
	"serveralive/internal/model"
)

// EnsureInitialData populates built-in assets and the starter UniFi-style home network topology
// the first time ServerAlive is initialized, so the user starts with a rich visual canvas.
func EnsureInitialData(store *database.Store) error {
	if err := ensureBuiltinAssets(store); err != nil {
		return err
	}

	existingNodes, err := store.ListNodes()
	if err != nil {
		return err
	}
	if len(existingNodes) > 0 {
		return nil
	}

	// 1. Default Groups (Sun-Panel v1 style)
	grpInfra, err := store.CreateGroup(model.Group{
		ID:        "grp-infra",
		Name:      "家庭网络与硬件",
		Icon:      "router",
		SortOrder: 1,
	})
	if err != nil {
		return err
	}

	grpMedia, err := store.CreateGroup(model.Group{
		ID:        "grp-media",
		Name:      "影音与阅读",
		Icon:      "film",
		SortOrder: 2,
	})
	if err != nil {
		return err
	}

	grpOps, err := store.CreateGroup(model.Group{
		ID:        "grp-ops",
		Name:      "下载与容器运维",
		Icon:      "container",
		SortOrder: 3,
	})
	if err != nil {
		return err
	}

	// 2. Starter Home Network Topology (UniFi Network Topology Style)
	// Layout:
	//   [光猫 Optical Modem] -> [主路由 Main Router]
	//       ├──> [客厅智能电视 TV]
	//       ├──> [台式电脑 PC]
	//       └──> [家用 NAS 服务器 (Agent Host)]
	//                ├──> [Jellyfin 媒体中心]
	//                ├──> [qBittorrent 下载器]
	//                └──> [Portainer 容器面板]

	nodes := []model.Node{
		{
			ID:           "node-modem",
			NodeType:     model.NodeTypeDevice,
			GroupID:      grpInfra.ID,
			Name:         "光猫 (Optical Modem)",
			Icon:         "builtin:modem",
			Remark:       "运营商千兆/万兆入户光猫，桥接模式连接主路由 WAN 口",
			PosX:         80,
			PosY:         280,
			SortOrder:    1,
			LanURL:       "http://192.168.1.1",
			OpenMethod:   "_blank",
			ProbeEnabled: false,
			Status:       model.StatusOnline,
		},
		{
			ID:           "node-router",
			NodeType:     model.NodeTypeDevice,
			GroupID:      grpInfra.ID,
			Name:         "主路由 (Main Router)",
			Icon:         "builtin:router",
			Remark:       "全屋核心网关，负责 PPPoE 拨号、DHCP 分配与局域网交换",
			PosX:         390,
			PosY:         280,
			SortOrder:    2,
			LanURL:       "http://192.168.31.1",
			OpenMethod:   "_blank",
			ProbeEnabled: false,
			Status:       model.StatusOnline,
		},
		{
			ID:           "node-tv",
			NodeType:     model.NodeTypeDevice,
			GroupID:      grpInfra.ID,
			Name:         "客厅电视 (Smart TV)",
			Icon:         "builtin:tv",
			Remark:       "客厅 4K 电视，通过局域网直连 Jellyfin 播放蓝光原盘",
			PosX:         730,
			PosY:         90,
			SortOrder:    3,
			ProbeEnabled: false,
			Status:       model.StatusOnline,
		},
		{
			ID:           "node-pc",
			NodeType:     model.NodeTypeHost,
			GroupID:      grpInfra.ID,
			Name:         "主力电脑 (Desktop PC)",
			Icon:         "builtin:pc",
			Remark:       "书房主力台式机（可右键查看客户端安装命令接入实时监控）",
			PosX:         730,
			PosY:         280,
			SortOrder:    4,
			Status:       model.StatusOffline,
			AgentSecret:  database.GenerateSecret(),
		},
		{
			ID:           "node-nas",
			NodeType:     model.NodeTypeHost,
			GroupID:      grpInfra.ID,
			Name:         "家用 NAS 服务器",
			Icon:         "builtin:nas",
			Remark:       "7×24h 家庭存储与 Docker 宿主机（安装客户端后实时显示 CPU/内存/网速与开机时长）",
			PosX:         730,
			PosY:         470,
			SortOrder:    5,
			LanURL:       "http://192.168.31.100:5000",
			OpenMethod:   "_blank",
			Status:       model.StatusOffline,
			AgentSecret:  database.GenerateSecret(),
		},
		{
			ID:               "node-jellyfin",
			NodeType:         model.NodeTypeService,
			GroupID:          grpMedia.ID,
			Name:             "Jellyfin 影音中心",
			Icon:             "builtin:jellyfin",
			Remark:           "家庭私人流媒体影院 | 默认端口 8096（右键编辑修改为你的真实地址）",
			PosX:             1090,
			PosY:             320,
			SortOrder:        1,
			LanURL:           "http://192.168.31.100:8096",
			WanURL:           "",
			OpenMethod:       "_blank",
			ProbeEnabled:     false,
			ProbeTarget:      "lan",
			ProbeIntervalSec: 3600,
			SkipTLSVerify:    true,
			Status:           model.StatusOnline,
		},
		{
			ID:               "node-qbittorrent",
			NodeType:         model.NodeTypeService,
			GroupID:          grpOps.ID,
			Name:             "qBittorrent",
			Icon:             "builtin:qbittorrent",
			Remark:           "BT / PT 高速下载器 Web UI | 默认端口 8080",
			PosX:             1090,
			PosY:             470,
			SortOrder:        1,
			LanURL:           "http://192.168.31.100:8080",
			WanURL:           "",
			OpenMethod:       "_blank",
			ProbeEnabled:     false,
			ProbeTarget:      "lan",
			ProbeIntervalSec: 3600,
			SkipTLSVerify:    true,
			Status:           model.StatusOnline,
		},
		{
			ID:               "node-portainer",
			NodeType:         model.NodeTypeService,
			GroupID:          grpOps.ID,
			Name:             "Portainer",
			Icon:             "builtin:portainer",
			Remark:           "Docker 容器可视化管理面板 | 默认端口 9000 / 9443",
			PosX:             1090,
			PosY:             620,
			SortOrder:        2,
			LanURL:           "http://192.168.31.100:9000",
			WanURL:           "",
			OpenMethod:       "_blank",
			ProbeEnabled:     false,
			ProbeTarget:      "lan",
			ProbeIntervalSec: 3600,
			SkipTLSVerify:    true,
			Status:           model.StatusOnline,
		},
	}

	for _, n := range nodes {
		if _, err := store.CreateNode(n); err != nil {
			return err
		}
	}

	edges := []model.Edge{
		{ID: "edge-modem-router", SourceID: "node-modem", TargetID: "node-router", EdgeType: "unifi", Animated: true, Label: "WAN 1GbE"},
		{ID: "edge-router-tv", SourceID: "node-router", TargetID: "node-tv", EdgeType: "unifi", Animated: true, Label: "Wi-Fi 6"},
		{ID: "edge-router-pc", SourceID: "node-router", TargetID: "node-pc", EdgeType: "unifi", Animated: true, Label: "2.5GbE"},
		{ID: "edge-router-nas", SourceID: "node-router", TargetID: "node-nas", EdgeType: "unifi", Animated: true, Label: "2.5GbE"},
		{ID: "edge-nas-jf", SourceID: "node-nas", TargetID: "node-jellyfin", EdgeType: "unifi", Animated: true, Label: ":8096"},
		{ID: "edge-nas-qb", SourceID: "node-nas", TargetID: "node-qbittorrent", EdgeType: "unifi", Animated: true, Label: ":8080"},
		{ID: "edge-nas-pt", SourceID: "node-nas", TargetID: "node-portainer", EdgeType: "unifi", Animated: true, Label: ":9000"},
	}

	for _, e := range edges {
		if _, err := store.CreateEdge(e); err != nil {
			return err
		}
	}

	return nil
}

func ensureBuiltinAssets(store *database.Store) error {
	existing, err := store.ListAssets("")
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}

	builtins := []model.Asset{
		{
			ID:        "builtin-bg-default",
			Category:  "background",
			Name:      "极光弥散渐变 (默认)",
			URLPath:   "/builtin-assets/Background.jpg",
			IsBuiltin: true,
		},
		{
			ID:        "builtin-icon-logo",
			Category:  "icon",
			Name:      "ServerAlive Logo",
			URLPath:   "/builtin-assets/logo.png",
			IsBuiltin: true,
		},
	}

	for _, a := range builtins {
		if _, err := store.CreateAsset(a); err != nil {
			return err
		}
	}
	return nil
}
