package main

import (
	"flag"
	"log"
	"net/http"

	"remote-usb/internal/server"
)

func main() {
	listenAddr := flag.String("listen", ":82", "HTTP listen address")
	advertiseHost := flag.String("advertise-host", "", "host advertised to remote attach clients")
	usbipPort := flag.Int("usbip-port", 3240, "USB/IP daemon port exposed to clients")
	flag.Parse()

	srv := &http.Server{
		Addr: *listenAddr,
		Handler: server.New(server.Options{
			AdvertiseHost: *advertiseHost,
			USBIPPort:     *usbipPort,
		}).Handler(),
	}

	log.Printf("remote-usb-agent listening on %s", *listenAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
