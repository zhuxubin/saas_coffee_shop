package main

import (
	"flag"
	"fmt"
	"os"

	"doppio/server/internal/app"
	"doppio/server/internal/config"

	"github.com/zeromicro/go-zero/core/conf"
)

var configFile = flag.String("f", "etc/coffee-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	instance, err := app.New(c)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init app: %v\n", err)
		os.Exit(1)
	}
	defer instance.Close()

	fmt.Printf("Starting coffee-api at %s:%d...\n", c.Host, c.Port)
	instance.Server.Start()
}
