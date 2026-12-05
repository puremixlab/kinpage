package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"windows/internal/remoteworkspace"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8781", "address to listen on")
	certificate := flag.String("tls-cert", "", "PEM certificate chain (optional behind an HTTPS reverse proxy)")
	key := flag.String("tls-key", "", "PEM private key")
	flag.Parse()
	if (*certificate == "") != (*key == "") {
		log.Fatal("provide both -tls-cert and -tls-key")
	}
	if *certificate == "" {
		host, _, err := net.SplitHostPort(*listen)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			log.Fatal("TLS is required for a non-loopback listen address")
		}
	}

	relay := remoteworkspace.NewRelay()
	defer relay.Close()
	server := &http.Server{
		Addr: *listen, Handler: relay, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second,
		IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		relay.Close()
		_ = server.Close()
	}()
	log.Printf("Kinpage relay listening on %s", *listen)
	var err error
	if *certificate == "" {
		err = server.ListenAndServe()
	} else {
		err = server.ListenAndServeTLS(*certificate, *key)
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
