# 宙斯的天堂日常：反擊柒頭！(ZeusParadise)

16-Bit 像素風口袋寵物＋街霸攻防網頁遊戲，零外部 CDN 依賴，支援 GitHub Actions 自動構建多架構 Docker 映像（`linux/amd64`、`linux/arm64`）至 GHCR，並可隨時熱更新「反柒頭特別道具」。

## VPS 直接拉取 GHCR 映像部署（預設 3001 埠）

```yaml
services:
  zeus-paradise:
    image: ghcr.io/neweva/zeusparadise:latest
    container_name: zeus-paradise
    restart: unless-stopped
    ports:
      - "3001:3001"
    volumes:
      - ./zeus-data:/usr/share/nginx/html/data
```

啟動方式：

```bash
docker compose pull zeus-paradise
docker compose up -d zeus-paradise
```

啟動後瀏覽 `http://<你的VPS_IP>:3001` 即可遊玩。

## 如何隨時更新「反柒頭特別道具」（免重建 Docker）

首次啟動容器會自動在宿主機 `./zeus-data/items.json` 生成預設道具檔。直接編輯該檔案並更新 `patchVersion` 後存檔，重新整理瀏覽器即會自動同步新道具：

- `effect` 支援特效：`lightning`（天雷）、`water`（噴水）、`box`（紙箱封印）、`catnip`（貓薄荷）、`punch`（短腿連環拳）、`laser`（雷射紅點）
- `cost` 設為 `0` 且 `unlocked: true` 即可免費立即解鎖；`auto: true` 會在街霸模式自動支援發射。
