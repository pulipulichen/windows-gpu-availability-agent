package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var pciPrefix = regexp.MustCompile(\`^PCI\\\\VEN_[0-9A-F]{4}(&DEV_[0-9A-F]{4})?([&\\\\][A-Z0-9_&\\\\]+)?$\`)

type statusResponse struct {
	Status       string    \`json:"status"\`
	GPUAvailable bool      \`json:"gpuAvailable"\`
	Adapters     []adapter \`json:"adapters"\`
}

func main() {
	listen := flag.String("listen", "0.0.0.0:38080", "IPv4 address and port to listen on")
	gpuID := flag.String("gpu-id", "", "PCI GPU instance ID or prefix (for example PCI\\\\VEN_10DE&DEV_2204)")
	flag.Parse()
	selector := strings.ToUpper(strings.TrimSpace(*gpuID))
	if selector != "" && !pciPrefix.MatchString(selector) {
		log.Fatal("-gpu-id must be a PCI GPU instance ID or prefix")
	}
	if flag.NArg() != 0 {
		log.Fatal("unexpected positional arguments")
	}

	server := &http.Server{
		Addr:              *listen,
		Handler:           newHandler(selector),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    8 << 10,
	}
	log.Printf("Listening on %s", *listen)
	log.Fatal(server.ListenAndServe())
}

func newHandler(selector string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "running"})
	})

	statusHandler := func(w http.ResponseWriter, _ *http.Request) {
		adapters, err := probeAdapters(selector)
		result := statusResponse{Status: "missing_gpu", Adapters: adapters}
		code := http.StatusServiceUnavailable
		for _, gpu := range adapters {
			if gpu.Ready {
				result.Status = "ready"
				result.GPUAvailable = true
				code = http.StatusOK
				break
			}
		}
		if err != nil {
			log.Printf("GPU probe: %v", err)
			if !result.GPUAvailable {
				result.Status = "probe_error"
			}
		}
		writeJSON(w, code, result)
	}

	// The root URL is a convenient browser entry point; keep /status as the
	// explicit API endpoint. Both expose the same GPU availability payload.
	mux.HandleFunc("GET /{$}", statusHandler)
	mux.HandleFunc("GET /status", statusHandler)
	return mux
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("Writing response: %v", err)
	}
}
