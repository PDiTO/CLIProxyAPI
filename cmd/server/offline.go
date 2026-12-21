package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/buildinfo"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/cmd"
)

// init handles the offline flags before main runs, so plugin bootstrap and
// other startup side effects never happen for them. Go runs init functions in
// file name order, so main.go sets the build info first.
func init() {
	if handled, code := runOfflineCommand(os.Args[1:], os.Stdout, os.Stderr); handled {
		os.Exit(code)
	}
}

// Handle offline flags before plugin bootstrap or any other startup side effect.
func runOfflineCommand(args []string, stdout, stderr io.Writer) (bool, int) {
	flags := flag.NewFlagSet("offline", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	opts := newDiscardServerFlagPointers()
	registerServerFlags(flags, opts)
	capabilities := flags.Bool("capabilities", false, "Print offline capabilities")
	if !argvEnablesBoolFlagWithSet(flags, args, "capabilities") && !argvEnablesBoolFlagWithSet(flags, args, "check-config") {
		return false, 0
	}
	if errParse := flags.Parse(args); errParse != nil || flags.NArg() != 0 {
		fmt.Fprintln(stderr, "invalid offline command arguments")
		return true, 2
	}
	if *opts.checkConfig {
		return true, cmd.RunOfflineCheckConfig(*opts.configPath, stdout, stderr)
	}
	if !*capabilities {
		return false, 0
	}
	doc := ojson.NewDocString(`{}`)
	_ = doc.Set("schema_version", 1)
	_ = doc.Set("version", buildinfo.Version)
	_ = doc.Set("commit", buildinfo.Commit)
	_ = doc.Set("config_check", true)
	_ = doc.Set("routing_status_path", "/v8/management/routing/status")
	_ = doc.Set("routing_strategies", []string{"round-robin", "weighted-round-robin", "fill-first", "soonest-reset-first"})
	_ = doc.Set("safe_drain", true)
	_ = doc.Set("drain_schema_version", 1)
	_ = doc.Set("drain_status_path", "/v8/management/server/drain")
	_ = doc.Set("drain_tool_hand_off", true)
	fmt.Fprintln(stdout, doc.String())
	return true, 0
}
