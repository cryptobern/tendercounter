// package main implements a basic replicated counter running on CometBFT.
package main

import (
	"flag"
	"fmt"
	abciserver "github.com/cometbft/cometbft/abci/server"
	"os"
	"os/signal"
	"syscall"

	cmtlog "github.com/cometbft/cometbft/libs/log"
)

var bindAddress string

func init() {
	flag.StringVar(&bindAddress, "bind", "tcp://127.0.0.1:26658", "Address to which to bind. Can be of the form tcp:// for IP, or unix:// for socket.")
}

func main() {
	flag.Parse()

	app := NewCounterApplication()
	logger := cmtlog.NewTMLogger(cmtlog.NewSyncWriter(os.Stdout))

	server := abciserver.NewSocketServer(bindAddress, app)
	server.SetLogger(logger)

	logger.Info("Starting Tendercounter", "bindAddress", bindAddress)

	if err := server.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "error starting ABCI server: %v", err)

		os.Exit(1)
	}
	defer server.Stop()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
}
