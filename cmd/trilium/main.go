// Command trilium works with Trilium Notes through its ETAPI.
package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"time"

	"github.com/oyasmi/trilium-cli/internal/cli"
)

// Set by the build (see Makefile and .goreleaser.yaml).
var (
	version = "dev"
	commit  = ""
)

func buildVersion() (ver, rev string) {
	ver, rev = version, commit
	if ver != "dev" && rev != "" {
		return ver, rev
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ver, rev
	}
	if ver == "dev" && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		ver = strings.TrimPrefix(bi.Main.Version, "v")
	}
	if rev == "" {
		var dirty bool
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
				if len(rev) > 7 {
					rev = rev[:7]
				}
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
		if rev != "" && dirty {
			rev += "-dirty"
		}
	}
	return ver, rev
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	ver, rev := buildVersion()
	rt := &cli.Runtime{
		Stdin:       os.Stdin,
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
		Getenv:      os.Getenv,
		Now:         time.Now,
		Loc:         time.Local,
		Version:     ver,
		Commit:      rev,
		WriteFile:   func(name string, data []byte) error { return os.WriteFile(name, data, 0o644) },
		WriteStream: cli.WriteFileAtomic,
	}
	code := cli.Execute(ctx, rt, os.Args[1:])
	stop()
	os.Exit(code)
}
