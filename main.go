package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nilotpaul/kokoro-connect/tcpserver"
)

func main() {
	server := tcpserver.New(3000)

	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := server.Start(); err != nil {
			log.Fatal(err)
		}
	}()

	<-sigch
	log.Fatal(server.Stop())
	time.Sleep(time.Second * 5)
}
