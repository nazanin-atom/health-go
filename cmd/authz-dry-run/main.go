package main

import (
	"flag"
	"fmt"
	"os"

	"app/internal/authzdryrun"
)

func main() {
	flags := flag.NewFlagSet("authz-dry-run", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	legacyPath := flags.String("legacy", "", "path to a legacy permission-export JSON snapshot")
	targetPath := flags.String("target", "", "path to a health-go account-export JSON snapshot")
	dryRun := flags.Bool("dry-run", false, "required: compare snapshots without applying changes")
	if err := flags.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if !*dryRun {
		fatal("--dry-run is required; this command has no apply mode")
	}
	if flags.NArg() != 0 {
		fatal("unexpected positional arguments")
	}
	if *legacyPath == "" || *targetPath == "" {
		fatal("both --legacy and --target JSON snapshot paths are required")
	}

	legacy, err := readSnapshot(*legacyPath)
	if err != nil {
		fatal("legacy snapshot: " + err.Error())
	}
	target, err := readSnapshot(*targetPath)
	if err != nil {
		fatal("target snapshot: " + err.Error())
	}

	report := authzdryrun.Compare(legacy, target)
	if err := authzdryrun.EncodeReport(os.Stdout, report); err != nil {
		fatal("write report: " + err.Error())
	}
}

func readSnapshot(path string) (authzdryrun.Snapshot, error) {
	file, err := os.Open(path)
	if err != nil {
		return authzdryrun.Snapshot{}, err
	}
	defer file.Close()
	return authzdryrun.DecodeSnapshot(file)
}

func fatal(message string) {
	fmt.Fprintln(os.Stderr, "authz-dry-run:", message)
	os.Exit(2)
}
