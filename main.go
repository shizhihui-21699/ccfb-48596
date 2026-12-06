// 水族店配鱼顾问：Go 服务端 + Vue 页面。
// 启动后默认监听 :8080，页面与 /api 由同一进程提供。
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"aquarium-advisor/internal/api"
	"aquarium-advisor/web"
)

func main() {
	addr := flag.String("addr", envOr("ADDR", ":8080"), "HTTP 监听地址")
	flag.Parse()

	staticFS := http.FS(web.DistFS())
	srv := api.New(staticFS)

	log.Printf("水族配鱼顾问已启动: http://localhost%s", *addr)
	log.Printf("API: GET /api/catalog  POST /api/plan  GET /api/health")
	if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
