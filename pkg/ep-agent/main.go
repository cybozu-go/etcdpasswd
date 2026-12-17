package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/cybozu-go/etcdutil"
	"golang.org/x/sync/errgroup"
	"sigs.k8s.io/yaml"

	"github.com/cybozu-go/etcdpasswd"
	"github.com/cybozu-go/etcdpasswd/agent"
	"github.com/cybozu-go/etcdpasswd/syncer"
)

var (
	flgConfigPath = flag.String("config", "/etc/etcdpasswd/config.yml", "configuration file path")
	flgSyncer     = flag.String("syncer", "os", "user sync driver [os,dummy]")
	flgVersion    = flag.Bool("version", false, "version")
)

type agentConfig struct {
	*etcdutil.Config
	KeepSupplementaryGroups bool `json:"keep-supplementary-groups"`
}

func loadConfig(p string) (*agentConfig, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}

	cfg := &agentConfig{Config: etcdpasswd.NewEtcdConfig()}
	err = yaml.Unmarshal(b, cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func main() {
	flag.Parse()

	if *flgVersion {
		fmt.Println(etcdpasswd.Version)
		os.Exit(0)
	}

	// Logs are always written to stderr in JSON format.
	// Log files are managed by systemd-journald.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))

	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

// run runs ep-agent until it receives SIGINT or SIGTERM, or until it fails.
// It returns nil if ep-agent is stopped by a signal.
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig(*flgConfigPath)
	if err != nil {
		return err
	}

	etcd, err := etcdutil.NewClient(cfg.Config)
	if err != nil {
		return err
	}
	defer etcd.Close()

	var sc etcdpasswd.Syncer
	switch *flgSyncer {
	case "os":
		sc = syncer.UbuntuSyncer{}
	case "dummy":
		sc = syncer.NewDummySyncer()
	default:
		return errors.New("no such syncer: " + *flgSyncer)
	}

	a := &agent.Agent{Client: etcd, Syncer: sc, KeepSupplementaryGroups: cfg.KeepSupplementaryGroups}
	if err := runAgent(ctx, a); err != nil {
		return err
	}

	slog.Info("stopped", "cause", context.Cause(ctx))
	return nil
}

// runAgent runs the watcher and the updater of a until ctx is canceled or either of them fails.
// If one of them fails, the other is canceled, and runAgent waits for both of them to finish.
// It returns nil if they are stopped by the cancellation of ctx.
func runAgent(ctx context.Context, a *agent.Agent) error {
	g, ctx := errgroup.WithContext(ctx)
	updateCh := make(chan struct{}, 1)
	g.Go(func() error {
		return checkStopped(ctx, "watcher", a.StartWatching(ctx, updateCh))
	})
	g.Go(func() error {
		return checkStopped(ctx, "updater", a.StartUpdater(ctx, updateCh))
	})
	return g.Wait()
}

// checkStopped checks err returned from the watcher or the updater named name.
//
// An error caused by the cancellation of ctx is not a failure, so it is converted to nil.
// This makes errgroup return the actual failure even if the failure races with the
// cancellation by a signal.
//
// Returning before ctx is canceled is a failure even if err is nil, because errgroup
// cancels the other goroutine only when a goroutine returns a non-nil error.
func checkStopped(ctx context.Context, name string, err error) error {
	if ctx.Err() != nil && errors.Is(err, context.Canceled) {
		return nil
	}
	if ctx.Err() == nil && err == nil {
		return fmt.Errorf("%s stopped unexpectedly", name)
	}
	return err
}
