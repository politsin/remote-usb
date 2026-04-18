package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"remote-usb/internal/client"
)

func main() {
	serverURL := flag.String("server", "http://127.0.0.1:82", "remote-usb agent URL")
	timeout := flag.Duration("timeout", 20*time.Second, "operation timeout")
	flag.Parse()

	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	c := client.New(*serverURL)

	switch flag.Arg(0) {
	case "list":
		devices, err := c.List(ctx)
		if err != nil {
			log.Fatal(err)
		}
		printDevices(devices)
	case "attach":
		if flag.NArg() < 2 {
			log.Fatal("attach requires busid")
		}
		if err := c.Attach(ctx, flag.Arg(1)); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("attached %s via %s\n", flag.Arg(1), *serverURL)
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  remote-usb-client -server http://orange-pi:82 list")
	fmt.Fprintln(os.Stderr, "  remote-usb-client -server http://orange-pi:82 attach <busid>")
}
