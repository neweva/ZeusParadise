package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type ItemsConfig struct {
	PatchVersion string                   `json:"patchVersion"`
	PatchNote    string                   `json:"patchNote"`
	Items        []map[string]interface{} `json:"items"`
}

var (
	dataDir    string
	publicDir  string
	defaultDir string
	mu         sync.RWMutex
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func seedItemsIfMissing() {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Printf("warn: mkdir dataDir: %v", err)
		return
	}
	dst := filepath.Join(dataDir, "items.json")
	if _, err := os.Stat(dst); err == nil {
		return
	}
	src := filepath.Join(defaultDir, "items.json")
	raw, err := os.ReadFile(src)
	if err != nil {
		log.Printf("warn: read default items.json: %v", err)
		return
	}
	if err := atomicWriteFile(dst, raw); err != nil {
		log.Printf("warn: seed items.json: %v", err)
	}
}

func atomicWriteFile(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func setNoCache(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	setNoCache(w)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true,"service":"zeus-paradise","version":"2.0"}`))
}

func handleState(w http.ResponseWriter, r *http.Request) {
	setNoCache(w)
	w.Header().Set("Content-Type", "application/json")
	savePath := filepath.Join(dataDir, "save.json")

	switch r.Method {
	case http.MethodGet:
		mu.RLock()
		raw, err := os.ReadFile(savePath)
		mu.RUnlock()
		if err != nil {
			if os.IsNotExist(err) {
				_, _ = w.Write([]byte(`{"exists":false}`))
				return
			}
			http.Error(w, `{"error":"read_failed"}`, http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(raw)

	case http.MethodPost, http.MethodPut:
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, `{"error":"read_body_failed"}`, http.StatusBadRequest)
			return
		}
		var obj map[string]interface{}
		if err := json.Unmarshal(body, &obj); err != nil {
			http.Error(w, `{"error":"invalid_json"}`, http.StatusBadRequest)
			return
		}
		obj["serverUpdatedAt"] = time.Now().UnixMilli()
		out, err := json.MarshalIndent(obj, "", "  ")
		if err != nil {
			http.Error(w, `{"error":"marshal_failed"}`, http.StatusInternalServerError)
			return
		}
		mu.Lock()
		err = atomicWriteFile(savePath, out)
		mu.Unlock()
		if err != nil {
			http.Error(w, `{"error":"write_failed"}`, http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))

	default:
		http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
	}
}

func handleItemsFile(w http.ResponseWriter, r *http.Request) {
	setNoCache(w)
	w.Header().Set("Content-Type", "application/json")
	itemsPath := filepath.Join(dataDir, "items.json")

	if r.Method == http.MethodGet {
		mu.RLock()
		raw, err := os.ReadFile(itemsPath)
		mu.RUnlock()
		if err != nil {
			http.Error(w, `{"error":"items_not_found"}`, http.StatusNotFound)
			return
		}
		_, _ = w.Write(raw)
		return
	}

	if r.Method == http.MethodPost {
		body, err := io.ReadAll(io.LimitReader(r.Body, 256<<10))
		if err != nil {
			http.Error(w, `{"error":"read_body_failed"}`, http.StatusBadRequest)
			return
		}
		var newItem map[string]interface{}
		if err := json.Unmarshal(body, &newItem); err != nil {
			http.Error(w, `{"error":"invalid_json"}`, http.StatusBadRequest)
			return
		}
		if _, ok := newItem["id"]; !ok {
			http.Error(w, `{"error":"missing_id"}`, http.StatusBadRequest)
			return
		}

		mu.Lock()
		defer mu.Unlock()

		cfg := ItemsConfig{
			PatchVersion: "v2.0",
			PatchNote:    "網頁工坊熱更新道具",
			Items:        []map[string]interface{}{},
		}
		if raw, err := os.ReadFile(itemsPath); err == nil {
			_ = json.Unmarshal(raw, &cfg)
		}
		newItem["hotUpdate"] = true
		cfg.Items = append([]map[string]interface{}{newItem}, cfg.Items...)
		if name, ok := newItem["name"].(string); ok && name != "" {
			cfg.PatchNote = "透過網頁熱更新新增【" + name + "】"
		}
		cfg.PatchVersion = "v2." + time.Now().Format("0102.1504")

		out, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			http.Error(w, `{"error":"marshal_failed"}`, http.StatusInternalServerError)
			return
		}
		if err := atomicWriteFile(itemsPath, out); err != nil {
			http.Error(w, `{"error":"write_failed"}`, http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
		return
	}

	http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
}

func main() {
	port := envOr("PORT", "3001")
	dataDir = envOr("DATA_DIR", "/usr/share/nginx/html/data")
	publicDir = envOr("PUBLIC_DIR", "/app/public")
	defaultDir = envOr("DEFAULT_DIR", "/app/defaults")

	seedItemsIfMissing()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/state", handleState)
	mux.HandleFunc("/api/items", handleItemsFile)
	mux.HandleFunc("/data/items.json", handleItemsFile)

	fs := http.FileServer(http.Dir(publicDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})

	addr := ":" + port
	log.Printf("ZeusParadise v2.0 listening on %s (data=%s, public=%s)", addr, dataDir, publicDir)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
