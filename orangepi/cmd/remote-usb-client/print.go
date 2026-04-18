package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"remote-usb/internal/protocol"
)

func printDevices(devices []protocol.Device) {
	w := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "BUSID\tVID:PID\tDESCRIPTION")
	for _, d := range devices {
		fmt.Fprintf(w, "%s\t%s:%s\t%s\n", d.BusID, d.VendorID, d.ProductID, d.Description)
	}
	_ = w.Flush()
}
