// Command posh-act-compliance-box is a record-keeping aid for the Internal
// Committee of a small Indian employer under the Sexual Harassment of Women at
// Workplace (Prevention, Prohibition and Redressal) Act, 2013.
//
// It does four things. It checks whether the Internal Committee is properly
// constituted on a given day against the composition section 4 requires. It
// writes the three documents an employer has to be able to produce — the
// written order constituting the Committee, the policy, and the notice
// displayed at the workplace. It keeps a case register that counts the
// statutory clocks, of which the ninety-day inquiry period under section 11(4)
// is the one that matters most. And it compiles the figures for the annual
// report to the District Officer under sections 21 and 22.
//
// What it is not: it is not legal advice, it is not a lawyer, and it does not
// decide anything. Whether a complaint is made out, whether to extend a time
// limit, what action to recommend — those are the Committee's decisions and the
// Act gives them to nobody else. This counts days and keeps a register so that
// the Committee can spend its attention on the part that needs judgement.
//
// Every period and threshold it counts with is editable, and each is shown with
// the words "check current rules" beside it and the provision it comes from.
// The Act and the Rules have been amended before.
//
// On confidentiality. The register records case references and dates, not the
// names of the aggrieved woman, the respondent or the witnesses: the Committee
// keeps those in its own custody, because section 16 of the Act prohibits
// making them known. The tool holds everything in one JSON file on this
// machine, written readable only by the account that runs it, and makes no
// outbound network connection of any kind — no telemetry, no update check, no
// cloud. Whoever can read that file, and whoever holds the backup of it, can
// read the register: put it somewhere that matters. The duty under section 16
// is the employer's and the Committee's; a file mode is not a discharge of it.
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

//go:embed web
var webFiles embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on; loopback only unless you deliberately change it")
	data := flag.String("data", "./posh-act-compliance-box-data.json", "path to the local data file")
	flag.Parse()

	if err := run(*addr, *data); err != nil {
		log.Fatalf("posh-act-compliance-box: %v", err)
	}
}

func run(addr, data string) error {
	store, err := OpenStore(data)
	if err != nil {
		return err
	}

	ui, err := fs.Sub(webFiles, "web")
	if err != nil {
		return fmt.Errorf("could not open the embedded interface: %w", err)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("could not listen on %s: %w", addr, err)
	}

	server := &http.Server{
		Handler:           NewServer(store, ui),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	out := log.New(os.Stdout, "", 0)
	out.Printf("PoSH Act compliance box — Internal Committee record-keeping")
	out.Printf("  open      http://%s", listener.Addr().String())
	out.Printf("  data file %s", store.Path())
	out.Printf("  offline   nothing is sent anywhere; stop with Ctrl-C")
	out.Printf("  mind      that file is a confidential register — keep it where it belongs")

	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
