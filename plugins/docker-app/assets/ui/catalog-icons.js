// Smart vector app icons, curated offline App Store templates, and release URL helpers.
(() => {
  const ICONS = {
    container: {
      label: "容器",
      tone: "primary",
      paths: '<path d="m12 3 8 4.5v9L12 21l-8-4.5v-9z"/><path d="m4 7.5 8 4.5 8-4.5M12 12v9"/>',
    },
    nginx: {
      label: "Web / 反代",
      tone: "emerald",
      paths: '<circle cx="12" cy="12" r="8.5"/><path d="M3.8 12h16.4M12 3.5a13 13 0 0 1 0 17M12 3.5a13 13 0 0 0 0 17"/>',
    },
    media: {
      label: "影音媒体",
      tone: "violet",
      paths: '<rect x="3.5" y="4.5" width="17" height="15" rx="3"/><path d="m10 8.5 5.5 3.5-5.5 3.5z" fill="currentColor" stroke="none"/>',
    },
    photos: {
      label: "相册图库",
      tone: "amber",
      paths: '<rect x="3.5" y="4.5" width="17" height="15" rx="2.5"/><circle cx="9" cy="9.5" r="1.5"/><path d="m20.5 15.5-4.5-4.5L6.5 19.5"/>',
    },
    music: {
      label: "音乐音频",
      tone: "pink",
      paths: '<path d="M9 17.5V6.5l10-2v11"/><circle cx="6.5" cy="17.5" r="2.5"/><circle cx="16.5" cy="15.5" r="2.5"/>',
    },
    files: {
      label: "文件存储",
      tone: "sky",
      paths: '<path d="M3.5 7A1.5 1.5 0 0 1 5 5.5h4.2l2 2.2H19A1.5 1.5 0 0 1 20.5 9.2v8.3A1.5 1.5 0 0 1 19 19H5a1.5 1.5 0 0 1-1.5-1.5z"/>',
    },
    cloud: {
      label: "私有云盘",
      tone: "sky",
      paths: '<path d="M7.5 18.5h9.5a4 4 0 0 0 .8-7.9A5.5 5.5 0 0 0 7.2 8.7 3.8 3.8 0 0 0 7.5 18.5z"/>',
    },
    database: {
      label: "数据库",
      tone: "indigo",
      paths: '<ellipse cx="12" cy="5.5" rx="7.5" ry="2.6"/><path d="M4.5 5.5v6c0 1.4 3.4 2.6 7.5 2.6s7.5-1.2 7.5-2.6v-6"/><path d="M4.5 11.5v6c0 1.4 3.4 2.6 7.5 2.6s7.5-1.2 7.5-2.6v-6"/>',
    },
    cache: {
      label: "缓存队列",
      tone: "rose",
      paths: '<path d="M13 2.5 5.5 13h6l-1 8.5L18.5 11h-6z"/>',
    },
    vault: {
      label: "安全与密码",
      tone: "emerald",
      paths: '<path d="M12 3 4.5 6v5.5c0 4.3 3 8 7.5 9.5 4.5-1.5 7.5-5.2 7.5-9.5V6z"/><path d="m9 12 2.2 2.2 4.3-4.4"/>',
    },
    monitor: {
      label: "监控探针",
      tone: "emerald",
      paths: '<path d="M2.5 12h4l2.2-6.5L13 18.5l2.3-6.5h6.2"/>',
    },
    notes: {
      label: "笔记知识库",
      tone: "amber",
      paths: '<path d="M6 3.5h8l4 4v13H6z"/><path d="M14 3.5v4h4M9 12h6M9 15.5h4.5"/>',
    },
    code: {
      label: "代码托管",
      tone: "violet",
      paths: '<path d="m8.5 8-4.5 4 4.5 4M15.5 8l4.5 4-4.5 4M13.5 5.5l-3 13"/>',
    },
    chart: {
      label: "图表大盘",
      tone: "amber",
      paths: '<path d="M4 19.5h16"/><rect x="6" y="12" width="3" height="7.5" rx="1"/><rect x="10.5" y="8" width="3" height="11.5" rx="1"/><rect x="15" y="4.5" width="3" height="15" rx="1"/>',
    },
    network: {
      label: "网络与代理",
      tone: "indigo",
      paths: '<circle cx="12" cy="5.5" r="2.2"/><circle cx="5.5" cy="17.5" r="2.2"/><circle cx="18.5" cy="17.5" r="2.2"/><path d="M10.7 7.4 6.8 15.5M13.3 7.4l3.9 8.1M7.7 17.5h8.6"/>',
    },
    download: {
      label: "下载工具",
      tone: "sky",
      paths: '<path d="M12 4.5V15M7.5 11l4.5 4.5L16.5 11"/><path d="M4.5 16.5v2A1.5 1.5 0 0 0 6 20h12a1.5 1.5 0 0 0 1.5-1.5v-2"/>',
    },
    home: {
      label: "智能家居",
      tone: "emerald",
      paths: '<path d="m3.5 11 8.5-7 8.5 7"/><path d="M6 9.5v9.5h12V9.5"/><path d="M10 19v-5h4v5"/>',
    },
    rss: {
      label: "订阅聚合",
      tone: "amber",
      paths: '<circle cx="6.5" cy="17.5" r="1.5" fill="currentColor" stroke="none"/><path d="M5 11.5a7.5 7.5 0 0 1 7.5 7.5M5 6a13 13 0 0 1 13 13"/>',
    },
    sync: {
      label: "同步备份",
      tone: "sky",
      paths: '<path d="M20 11.5a8 8 0 0 0-13.7-5.6L4 8.2M4 4v4.2h4.2"/><path d="M4 12.5a8 8 0 0 0 13.7 5.6l2.3-2.3M20 20v-4.2h-4.2"/>',
    },
    tools: {
      label: "实用工具",
      tone: "primary",
      paths: '<path d="M14.7 6.3a4 4 0 0 0-5.4 5.4L4 17l3 3 5.3-5.3a4 4 0 0 0 5.4-5.4l-2.3 2.3-2.5-.5-.5-2.5z"/>',
    },
    dashboard: {
      label: "导航面板",
      tone: "indigo",
      paths: '<rect x="3.5" y="3.5" width="7" height="7" rx="1.8"/><rect x="13.5" y="3.5" width="7" height="7" rx="1.8"/><rect x="3.5" y="13.5" width="7" height="7" rx="1.8"/><rect x="13.5" y="13.5" width="7" height="7" rx="1.8"/>',
    },
    blank: {
      label: "自定义",
      tone: "primary",
      paths: '<path d="M12 5v14M5 12h14"/>',
    },
  };

  const IMAGE_ICON_RULES = [
    [/jellyfin|emby|plex|moviepilot|audiobookshelf|ani-rss|metatube/i, "media"],
    [/immich|photoprism|mtphotos|lychee/i, "photos"],
    [/navidrome|music|subsonic|lidarr/i, "music"],
    [/postgres|mariadb|mysql|mongo|clickhouse|cockroach|sqlite|adminer|pgadmin/i, "database"],
    [/redis|valkey|memcached|dragonfly|keydb|rabbitmq|kafka/i, "cache"],
    [/filebrowser|files|copyparty|dufs|kodbox/i, "files"],
    [/openlist|alist|cloudreve|nextcloud|owncloud|seafile|minio|s3/i, "cloud"],
    [/vaultwarden|bitwarden|authelia|authentik|pocket-id|keycloak/i, "vault"],
    [/uptime-kuma|beszel|nezha|statping|healthcheck|watchtower|dozzle/i, "monitor"],
    [/grafana|prometheus|victoriametrics|umami|plausible|matomo/i, "chart"],
    [/memos|siyuan|trilium|joplin|outline|bookstack|wiki|blinko|hedgedoc|paperless/i, "notes"],
    [/gitea|forgejo|gitlab|code-server|jenkins|woodpecker|drone|open-webui|ollama/i, "code"],
    [/qbittorrent|transmission|aria2|deluge|metube|yt-dlp|jackett|prowlarr|sonarr|radarr/i, "download"],
    [/sub-store|frpc|frps|ddns|mihomo|clash|sing-box|tailscale|wireguard|headscale|adguard|pihole|smartdns|cloudflared/i, "network"],
    [/homeassistant|home-assistant|zigbee|mosquitto|nodered/i, "home"],
    [/rsshub|freshrss|miniflux|ttrss|wallabag/i, "rss"],
    [/syncthing|resilio|restic|duplicati|kopia|rclone|n8n/i, "sync"],
    [/homepage|homarr|heimdall|sun-panel|dashy|linkwarden|hoarder|karakeep|glance/i, "dashboard"],
    [/s-pdf|stirling|it-tools|cyberchef|excalidraw|drawio|convertx/i, "tools"],
    [/nginx|caddy|traefik|openresty|haproxy|httpd|apache|wordpress|ghost|halo|hugo|nginx-proxy-manager/i, "nginx"],
  ];

  const matchIconFromText = (text) => {
    const raw = String(text || "");
    if (!raw) return "";
    for (const [pattern, iconKey] of IMAGE_ICON_RULES) {
      if (pattern.test(raw)) return iconKey;
    }
    return "";
  };

  const resolveAppIconKey = (app) => {
    const explicit = String(app?.meta?.icon || "").trim().toLowerCase();
    if (explicit && ICONS[explicit]) return explicit;
    const services = Array.isArray(app?.service_images) ? app.service_images : [];
    for (const svc of services) {
      const hit = matchIconFromText(svc?.image);
      if (hit) return hit;
    }
    const fromCompose = matchIconFromText(app?.compose);
    if (fromCompose) return fromCompose;
    const fromName = matchIconFromText(`${app?.id || ""} ${app?.meta?.display_name || ""} ${app?.meta?.group || ""}`);
    if (fromName) return fromName;
    return "container";
  };

  const renderIconSVG = (iconKey, className = "app-vec-icon") => {
    const spec = ICONS[iconKey] || ICONS.container;
    return `<svg class="${className}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${spec.paths}</svg>`;
  };

  const applyAppIconNode = (node, app) => {
    if (!node) return;
    const key = resolveAppIconKey(app);
    const spec = ICONS[key] || ICONS.container;
    node.dataset.iconKey = key;
    node.dataset.iconTone = spec.tone || "primary";
    node.innerHTML = renderIconSVG(key);
  };

  const ICON_CHOICES = Object.entries(ICONS)
    .filter(([key]) => key !== "blank")
    .map(([key, item]) => ({ id: key, label: item.label, tone: item.tone }));

  const CATEGORIES = [
    { id: "all", label: "精选常用" },
    { id: "web", label: "Web 与建站" },
    { id: "media", label: "影音与相册" },
    { id: "files", label: "网盘与文件" },
    { id: "data", label: "数据库与缓存" },
    { id: "tools", label: "网络与工具" },
    { id: "custom", label: "我的模板" },
  ];

  // Built-in offline templates. Keeps legacy IDs ("site", "media", "files", "blank")
  // intact for full compatibility while expanding into a curated 24-app catalog.
  const TEMPLATES = [
    {
      id: "site",
      name: "静态站点",
      tagline: "Nginx 轻量静态页与反代入口",
      category: "web",
      featured: true,
      icon: "nginx",
      defaultAppId: "site",
      defaultPort: 8080,
      compose: `services:\n  web:\n    image: nginx:1.27-alpine\n    restart: unless-stopped\n    ports:\n      - "8080:80"\n    volumes:\n      - ./html:/usr/share/nginx/html:ro\n`,
      env: "",
    },
    {
      id: "media",
      name: "Jellyfin 媒体库",
      tagline: "开源影音中心与硬件转码",
      category: "media",
      featured: true,
      icon: "media",
      defaultAppId: "jellyfin",
      defaultPort: 8096,
      compose: `services:\n  jellyfin:\n    image: jellyfin/jellyfin:latest\n    restart: unless-stopped\n    ports:\n      - "8096:8096"\n    volumes:\n      - ./config:/config\n      - ./cache:/cache\n      - ./media:/media\n`,
      env: "",
    },
    {
      id: "files",
      name: "FileBrowser 文件站点",
      tagline: "轻量在线文件浏览与分享",
      category: "files",
      featured: true,
      icon: "files",
      defaultAppId: "files",
      defaultPort: 8082,
      compose: `services:\n  files:\n    image: filebrowser/filebrowser:v2\n    restart: unless-stopped\n    ports:\n      - "8082:80"\n    volumes:\n      - ./srv:/srv\n      - ./database:/database\n      - ./config:/config\n`,
      env: "",
    },
    {
      id: "emby",
      name: "Emby Server",
      tagline: "经典个人影音媒体服务器",
      category: "media",
      featured: true,
      icon: "media",
      defaultAppId: "emby",
      defaultPort: 8096,
      compose: `services:\n  emby:\n    image: emby/embyserver:latest\n    restart: unless-stopped\n    environment:\n      - UID=1000\n      - GID=1000\n    ports:\n      - "8096:8096"\n    volumes:\n      - ./config:/config\n      - ./media:/mnt/media\n`,
      env: "",
    },
    {
      id: "openlist",
      name: "OpenList 网盘聚合",
      tagline: "多网盘统一挂载与 WebDAV",
      category: "files",
      featured: true,
      icon: "cloud",
      defaultAppId: "openlist",
      defaultPort: 5244,
      compose: `services:\n  openlist:\n    image: openlistteam/openlist:latest\n    restart: unless-stopped\n    environment:\n      - TZ=Asia/Shanghai\n    ports:\n      - "5244:5244"\n    volumes:\n      - ./data:/opt/openlist/data\n`,
      env: "",
    },
    {
      id: "uptime-kuma",
      name: "Uptime Kuma",
      tagline: "高颜值站点与端口存活监控",
      category: "tools",
      featured: true,
      icon: "monitor",
      defaultAppId: "uptime-kuma",
      defaultPort: 3001,
      compose: `services:\n  uptime-kuma:\n    image: louislam/uptime-kuma:1\n    restart: unless-stopped\n    ports:\n      - "3001:3001"\n    volumes:\n      - ./data:/app/data\n`,
      env: "",
    },
    {
      id: "sub-store",
      name: "Sub-Store 订阅管理",
      tagline: "高效节点订阅转换与托管",
      category: "tools",
      featured: true,
      icon: "network",
      defaultAppId: "sub-store",
      defaultPort: 3001,
      compose: `services:\n  sub-store:\n    image: xream/sub-store:latest\n    restart: unless-stopped\n    environment:\n      - SUB_STORE_FRONTEND_BACKEND_PATH=\${SUB_STORE_BACKEND_PATH}\n    ports:\n      - "3001:3001"\n    volumes:\n      - ./data:/opt/app/data\n`,
      env: "SUB_STORE_BACKEND_PATH=/replace-with-random-path\n",
    },
    {
      id: "vaultwarden",
      name: "Vaultwarden",
      tagline: "兼容 Bitwarden 的自托管密码库",
      category: "tools",
      featured: true,
      icon: "vault",
      defaultAppId: "vaultwarden",
      defaultPort: 8088,
      compose: `services:\n  vaultwarden:\n    image: vaultwarden/server:latest\n    restart: unless-stopped\n    environment:\n      - SIGNUPS_ALLOWED=false\n      - DOMAIN=\${VAULT_DOMAIN:-https://vault.example.com}\n    ports:\n      - "8088:80"\n    volumes:\n      - ./vw-data:/data\n`,
      env: "VAULT_DOMAIN=https://vault.example.com\n",
    },
    {
      id: "memos",
      name: "Memos 轻量笔记",
      tagline: "极速自托管碎片化笔记与知识库",
      category: "web",
      featured: true,
      icon: "notes",
      defaultAppId: "memos",
      defaultPort: 5230,
      compose: `services:\n  memos:\n    image: neosmemo/memos:stable\n    restart: unless-stopped\n    ports:\n      - "5230:5230"\n    volumes:\n      - ./data:/var/opt/memos\n`,
      env: "",
    },
    {
      id: "homepage",
      name: "Homepage 导航面板",
      tagline: "现代 Homelab 仪表盘与服务导航",
      category: "web",
      featured: false,
      icon: "dashboard",
      defaultAppId: "homepage",
      defaultPort: 3000,
      compose: `services:\n  homepage:\n    image: ghcr.io/gethomepage/homepage:latest\n    restart: unless-stopped\n    environment:\n      - HOMEPAGE_ALLOWED_HOSTS=\${HOMEPAGE_HOSTS:-*}\n    ports:\n      - "3000:3000"\n    volumes:\n      - ./config:/app/config\n`,
      env: "HOMEPAGE_HOSTS=*\n",
    },
    {
      id: "caddy",
      name: "Caddy 静态与网关",
      tagline: "极简配置现代 HTTP 服务器",
      category: "web",
      featured: false,
      icon: "nginx",
      defaultAppId: "caddy",
      defaultPort: 8084,
      compose: `services:\n  caddy:\n    image: caddy:2-alpine\n    restart: unless-stopped\n    ports:\n      - "8084:80"\n    volumes:\n      - ./Caddyfile:/etc/caddy/Caddyfile:ro\n      - ./site:/srv:ro\n      - ./data:/data\n`,
      env: "",
    },
    {
      id: "halo",
      name: "Halo 博客系统",
      tagline: "现代化中文自托管博客与内容站",
      category: "web",
      featured: false,
      icon: "notes",
      defaultAppId: "halo",
      defaultPort: 8090,
      compose: `services:\n  halo:\n    image: halohub/halo:2\n    restart: unless-stopped\n    ports:\n      - "8090:8090"\n    volumes:\n      - ./halo2:/root/.halo2\n    command:\n      - --spring.r2dbc.url=r2dbc:h2:file:///~/.halo2/db/halo-next\n      - --halo.external-url=\${HALO_URL:-http://localhost:8090}\n`,
      env: "HALO_URL=https://blog.example.com\n",
    },
    {
      id: "navidrome",
      name: "Navidrome 音乐库",
      tagline: "轻量 Subsonic 协议个人音乐流",
      category: "media",
      featured: false,
      icon: "music",
      defaultAppId: "navidrome",
      defaultPort: 4533,
      compose: `services:\n  navidrome:\n    image: deluan/navidrome:latest\n    restart: unless-stopped\n    environment:\n      - ND_SCANSCHEDULE=1h\n      - ND_LOGLEVEL=info\n    ports:\n      - "4533:4533"\n    volumes:\n      - ./data:/data\n      - ./music:/music:ro\n`,
      env: "",
    },
    {
      id: "immich",
      name: "Immich 照片云",
      tagline: "高性能自托管照片备份与 AI 检索",
      category: "media",
      featured: false,
      icon: "photos",
      defaultAppId: "immich",
      defaultPort: 2283,
      compose: `services:\n  immich-server:\n    image: ghcr.io/immich-app/immich-server:release\n    restart: unless-stopped\n    ports:\n      - "2283:2283"\n    environment:\n      - DB_HOSTNAME=database\n      - DB_USERNAME=postgres\n      - DB_PASSWORD=\${DB_PASSWORD}\n      - DB_DATABASE_NAME=immich\n      - REDIS_HOSTNAME=redis\n    volumes:\n      - ./upload:/usr/src/app/upload\n    depends_on:\n      - redis\n      - database\n  redis:\n    image: redis:7-alpine\n    restart: unless-stopped\n  database:\n    image: tensorchord/pgvecto-rs:pg16-v0.2.0\n    restart: unless-stopped\n    environment:\n      - POSTGRES_PASSWORD=\${DB_PASSWORD}\n      - POSTGRES_USER=postgres\n      - POSTGRES_DB=immich\n    volumes:\n      - ./postgres:/var/lib/postgresql/data\n`,
      env: "DB_PASSWORD=change-me-strong-password\n",
    },
    {
      id: "qbittorrent",
      name: "qBittorrent 下载器",
      tagline: "高效 BT/PT 下载 WebUI 客户端",
      category: "media",
      featured: false,
      icon: "download",
      defaultAppId: "qbittorrent",
      defaultPort: 8085,
      compose: `services:\n  qbittorrent:\n    image: lscr.io/linuxserver/qbittorrent:latest\n    restart: unless-stopped\n    environment:\n      - PUID=1000\n      - PGID=1000\n      - TZ=Asia/Shanghai\n      - WEBUI_PORT=8085\n    ports:\n      - "8085:8085"\n      - "6881:6881"\n      - "6881:6881/udp"\n    volumes:\n      - ./config:/config\n      - ./downloads:/downloads\n`,
      env: "",
    },
    {
      id: "cloudreve",
      name: "Cloudreve 私有云盘",
      tagline: "支持多存储策略的自建网盘系统",
      category: "files",
      featured: false,
      icon: "cloud",
      defaultAppId: "cloudreve",
      defaultPort: 5212,
      compose: `services:\n  cloudreve:\n    image: cloudreve/cloudreve:latest\n    restart: unless-stopped\n    ports:\n      - "5212:5212"\n    volumes:\n      - ./uploads:/cloudreve/uploads\n      - ./data:/cloudreve/data\n`,
      env: "",
    },
    {
      id: "syncthing",
      name: "Syncthing 多端同步",
      tagline: "去中心化点对点文件实时同步",
      category: "files",
      featured: false,
      icon: "sync",
      defaultAppId: "syncthing",
      defaultPort: 8384,
      compose: `services:\n  syncthing:\n    image: lscr.io/linuxserver/syncthing:latest\n    restart: unless-stopped\n    environment:\n      - PUID=1000\n      - PGID=1000\n      - TZ=Asia/Shanghai\n    ports:\n      - "8384:8384"\n      - "22000:22000/tcp"\n      - "22000:22000/udp"\n    volumes:\n      - ./config:/config\n      - ./sync:/data\n`,
      env: "",
    },
    {
      id: "postgres",
      name: "PostgreSQL 16",
      tagline: "企业级关系型数据库引擎",
      category: "data",
      featured: false,
      icon: "database",
      defaultAppId: "postgres",
      defaultPort: 5432,
      compose: `services:\n  postgres:\n    image: postgres:16-alpine\n    restart: unless-stopped\n    environment:\n      - POSTGRES_USER=\${POSTGRES_USER:-app}\n      - POSTGRES_PASSWORD=\${POSTGRES_PASSWORD}\n      - POSTGRES_DB=\${POSTGRES_DB:-app}\n    ports:\n      - "5432:5432"\n    volumes:\n      - ./pgdata:/var/lib/postgresql/data\n`,
      env: "POSTGRES_USER=app\nPOSTGRES_PASSWORD=change-me-strong-password\nPOSTGRES_DB=app\n",
    },
    {
      id: "mariadb",
      name: "MariaDB 11",
      tagline: "高性能 MySQL 兼容数据库",
      category: "data",
      featured: false,
      icon: "database",
      defaultAppId: "mariadb",
      defaultPort: 3306,
      compose: `services:\n  mariadb:\n    image: mariadb:11\n    restart: unless-stopped\n    environment:\n      - MARIADB_ROOT_PASSWORD=\${MARIADB_ROOT_PASSWORD}\n      - MARIADB_DATABASE=\${MARIADB_DATABASE:-app}\n      - MARIADB_USER=\${MARIADB_USER:-app}\n      - MARIADB_PASSWORD=\${MARIADB_PASSWORD}\n    ports:\n      - "3306:3306"\n    volumes:\n      - ./data:/var/lib/mysql\n`,
      env: "MARIADB_ROOT_PASSWORD=change-me-root-pass\nMARIADB_DATABASE=app\nMARIADB_USER=app\nMARIADB_PASSWORD=change-me-user-pass\n",
    },
    {
      id: "redis",
      name: "Redis 7 缓存",
      tagline: "内存键值缓存与持久化队列",
      category: "data",
      featured: false,
      icon: "cache",
      defaultAppId: "redis",
      defaultPort: 6379,
      compose: `services:\n  redis:\n    image: redis:7-alpine\n    restart: unless-stopped\n    command: redis-server --appendonly yes --requirepass \${REDIS_PASSWORD}\n    ports:\n      - "6379:6379"\n    volumes:\n      - ./data:/data\n`,
      env: "REDIS_PASSWORD=change-me-redis-pass\n",
    },
    {
      id: "gitea",
      name: "Gitea 代码托管",
      tagline: "轻快自托管 Git 仓库与 CI 协作",
      category: "tools",
      featured: false,
      icon: "code",
      defaultAppId: "gitea",
      defaultPort: 3000,
      compose: `services:\n  gitea:\n    image: gitea/gitea:1.22\n    restart: unless-stopped\n    environment:\n      - USER_UID=1000\n      - USER_GID=1000\n    ports:\n      - "3000:3000"\n      - "2222:22"\n    volumes:\n      - ./data:/data\n`,
      env: "",
    },
    {
      id: "ddns-go",
      name: "DDNS-Go 动态域名",
      tagline: "自动解析公网 IPv4/IPv6 到各大 DNS",
      category: "tools",
      featured: false,
      icon: "network",
      defaultAppId: "ddns-go",
      defaultPort: 9876,
      compose: `services:\n  ddns-go:\n    image: jeessy/ddns-go:latest\n    restart: unless-stopped\n    ports:\n      - "9876:9876"\n    volumes:\n      - ./config:/root\n`,
      env: "",
    },
    {
      id: "stirling-pdf",
      name: "Stirling-PDF 工具箱",
      tagline: "一站式本地 PDF 合并/拆分/OCR",
      category: "tools",
      featured: false,
      icon: "tools",
      defaultAppId: "stirling-pdf",
      defaultPort: 8086,
      compose: `services:\n  stirling-pdf:\n    image: frooodle/s-pdf:latest\n    restart: unless-stopped\n    environment:\n      - DOCKER_ENABLE_SECURITY=false\n    ports:\n      - "8086:8080"\n    volumes:\n      - ./configs:/configs\n`,
      env: "",
    },
    {
      id: "home-assistant",
      name: "Home Assistant",
      tagline: "开源智能家居中枢与自动化平台",
      category: "tools",
      featured: true,
      icon: "home",
      defaultAppId: "home-assistant",
      defaultPort: 8123,
      compose: `services:\n  homeassistant:\n    image: ghcr.io/home-assistant/home-assistant:stable\n    restart: unless-stopped\n    environment:\n      - TZ=Asia/Shanghai\n    ports:\n      - "8123:8123"\n    volumes:\n      - ./config:/config\n`,
      env: "",
    },
    {
      id: "nextcloud",
      name: "Nextcloud 私有云",
      tagline: "自托管网盘、日历与团队协作套件",
      category: "files",
      featured: true,
      icon: "cloud",
      defaultAppId: "nextcloud",
      defaultPort: 8080,
      compose: `services:\n  nextcloud:\n    image: nextcloud:30-apache\n    restart: unless-stopped\n    ports:\n      - "8080:80"\n    environment:\n      - POSTGRES_HOST=db\n      - POSTGRES_DB=\${NEXTCLOUD_DB:-nextcloud}\n      - POSTGRES_USER=\${NEXTCLOUD_DB_USER:-nextcloud}\n      - POSTGRES_PASSWORD=\${NEXTCLOUD_DB_PASSWORD}\n    volumes:\n      - ./html:/var/www/html\n    depends_on:\n      - db\n  db:\n    image: postgres:16-alpine\n    restart: unless-stopped\n    environment:\n      - POSTGRES_DB=\${NEXTCLOUD_DB:-nextcloud}\n      - POSTGRES_USER=\${NEXTCLOUD_DB_USER:-nextcloud}\n      - POSTGRES_PASSWORD=\${NEXTCLOUD_DB_PASSWORD}\n    volumes:\n      - ./pgdata:/var/lib/postgresql/data\n`,
      env: "NEXTCLOUD_DB=nextcloud\nNEXTCLOUD_DB_USER=nextcloud\nNEXTCLOUD_DB_PASSWORD=change-me-strong-password\n",
    },
    {
      id: "paperless-ngx",
      name: "Paperless-ngx 文档库",
      tagline: "自动化 PDF 归档、OCR 检索与标签管理",
      category: "files",
      featured: false,
      icon: "notes",
      defaultAppId: "paperless-ngx",
      defaultPort: 8000,
      compose: `services:\n  webserver:\n    image: ghcr.io/paperless-ngx/paperless-ngx:latest\n    restart: unless-stopped\n    ports:\n      - "8000:8000"\n    environment:\n      - PAPERLESS_REDIS=redis://broker:6379\n      - PAPERLESS_SECRET_KEY=\${PAPERLESS_SECRET_KEY}\n      - PAPERLESS_ADMIN_USER=\${PAPERLESS_ADMIN_USER:-admin}\n      - PAPERLESS_ADMIN_PASSWORD=\${PAPERLESS_ADMIN_PASSWORD}\n      - PAPERLESS_TIME_ZONE=Asia/Shanghai\n    volumes:\n      - ./data:/usr/src/paperless/data\n      - ./media:/usr/src/paperless/media\n      - ./consume:/usr/src/paperless/consume\n    depends_on:\n      - broker\n  broker:\n    image: redis:7-alpine\n    restart: unless-stopped\n    volumes:\n      - ./redis:/data\n`,
      env: "PAPERLESS_SECRET_KEY=change-me-random-secret\nPAPERLESS_ADMIN_USER=admin\nPAPERLESS_ADMIN_PASSWORD=change-me-admin-password\n",
    },
    {
      id: "n8n",
      name: "n8n 工作流自动化",
      tagline: "可视化低代码节点编排与 Webhook 自动化",
      category: "tools",
      featured: true,
      icon: "sync",
      defaultAppId: "n8n",
      defaultPort: 5678,
      compose: `services:\n  n8n:\n    image: n8nio/n8n:latest\n    restart: unless-stopped\n    ports:\n      - "5678:5678"\n    environment:\n      - GENERIC_TIMEZONE=Asia/Shanghai\n      - TZ=Asia/Shanghai\n      - N8N_ENCRYPTION_KEY=\${N8N_ENCRYPTION_KEY}\n    volumes:\n      - ./data:/home/node/.n8n\n`,
      env: "N8N_ENCRYPTION_KEY=change-me-n8n-encryption-key\n",
    },
    {
      id: "open-webui",
      name: "Open WebUI",
      tagline: "自托管多模型 AI 对话与知识库前端",
      category: "tools",
      featured: false,
      icon: "code",
      defaultAppId: "open-webui",
      defaultPort: 3000,
      compose: `services:\n  open-webui:\n    image: ghcr.io/open-webui/open-webui:main\n    restart: unless-stopped\n    ports:\n      - "3000:8080"\n    environment:\n      - WEBUI_SECRET_KEY=\${WEBUI_SECRET_KEY}\n      - OLLAMA_BASE_URL=\${OLLAMA_BASE_URL:-http://ollama:11434}\n    volumes:\n      - ./data:/app/backend/data\n`,
      env: "WEBUI_SECRET_KEY=change-me-webui-secret\nOLLAMA_BASE_URL=http://ollama:11434\n",
    },
    {
      id: "mysql",
      name: "MySQL 8 数据库",
      tagline: "经典通用开源关系型数据库",
      category: "data",
      featured: false,
      icon: "database",
      defaultAppId: "mysql",
      defaultPort: 3306,
      compose: `services:\n  mysql:\n    image: mysql:8.4\n    restart: unless-stopped\n    environment:\n      - MYSQL_ROOT_PASSWORD=\${MYSQL_ROOT_PASSWORD}\n      - MYSQL_DATABASE=\${MYSQL_DATABASE:-app}\n      - MYSQL_USER=\${MYSQL_USER:-app}\n      - MYSQL_PASSWORD=\${MYSQL_PASSWORD}\n    ports:\n      - "3306:3306"\n    volumes:\n      - ./data:/var/lib/mysql\n`,
      env: "MYSQL_ROOT_PASSWORD=change-me-root-password\nMYSQL_DATABASE=app\nMYSQL_USER=app\nMYSQL_PASSWORD=change-me-user-password\n",
    },
    {
      id: "postgres-redis",
      name: "PostgreSQL + Redis 组合",
      tagline: "全栈应用常用数据库与缓存一体起步栈",
      category: "data",
      featured: true,
      icon: "database",
      defaultAppId: "postgres-redis",
      defaultPort: 5432,
      compose: `services:\n  postgres:\n    image: postgres:16-alpine\n    restart: unless-stopped\n    environment:\n      - POSTGRES_USER=\${POSTGRES_USER:-app}\n      - POSTGRES_PASSWORD=\${POSTGRES_PASSWORD}\n      - POSTGRES_DB=\${POSTGRES_DB:-app}\n    ports:\n      - "5432:5432"\n    volumes:\n      - ./pgdata:/var/lib/postgresql/data\n  redis:\n    image: redis:7-alpine\n    restart: unless-stopped\n    command: redis-server --appendonly yes --requirepass \${REDIS_PASSWORD}\n    ports:\n      - "6379:6379"\n    volumes:\n      - ./redis:/data\n`,
      env: "POSTGRES_USER=app\nPOSTGRES_PASSWORD=change-me-pg-password\nPOSTGRES_DB=app\nREDIS_PASSWORD=change-me-redis-password\n",
    },
    {
      id: "nginx-proxy-manager",
      name: "Nginx Proxy Manager",
      tagline: "可视化反向代理与 Let's Encrypt 证书管理",
      category: "web",
      featured: false,
      icon: "nginx",
      defaultAppId: "nginx-proxy-manager",
      defaultPort: 81,
      compose: `services:\n  app:\n    image: jc21/nginx-proxy-manager:2\n    restart: unless-stopped\n    ports:\n      - "80:80"\n      - "81:81"\n      - "443:443"\n    volumes:\n      - ./data:/data\n      - ./letsencrypt:/etc/letsencrypt\n`,
      env: "",
    },
    {
      id: "traefik",
      name: "Traefik 反向代理",
      tagline: "云原生动态路由与自动 HTTPS 边缘网关",
      category: "web",
      featured: false,
      icon: "network",
      defaultAppId: "traefik",
      defaultPort: 8080,
      compose: `services:\n  traefik:\n    image: traefik:v3.2\n    restart: unless-stopped\n    ports:\n      - "80:80"\n      - "443:443"\n      - "8080:8080"\n    volumes:\n      - ./config:/etc/traefik:ro\n      - ./letsencrypt:/letsencrypt\n`,
      env: "",
    },
    {
      id: "dozzle",
      name: "Dozzle 日志中心",
      tagline: "轻量级多容器实时日志检索面板",
      category: "tools",
      featured: false,
      icon: "monitor",
      defaultAppId: "dozzle",
      defaultPort: 8888,
      compose: `services:\n  dozzle:\n    image: amir20/dozzle:latest\n    restart: unless-stopped\n    environment:\n      - DOZZLE_LEVEL=info\n      - DOZZLE_REMOTE_AGENT=\${DOZZLE_REMOTE_AGENT:-}\n    ports:\n      - "8888:8080"\n    volumes:\n      - ./data:/data\n`,
      env: "DOZZLE_REMOTE_AGENT=\n",
    },
    {
      id: "beszel",
      name: "Beszel 服务器监控",
      tagline: "低开销多主机资源监控与告警面板",
      category: "tools",
      featured: false,
      icon: "chart",
      defaultAppId: "beszel",
      defaultPort: 8090,
      compose: `services:\n  beszel:\n    image: henrygd/beszel:latest\n    restart: unless-stopped\n    ports:\n      - "8090:8090"\n    volumes:\n      - ./beszel_data:/beszel_data\n`,
      env: "",
    },
    {
      id: "glance",
      name: "Glance 信息仪表盘",
      tagline: "极简高密度自托管聚合首页与订阅看板",
      category: "web",
      featured: false,
      icon: "dashboard",
      defaultAppId: "glance",
      defaultPort: 8080,
      compose: `services:\n  glance:\n    image: glanceapp/glance:latest\n    restart: unless-stopped\n    ports:\n      - "8080:8080"\n    volumes:\n      - ./config:/app/config\n      - ./assets:/app/assets\n`,
      env: "",
    },
    {
      id: "blank",
      name: "空白 Compose",
      tagline: "从零手写 YAML 或粘贴已有配置",
      category: "web",
      featured: true,
      icon: "blank",
      defaultAppId: "",
      defaultPort: 8080,
      compose: `services:\n  web:\n    image: nginx:1.27\n    ports:\n      - "8080:80"\n`,
      env: "",
    },
  ];

  const releaseUrlForImage = (image) => {
    let ref = String(image || "").trim();
    if (!ref) return "";
    const at = ref.indexOf("@");
    if (at >= 0) ref = ref.slice(0, at);
    const lastSlash = ref.lastIndexOf("/");
    const lastColon = ref.lastIndexOf(":");
    if (lastColon > lastSlash) ref = ref.slice(0, lastColon);
    ref = ref.replace(/^\/+|\/+$/g, "").toLowerCase();
    if (!ref) return "";
    const parts = ref.split("/");
    const valid = (seg) => /^[a-z0-9._-]{1,128}$/.test(seg) && seg !== "." && seg !== "..";
    const isHost = (seg) => seg.includes(".") || seg.includes(":") || seg === "localhost";
    if (parts.length === 1) {
      return valid(parts[0]) ? `https://hub.docker.com/_/${parts[0]}/tags` : "";
    }
    if (!isHost(parts[0])) {
      if (parts.length === 2 && valid(parts[0]) && valid(parts[1])) {
        return parts[0] === "library"
          ? `https://hub.docker.com/_/${parts[1]}/tags`
          : `https://hub.docker.com/r/${parts[0]}/${parts[1]}/tags`;
      }
      return "";
    }
    const [host, ...rest] = parts;
    if (host === "docker.io" || host === "index.docker.io" || host === "registry-1.docker.io") {
      if (rest.length === 1 && valid(rest[0])) return `https://hub.docker.com/_/${rest[0]}/tags`;
      if (rest.length === 2 && valid(rest[0]) && valid(rest[1])) {
        return rest[0] === "library"
          ? `https://hub.docker.com/_/${rest[1]}/tags`
          : `https://hub.docker.com/r/${rest[0]}/${rest[1]}/tags`;
      }
    }
    if (host === "ghcr.io" && rest.length >= 2 && valid(rest[0]) && valid(rest[1])) {
      return `https://github.com/${rest[0]}/${rest[1]}/releases`;
    }
    if (host === "lscr.io" && rest.length === 2 && rest[0] === "linuxserver" && valid(rest[1])) {
      return `https://github.com/linuxserver/docker-${rest[1]}/releases`;
    }
    if (host === "quay.io" && rest.length === 2 && valid(rest[0]) && valid(rest[1])) {
      return `https://quay.io/repository/${rest[0]}/${rest[1]}?tab=tags`;
    }
    return "";
  };

  window.DockerAppCatalog = {
    ICONS,
    ICON_CHOICES,
    CATEGORIES,
    TEMPLATES,
    resolveAppIconKey,
    renderIconSVG,
    applyAppIconNode,
    releaseUrlForImage,
  };
})();
