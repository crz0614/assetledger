package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/crz0614/assetledger/internal/audit"
	"github.com/crz0614/assetledger/internal/ledger"
	"github.com/crz0614/assetledger/internal/model"
	"github.com/crz0614/assetledger/internal/report"
	"github.com/crz0614/assetledger/internal/server"
)

const usage = `AssetLedger — offline commercial-licensing auditor for web & design deliveries

Usage:
  assetledger scan <path|zip|url> [flags]
  assetledger ledger init [--ledger assetledger.ledger.json]
  assetledger ledger approve <file> --license "..." [--note "..."] [--ledger file]
  assetledger serve [--addr 127.0.0.1:8787]
  assetledger version

Scan flags:
  --format text|json|md|html   Output format (default text)
  --out <file>                 Write report to file
  --ledger <file>              Rights ledger (default assetledger.ledger.json)
  --brand <name>               White-label brand on the certificate
  --client <name>              Client name on the certificate
  --lang en|zh|bilingual       Report language (default bilingual)
  --strict                     Exit 2 if any no_redistribution or source_unknown finding exists
`

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 1
	}
	switch args[0] {
	case "scan":
		return runScan(args[1:], stdout, stderr)
	case "ledger":
		return runLedger(args[1:], stdout, stderr)
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "assetledger %s\n", audit.Version)
		return 0
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
		return 1
	}
}

func runScan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "text", "text|json|md|html")
	out := fs.String("out", "", "output file")
	led := fs.String("ledger", ledger.DefaultPath, "ledger path")
	brand := fs.String("brand", "AssetLedger", "white-label brand")
	client := fs.String("client", "", "client name")
	lang := fs.String("lang", "bilingual", "en|zh|bilingual")
	strict := fs.Bool("strict", false, "fail on source_unknown as well")
	if err := fs.Parse(permute(args, map[string]bool{"strict": true})); err != nil {
		return 1
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "scan requires a path, zip, or url")
		return 1
	}
	target := fs.Arg(0)
	rep, err := audit.Scan(model.ScanOptions{
		Target:     target,
		LedgerPath: *led,
		Brand:      *brand,
		Client:     *client,
		Lang:       *lang,
		Strict:     *strict,
	})
	if err != nil {
		fmt.Fprintf(stderr, "scan failed: %v\n", err)
		return 1
	}
	data, _, err := report.Render(rep, *format)
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	if *out != "" {
		if err := os.WriteFile(*out, data, 0o644); err != nil {
			fmt.Fprintf(stderr, "write %s: %v\n", *out, err)
			return 1
		}
	} else {
		_, _ = stdout.Write(data)
		if len(data) == 0 || data[len(data)-1] != '\n' {
			fmt.Fprintln(stdout)
		}
	}
	if model.Blocking(rep.Findings, *strict) {
		return 2
	}
	return 0
}

func runLedger(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "ledger requires init or approve")
		return 1
	}
	switch args[0] {
	case "init":
		fs := flag.NewFlagSet("ledger init", flag.ContinueOnError)
		fs.SetOutput(stderr)
		led := fs.String("ledger", ledger.DefaultPath, "ledger path")
		if err := fs.Parse(args[1:]); err != nil {
			return 1
		}
		if err := ledger.Init(*led); err != nil {
			fmt.Fprintf(stderr, "%v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "initialized %s\n", *led)
		return 0
	case "approve":
		fs := flag.NewFlagSet("ledger approve", flag.ContinueOnError)
		fs.SetOutput(stderr)
		led := fs.String("ledger", ledger.DefaultPath, "ledger path")
		note := fs.String("note", "", "approval note")
		license := fs.String("license", "", "license grant")
		if err := fs.Parse(permute(args[1:], nil)); err != nil {
			return 1
		}
		if fs.NArg() < 1 {
			fmt.Fprintln(stderr, "ledger approve requires a file")
			return 1
		}
		rec, err := ledger.Approve(*led, fs.Arg(0), *note, *license)
		if err != nil {
			fmt.Fprintf(stderr, "%v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "approved %s\nsha256 %s\nbucket %s\n", rec.Path, rec.SHA256, rec.Bucket)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown ledger command %q\n", args[0])
		return 1
	}
}

func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", "127.0.0.1:8787", "listen address")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	fmt.Fprintf(stdout, "AssetLedger UI http://%s\n", *addr)
	if err := server.ListenAndServe(*addr); err != nil {
		fmt.Fprintf(stderr, "serve failed: %v\n", err)
		return 1
	}
	return 0
}

// permute moves flags ahead of positional arguments so
// `scan ./pkg --format json` works with the standard flag parser.
func permute(args []string, boolFlags map[string]bool) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			name := strings.TrimLeft(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
			} else if boolFlags[name] {
				continue
			} else if i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}
