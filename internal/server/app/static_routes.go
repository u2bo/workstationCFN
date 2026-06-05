package app

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type staticFileRoute struct {
	route       string
	contentType string
	candidates  []string
}

func RegisterStaticRoutes(mux *http.ServeMux, publicDir string) {
	if mux == nil {
		return
	}
	for _, route := range []staticFileRoute{
		{route: "/install-control-plane.sh", contentType: "text/x-shellscript; charset=utf-8", candidates: []string{filepath.Join("scripts", "install-control-plane.sh"), "install-control-plane.sh"}},
		{route: "/install-control-plane.ps1", contentType: "text/plain; charset=utf-8", candidates: []string{filepath.Join("scripts", "install-control-plane.ps1"), "install-control-plane.ps1"}},
		{route: "/uninstall-control-plane.sh", contentType: "text/x-shellscript; charset=utf-8", candidates: []string{filepath.Join("scripts", "uninstall-control-plane.sh"), "uninstall-control-plane.sh"}},
		{route: "/p0-site-preflight.sh", contentType: "text/x-shellscript; charset=utf-8", candidates: []string{filepath.Join("scripts", "p0-site-preflight.sh"), "p0-site-preflight.sh"}},
		{route: "/p0-windows-preflight.ps1", contentType: "text/plain; charset=utf-8", candidates: []string{filepath.Join("scripts", "p0-windows-preflight.ps1"), "p0-windows-preflight.ps1"}},
		{route: "/preflight-agent.sh", contentType: "text/x-shellscript; charset=utf-8", candidates: []string{filepath.Join("scripts", "preflight-agent.sh"), "preflight-agent.sh"}},
		{route: "/install-agent.sh", contentType: "text/x-shellscript; charset=utf-8", candidates: []string{filepath.Join("scripts", "install-agent.sh"), "install-agent.sh"}},
		{route: "/upgrade-agent.sh", contentType: "text/x-shellscript; charset=utf-8", candidates: []string{filepath.Join("scripts", "upgrade-agent.sh"), "upgrade-agent.sh"}},
		{route: "/uninstall-agent.sh", contentType: "text/x-shellscript; charset=utf-8", candidates: []string{filepath.Join("scripts", "uninstall-agent.sh"), "uninstall-agent.sh"}},
		{route: "/lib/agent-script-common.sh", contentType: "text/x-shellscript; charset=utf-8", candidates: []string{filepath.Join("scripts", "lib", "agent-script-common.sh"), filepath.Join("lib", "agent-script-common.sh")}},
		{route: "/preflight-agent.ps1", contentType: "text/plain; charset=utf-8", candidates: []string{filepath.Join("scripts", "preflight-agent.ps1"), "preflight-agent.ps1"}},
		{route: "/install-agent.ps1", contentType: "text/plain; charset=utf-8", candidates: []string{filepath.Join("scripts", "install-agent.ps1"), "install-agent.ps1"}},
		{route: "/upgrade-agent.ps1", contentType: "text/plain; charset=utf-8", candidates: []string{filepath.Join("scripts", "upgrade-agent.ps1"), "upgrade-agent.ps1"}},
		{route: "/uninstall-agent.ps1", contentType: "text/plain; charset=utf-8", candidates: []string{filepath.Join("scripts", "uninstall-agent.ps1"), "uninstall-agent.ps1"}},
		{route: "/agent/workstation-agent-linux-amd64", contentType: "application/octet-stream", candidates: []string{filepath.Join(".cache", "agents", "workstation-agent-linux-amd64"), filepath.Join("agents", "workstation-agent-linux-amd64")}},
		{route: "/agent/workstation-agent-windows-amd64.exe", contentType: "application/octet-stream", candidates: []string{filepath.Join(".cache", "agents", "workstation-agent-windows-amd64.exe"), filepath.Join("agents", "workstation-agent-windows-amd64.exe")}},
	} {
		mux.HandleFunc(route.route, FileHandler(WorkspaceFile(route.candidates...), route.contentType))
	}
	mux.Handle("/assets/k3s/", http.StripPrefix("/assets/k3s/", http.FileServer(http.Dir(WorkspaceFile(filepath.Join("assets", "k3s"), filepath.Join("assets", "k3s"))))))
	mux.HandleFunc("/", SPAHandler(publicDir))
}

func FileHandler(filePath, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", contentType)
		http.ServeFile(w, r, filePath)
	}
}

func WorkspaceFile(paths ...string) string {
	candidates := make([]string, 0, len(paths)*2)
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		candidates = append(candidates, path, filepath.Join("..", "..", path))
	}
	return firstExistingFile(candidates...)
}

func SPAHandler(publicDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requested := strings.TrimPrefix(filepath.Clean(r.URL.Path), string(filepath.Separator))
		if requested == "." || requested == "" {
			requested = "index.html"
		}
		filePath := filepath.Join(publicDir, requested)
		if _, err := os.Stat(filePath); err != nil {
			filePath = filepath.Join(publicDir, "index.html")
		}
		if _, err := filepath.Abs(filePath); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if filepath.Base(filePath) == "index.html" {
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
		}
		http.ServeFile(w, r, filePath)
	}
}

func firstExistingFile(paths ...string) string {
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}
