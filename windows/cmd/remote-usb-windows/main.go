package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"remote-usb-windows/internal/config"
	"remote-usb-windows/internal/runtime"
)

func main() {
	envPath := flag.String("env", ".env", "path to .env file")
	timeout := flag.Duration("timeout", 30*time.Second, "command timeout")
	flag.Parse()

	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}

	cfg, err := config.Load(*envPath)
	if err != nil {
		log.Fatal(err)
	}

	service := runtime.NewService(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	switch flag.Arg(0) {
	case "list":
		response, err := service.List(ctx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("server: %s\n", cfg.ServerURL)
		fmt.Printf("usbip port: %d\n", response.Server.USBIPPort)
		for _, device := range response.Devices {
			fmt.Printf("%s  %s:%s  %s  shared=%t\n", device.BusID, device.VendorID, device.ProductID, device.Description, device.Shared)
		}
	case "attach":
		if flag.NArg() < 2 {
			log.Fatal("attach requires busid")
		}
		response, err := service.Attach(ctx, flag.Arg(1))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("attached %s via %s:%d\n", response.Attach.BusID, response.Attach.Host, response.Attach.Port)
	case "release":
		if flag.NArg() < 2 {
			log.Fatal("release requires busid")
		}
		if err := service.Release(ctx, flag.Arg(1)); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("released %s\n", flag.Arg(1))
	case "hold":
		if flag.NArg() < 2 {
			log.Fatal("hold requires busid")
		}
		if err := service.Hold(context.Background(), flag.Arg(1)); err != nil {
			log.Fatal(err)
		}
	case "serve":
		busIDs := flag.Args()[1:]
		if len(busIDs) == 0 {
			busIDs = cfg.ManagedBusIDs
		}
		if err := service.Serve(context.Background(), busIDs); err != nil {
			log.Fatal(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  remote-usb-windows -env .env list")
	fmt.Fprintln(os.Stderr, "  remote-usb-windows -env .env attach <busid>")
	fmt.Fprintln(os.Stderr, "  remote-usb-windows -env .env release <busid>")
	fmt.Fprintln(os.Stderr, "  remote-usb-windows -env .env hold <busid>")
	fmt.Fprintln(os.Stderr, "  remote-usb-windows -env .env serve [busid...]")
}
