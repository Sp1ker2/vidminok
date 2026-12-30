package main

import (
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"vidminok/server/internal/web"
)

//go:embed all:site
var site embed.FS

func main() {
	keys := web.Keys{Secret: []byte(os.Getenv("KEY_SECRET")), Revoked: map[string]bool{}}
	if len(keys.Secret) < 32 {
		log.Print("KEY_SECRET is not set or is shorter than 32 letters: keys will work only until a restart")
		keys.Secret = make([]byte, 32)
		rand.Read(keys.Secret)
	}
	for _, id := range strings.Fields(os.Getenv("REVOKED_KEYS")) {
		keys.Revoked[id] = true
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8250"
	}
	files, _ := fs.Sub(site, "site")
	server := &http.Server{Addr: ":" + port, Handler: web.New(keys, os.Getenv("IP_HEADER"), files).Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		limit, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		server.Shutdown(limit)
	}()
	log.Print("http://localhost:" + port)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
