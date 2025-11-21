package main

import (
	"flag"
	"os"

	"github.com/fengtu957/frps_manager/internal/conf"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/env"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
)

var (
	name     = "frps-manager"
	version  = "v0.1.0"
	flagconf string
)

func init() {
	flag.StringVar(&flagconf, "conf", "./configs", "配置文件目录，例如 -conf ./configs")
}

func newApp(logger log.Logger, hs *kratoshttp.Server) *kratos.App {
	return kratos.New(
		kratos.Name(name),
		kratos.Version(version),
		kratos.Logger(logger),
		kratos.Server(hs),
	)
}

func main() {
	flag.Parse()

	logger := log.With(
		log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
		"service.name", name,
		"service.version", version,
	)

	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
			env.NewSource(),
		),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		log.Fatal(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		log.Fatal(err)
	}

	app, err := initApp(&bc, logger)
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
