// Command did is the matching service runtime.
//
//	did serve
//
// brings up the server side of a dating service: accounts, profiles,
// photographs, discovery, mutual matching and messaging. An AI provider is
// optional — attached, it replaces filtering with semantic search and the
// swipe pile with recommendation; absent, everything still works.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/keix/did/internal/server"
	"github.com/keix/did/internal/storage/local"
)

// version is stamped at build time:
//
//	go build -ldflags "-X main.version=$(git describe --tags --always)"
var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "did: "+err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}

	switch args[0] {
	case "serve":
		return serve(args[1:])
	case "version":
		fmt.Println("did " + version)
		return nil
	case "help", "-h", "--help":
		usage()
		return nil
	default:
		return fmt.Errorf("unknown command %q — try `did help`", args[0])
	}
}

func serve(args []string) error {
	fs := flag.NewFlagSet("did serve", flag.ContinueOnError)
	addr := fs.String("addr", envOr("DID_ADDR", ":8080"), "address to listen on")
	debug := fs.Bool("debug", false, "log at debug level")
	if err := fs.Parse(args); err != nil {
		return err
	}

	level := slog.LevelInfo
	if *debug {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	// TODO(server): configuration is hardcoded here -- docs/TODO.md
	//
	// Fixed for now: photographs go in ./media and did serves them itself.
	// Everything that will become configuration — the root, the public
	// address, which driver — is in these three lines and nowhere else.
	store := &local.Store{
		Root:    mediaRoot,
		BaseURL: "http://" + publicHost(*addr) + server.MediaPrefix,
	}
	log.Warn("media stored locally; URLs are unsigned and do not expire",
		"root", store.Root, "base", store.BaseURL)

	// SIGINT and SIGTERM cancel the context; the server drains on the way out.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return server.New(server.Config{Addr: *addr, Log: log, Media: store}).Run(ctx)
}

// mediaRoot is where the local driver keeps objects, relative to the working
// directory.
const mediaRoot = "media"

// publicHost turns a listen address into something a client can resolve. A
// bare port means every interface, which is not a host name.
func publicHost(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return net.JoinHostPort(host, port)
}

func usage() {
	fmt.Print(`did — Dating Intelligence Daemon

usage:
  did serve [-addr :8080] [-debug]   run the service
  did version                        print the version
  did help                           this

environment:
  DID_ADDR         default listen address
  DID_DATABASE_URL PostgreSQL connection string
`)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
