package main

import (
	"go-web-crawler/cmd"
	"log"
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"

	"github.com/grafana/pyroscope-go"
)

func main() {
	runtime.SetMutexProfileFraction(1) // Report every mutex contention event
	runtime.SetBlockProfileRate(1)     // Report every blocking event
	_, err := pyroscope.Start(pyroscope.Config{
		ApplicationName: "go-web-crawler",
		ServerAddress:   "http://localhost:4040",
		ProfileTypes: []pyroscope.ProfileType{
			pyroscope.ProfileCPU,
			pyroscope.ProfileInuseObjects,
			pyroscope.ProfileAllocObjects,
			pyroscope.ProfileInuseSpace,
			pyroscope.ProfileAllocSpace,
			pyroscope.ProfileGoroutines,
			pyroscope.ProfileMutexCount,
			pyroscope.ProfileMutexDuration,
			pyroscope.ProfileBlockCount,
			pyroscope.ProfileBlockDuration,
		},
	})

	if err != nil {
		log.Printf("Failed to start Pyroscope profiling: %v", err)
	} else {
		slog.Info("Pyroscope profiling started with maximum data collection", "server", "http://localhost:4040")
		slog.Info("Profiling includes: CPU, memory, goroutines, mutex contention, and blocking operations")
	}

	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	slog.Info("Starting go-web-crawler")
	cmd.Execute()
	slog.Info("go-web-crawler finished")
}
