package main

import (
	"context"
	"expvar"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/http/pprof"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	rtr "github.com/wkedz/routerdemo/router"
)

func main() {
	httpAddr := flag.String("http", ":8080", "HTTP address for expvar/pprof")
	n := flag.Int("n", 100, "number of packets to process (demo)")
	flag.Parse()

	// Context canceled on Ctrl+C / SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// HTTP diagnostics server (expvar + pprof)
	mux := http.NewServeMux()
	mux.Handle("/debug/vars", expvar.Handler())
	srv := &http.Server{Addr: *httpAddr, Handler: mux}
	// Register pprof handlers explicitly because we are NOT using DefaultServeMux.
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	go func() {
		log.Printf("diag listening on %s", *httpAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("diag server error: %v", err)
		}
	}()

	r := rtr.New()
	rand.Seed(time.Now().UnixNano())

	// Process demo traffic; abort early on Ctrl+C
LOOP:
	for i := 0; i < *n; i++ {
		select {
		case <-ctx.Done():
			log.Printf("interrupt received: stopping packet processing")
			break LOOP
		default:
		}
		pkt := rtr.Packet{
			Src:   uint32(rand.Intn(0xFFFFFF00)),
			Dst:   uint32(rand.Intn(0xFFFFFF00)),
			Port:  uint16(rand.Intn(65535)),
			Proto: 6,
			Len:   uint32(60 + rand.Intn(1400)),
		}
		res, err := r.Process(pkt)
		if err != nil {
			log.Printf("process error: %v", err)
			continue
		}
		if i%50 == 0 {
			fmt.Printf("pkt %d -> action=%v\n", i, res.Action)
		}
	}

	if ctx.Err() == nil {
		log.Printf("processing done. Explore metrics at http://%s/debug/vars (Ctrl+C to exit)", trimHost(*httpAddr))
		<-ctx.Done() // keep running until Ctrl+C
	}

	// Graceful shutdown with timeout
	log.Printf("shutting down HTTP server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
	log.Printf("bye")
}

func trimHost(addr string) string {
	if len(addr) > 0 && addr[0] == ':' {
		return "localhost" + addr
	}
	return addr
}
