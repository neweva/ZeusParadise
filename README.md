# 宙斯的天堂日常：反擊柒頭！(ZeusParadise)

16-Bit 像素風口袋寵物＋街霸攻防網頁遊戲，零外部 CDN 依賴，支援 GitHub Actions 自動構建多架構 Docker 映像（`linux/amd64`、`linux/arm64`）至 GHCR，並可隨時熱更新「反柒頭特別道具」。

## 專案結構

```text
ZeusParadise/
├── .github/workflows/
│   └── docker-publish.yml  # GitHub Actions 自動構建並推送至 GHCR
├── public/
│   └── index.html          # 16-Bit 像素風遊戲主程式（單檔零依賴）
├── data/
│   └── items.json          # 反柒頭特別道具熱更新檔（掛載進容器）
├── Dockerfile              # nginx:1.27-alpine 輕量映像
├── docker-compose.yml      # VPS 一鍵部署設定
└── nginx.conf              # 靜態託管與 items.json 停用快取設定
```

## VPS 直接拉取 GHCR 映像部署

```bash
docker compose pull
docker compose up -d
```

啟動後瀏覽 `http://<你的VPS_IP>:8088` 即可遊玩（可透過環境變數 `ZEUS_PORT=8080 docker compose up -d` 自訂連接埠）。如需在本機直接從原始碼建置，可改用 `docker compose up -d --build`。

## 如何隨時更新「反柒頭特別道具」（免重建 Docker）

直接編輯 `data/items.json`，在 `items` 陣列中加入新物件並更新 `patchVersion` 後存檔，玩家重新整理瀏覽器即會自動同步新道具：

- `effect` 支援特效：`lightning`（天雷）、`water`（噴水）、`box`（紙箱封印）、`catnip`（貓薄荷）、`punch`（短腿連環拳）、`laser`（雷射紅點）
- `cost` 設為 `0` 且 `unlocked: true` 即可免費立即解鎖；`auto: true` 會在街霸模式自動支援發射。
