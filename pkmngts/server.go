package pkmngts

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
)

var (
	active *relay
	cancel context.CancelFunc
	lock   sync.RWMutex
)

// Start sets up the relay if <pokemonGTS> names an upstream; without one the package does nothing.
func Start(config common.Config, mail Mailer) {
	Stop()
	cfg := config.PokemonGTS
	if cfg.Upstream == "" {
		return
	}
	upstream, err := url.Parse(cfg.Upstream)
	if err != nil || (upstream.Scheme != "http" && upstream.Scheme != "https") || upstream.Host == "" {
		logging.Error("PKGTS", "<pokemonGTS><upstream> must be an http:// or https:// URL")
		return
	}
	store, err := openStore(database.URL(config))
	if err != nil {
		logging.Error("PKGTS", "Database:", err)
		return
	}
	interval := time.Duration(cfg.PollMinutes) * time.Minute
	if interval <= 0 {
		interval = 15 * time.Minute
	}

	r := newRelay(upstream, store, mail)
	if cfg.DNS != "" {
		r.useDNS(cfg.DNS)
	}
	ctx, stop := context.WithCancel(context.Background())
	lock.Lock()
	active, cancel = r, stop
	lock.Unlock()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				r.poll(ctx, time.Second) // one player a second, to go easy on the upstream
			}
		}
	}()
}

// Stop ends the trade polling.
func Stop() {
	lock.Lock()
	defer lock.Unlock()
	if cancel != nil {
		cancel()
	}
	active, cancel = nil, nil
}

// Match reports whether the relay is on and takes this request.
func Match(r *http.Request) bool {
	lock.RLock()
	defer lock.RUnlock()
	return active != nil && hostPattern.MatchString(r.Host) && strings.HasPrefix(r.URL.Path, "/pokemondpds/")
}

// Handler serves a request Match accepted.
func Handler(w http.ResponseWriter, r *http.Request) {
	lock.RLock()
	s := active
	lock.RUnlock()
	if s == nil {
		http.NotFound(w, r)
		return
	}
	s.ServeHTTP(w, r)
}
