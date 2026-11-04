package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"runtime"
	"syscall"

	"github.com/fantasticmao/csv-to-ical/app"
	"github.com/fantasticmao/csv-to-ical/common"
	"github.com/gin-gonic/gin"
)

var (
	showVersion bool
	configDir   string
)

func init() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	flag.BoolVar(&showVersion, "v", false, "show current version")
	flag.StringVar(&configDir, "d", "", "specify the configuration directory")
	flag.Parse()
}

func main() {
	if showVersion {
		fmt.Printf("%v %v %v-%v with %v built on commit %v at %v\n", common.Name, common.Version,
			runtime.GOOS, runtime.GOARCH, runtime.Version(), common.CommitHash, common.BuildTime)
		return
	}

	if configDir == "" {
		if homeDir, err := os.UserHomeDir(); err != nil {
			slog.Error("get user home directory error", "err", err)
			panic(fmt.Errorf("get user home directory error: %w", err))
		} else {
			configDir = path.Join(homeDir, ".config", common.Name)
		}
	}

	configPath := path.Join(configDir, "config.yaml")
	appConfig, err := common.ParseConfig(configPath)
	if err != nil {
		slog.Error("parse config file error", "config_path", configPath, "err", err)
		panic(fmt.Errorf("parse config file error, config path: %q: %w", configPath, err))
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(func(c *gin.Context) {
		c.Header("Content-Type", "text/plain; charset=UTF-8")
	})
	metrics := app.MetricMiddleware()

	r.GET("/", metrics, app.HomeHandler())
	r.GET("/version", metrics, app.VersionHandler())
	r.GET("/remote", metrics, app.RemoteHandler())
	for owner, provider := range appConfig.CsvProviders {
		if handler, err := app.LocalHandler(configDir, provider); err != nil {
			slog.Error("register HTTP handler", "owner", owner, "err", err)
			panic(fmt.Errorf("register HTTP handler %q: %w", owner, err))
		} else {
			r.GET("/local/"+owner, metrics, handler)
		}
	}
	r.GET("/metrics", app.MetricHandler())

	ln, err := net.Listen("tcp", appConfig.BindAddress)
	if err != nil {
		slog.Error("listen", "bind_address", appConfig.BindAddress, "err", err)
		panic(fmt.Errorf("listen on %s: %w", appConfig.BindAddress, err))
	}
	slog.Info("start HTTP server success", "bind_address", appConfig.BindAddress)
	go func() {
		if err := r.RunListener(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("serve HTTP", "err", err)
		}
	}()

	sigCh := make(chan os.Signal)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
}
