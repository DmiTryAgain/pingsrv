package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/BurntSushi/toml"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/namsral/flag"
	"github.com/vmkteam/embedlog"
	zm "github.com/vmkteam/zenrpc-middleware"
)

var (
	fs           = flag.NewFlagSetWithEnvPrefix(os.Args[0], "PINGSRV", 0)
	flConfigPath = fs.String("config", "local.toml", "Path to config file")
	flVerbose    = fs.Bool("verbose", false, "enable debug output")
	flJSONLogs   = fs.Bool("json", false, "enable json output")
	flDev        = fs.Bool("dev", false, "enable dev mode")
	cfg          Config
)

type Config struct {
	Host string
	Port string
}

func main() {
	flag.DefaultConfigFlagname = "config.flag"
	exitOnError(fs.Parse(os.Args[1:]))

	// read config
	if _, err := toml.DecodeFile(*flConfigPath, &cfg); err != nil {
		exitOnError(err)
	}

	// setup logger
	sl, ctx := embedlog.NewLogger(*flVerbose, *flJSONLogs), context.Background()
	if *flDev {
		sl = embedlog.NewDevLogger()
	}
	slog.SetDefault(sl.Log()) // set default logger

	listenAddress := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	sl.Print(ctx, "starting http listener", "address", listenAddress)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.PUT, echo.POST, echo.DELETE},
	}))
	e.Use(zm.EchoIPContext())
	e.GET("/status", func(c echo.Context) error {
		return c.String(http.StatusOK, "OK")
	})

	sl.Print(ctx, "start application")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := e.Start(listenAddress); err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				return
			}

			sl.Error(ctx, "start echo", "err", err)
			quit <- os.Interrupt
		}
	}()

	<-quit
	sl.Printf("shutting down ...")
	if err := e.Shutdown(ctx); err != nil {
		sl.Error(ctx, "shutting down echo", "err", err)
	}
}

// exitOnError calls os.Exit if err wasn't nil.
func exitOnError(err error) {
	if err != nil {
		//nolint:sloglint
		slog.Error(err.Error())
		os.Exit(1)
	}
}
