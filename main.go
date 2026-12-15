// Command tesda-utpras-program-registration helps a private TVET centre in the
// Philippines assemble one programme registration packet for TESDA's Unified
// TVET Program Registration and Accreditation System (UTPRAS), and answers the
// three questions that stall the application:
//
//   - does the shop hold the tools, equipment and materials the Training
//     Regulation asks for, at the quantities and the per-trainee ratios it
//     prints, for the class size being applied for;
//   - does every trainer's National TVET Trainers Certificate cover the
//     application date AND the whole of the programme as applied for;
//   - is every document on the list gathered.
//
// It holds NO Training Regulation content. A TR is a published document per
// qualification, and its units of competency, tools and equipment list and
// trainer qualifications are specific to it. The centre loads the TR it is
// registering against, from its own copy, citing where each line is printed.
// The engine is this tool's contribution; the regulatory content is not.
//
// It is one binary with no dependencies outside the Go standard library. It
// serves a small web interface on the loopback address and stores everything in
// a plain JSON file on the same machine. It makes no outbound network
// connection of any kind: no telemetry, no update check, and no connection to
// any TESDA system. It submits nothing and it registers nothing.
package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

//go:embed web trdata
var files embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on; loopback only unless you deliberately change it")
	data := flag.String("data", "./tesda-utpras-program-registration-data.json", "path to the local data file")
	flag.Parse()

	if err := run(*addr, *data); err != nil {
		log.Fatalf("tesda-utpras-program-registration: %v", err)
	}
}

func run(addr, data string) error {
	store, err := OpenStore(data)
	if err != nil {
		return err
	}

	ui, err := fs.Sub(files, "web")
	if err != nil {
		return fmt.Errorf("could not open the embedded interface: %w", err)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("could not listen on %s: %w", addr, err)
	}

	server := &http.Server{
		Handler:           NewServer(store, ui, files),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	out := log.New(os.Stdout, "", 0)
	out.Printf("TESDA UTPRAS program registration assistant")
	out.Printf("  open      http://%s", listener.Addr().String())
	out.Printf("  data file %s", store.Path())
	out.Printf("  no TR content ships with this tool: load the Training Regulation you are registering against")
	out.Printf("  offline   nothing is sent anywhere; stop with Ctrl-C")

	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
