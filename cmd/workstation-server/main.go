package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	serverapp "workstation-cfn/internal/server/app"
)

func main() {
	config := serverapp.ConfigFromEnv()
	app, err := serverapp.New(config, newRuntimeAdapter)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer app.Close()
	stopHealthLoop := app.StartHealthLoop(60 * time.Second)
	defer stopHealthLoop()
	stopBackgroundWorkers := app.StartBackgroundWorkers(context.Background())
	defer stopBackgroundWorkers()

	addr := ":" + config.Port
	if config.Addr != "" {
		addr = config.Addr
	}
	fmt.Printf("WorkstationCFN Go control plane running at %s\n", displayControlPlaneURL(addr))
	if err := http.ListenAndServe(addr, app.Routes()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func displayControlPlaneURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://localhost" + addr
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "localhost"
	}
	return fmt.Sprintf("http://%s:%s", host, port)
}
