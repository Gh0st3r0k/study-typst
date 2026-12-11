package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed index.html
var page string

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	compiler := filepath.Join(filepath.Dir(exe), "tools", "typst")
	if runtime.GOOS == "windows" {
		compiler += ".exe"
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:28461")
	if err != nil {
		log.Fatal(err)
	}
	key := make([]byte, 24)
	if _, err = rand.Read(key); err != nil {
		log.Fatal(err)
	}
	token := hex.EncodeToString(key)
	addr := listener.Addr().String()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr || r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Frame-Options", "DENY")
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, strings.Replace(page, "__TOKEN__", token, 1))
			return
		}
		if r.Method != "POST" || r.Header.Get("X-Practice") != token {
			http.Error(w, "Доступ запрещён", 403)
			return
		}
		source, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<10))
		if err != nil {
			http.Error(w, "Слишком большой документ", 413)
			return
		}
		dir, err := os.MkdirTemp("", "typst-practice-")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer os.RemoveAll(dir)
		if err = os.WriteFile(filepath.Join(dir, "main.typ"), source, 0600); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, compiler, "compile", "--root", ".", "main.typ", "result.pdf")
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			http.Error(w, string(out)+"\n"+err.Error(), 422)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		http.ServeFile(w, r, filepath.Join(dir, "result.pdf"))
	})
	url := "http://" + addr
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	} else {
		exec.Command("xdg-open", url).Start()
	}
	log.Println(url)
	log.Fatal(http.Serve(listener, nil))
}
