package main

import (
	"fmt"
	"os"
	"time"

	"github.com/alecthomas/kong"
	"github.com/dl-alexandre/cli-template/internal/cli"
	fleetcmd "github.com/dl-alexandre/cli-template/internal/fleetcmd"
	"github.com/dl-alexandre/cli-tools/cache"
	cliver "github.com/dl-alexandre/cli-tools/version"
)

var (
	version   = "dev"
	gitCommit = "unknown"
	buildTime = "unknown"
)

func main() {
	(fleetcmd.Config{
		Name: "cli-template", Version: version, Repository: "dl-alexandre/cli-template",
		Model: func() any { return &cli.CLI{} },
	}).Start()

	// Set version info in cli-tools
	cliver.Version = version
	cliver.GitCommit = gitCommit
	cliver.BuildTime = buildTime
	cliver.BinaryName = "cli-template"

	var c cli.CLI
	ctx := fleetcmd.Parse(&c,
		kong.Name("cli-template"),
		kong.Description("Production-ready Go CLI template with Kong, Viper, caching, and GoReleaser"),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
		}),
		kong.Vars{
			"version": version,
		},
	)

	if ctx.Command() == "version" {
		fmt.Printf("cli-template %s (commit: %s) built %s\n", cliver.Version, cliver.GitCommit, cliver.BuildTime)
		os.Exit(0)
	}

	// Run auto-update check in background (after initialization)
	// This runs asynchronously and won't block the main command
	go func() {
		// Small delay to not interfere with command output
		time.Sleep(100 * time.Millisecond)

		// Use a minimal cache for update checks
		updateCache := cache.New(cache.DefaultDir("cli-template"), 24*time.Hour)
		cli.AutoUpdateCheck(updateCache)
	}()

	if err := ctx.Run(&c.Globals); err != nil {
		fleetcmd.Report(err, fleetcmd.MachineOutput(os.Args[1:], true))
		os.Exit(1)
	}
}
