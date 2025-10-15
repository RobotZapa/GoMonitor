package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-ping/ping"
)

// PingResult represents JSON output for ping data
type PingResult struct {
	Host        string  `json:"host"`
	Alive       bool    `json:"alive"`
	PacketsSent int     `json:"packets_sent"`
	PacketsRecv int     `json:"packets_recv"`
	PacketLoss  float64 `json:"packet_loss"`
	AvgRTT      string  `json:"avg_rtt"`
	Error       string  `json:"error,omitempty"`
	LastChecked string  `json:"last_checked"`
}

var (
	results = make(map[string]PingResult)
	mu      sync.RWMutex
)

func main() {
	port := flag.Int("port", 8080, "Port to listen on")
	hostlist := flag.String("hosts", "8.8.8.8,1.1.1.1", "Comma-separated list of hosts to ping")
	interval := flag.Int("interval", 10, "Seconds between ping rounds")
	flag.Parse()

	addr := fmt.Sprintf(":%d", *port)
	hosts := splitHosts(*hostlist)
	if len(hosts) == 0 {
		log.Fatal("No hosts provided. Use -hosts flag, e.g., -hosts=\"8.8.8.8,1.1.1.1\"")
	}

	// Start background ping loops for each host
	for _, h := range hosts {
		go continuousPing(h, time.Duration(*interval)*time.Second)
	}

	// Serve results as JSON
	http.Handle("/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mu.RLock()
		defer mu.RUnlock()
		json.NewEncoder(w).Encode(results)
	})

	log.Printf("Starting ping server on http://localhost%s ...", addr)
	log.Printf("Pinging hosts: %v every %d seconds", hosts, *interval)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// continuousPing periodically pings a host and updates the global results
func continuousPing(host string, interval time.Duration) {
	for {
		res := pingHost(host)
		mu.Lock()
		results[host] = res
		mu.Unlock()
		time.Sleep(interval)
	}
}

// pingHost performs a single ping and returns the result
func pingHost(host string) PingResult {
	pinger, err := ping.NewPinger(host)
	if err != nil {
		return PingResult{Host: host, Alive: false, Error: fmt.Sprintf("Failed to create pinger: %v", err), LastChecked: time.Now().Format(time.RFC3339)}
	}

	pinger.Count = 3
	pinger.Timeout = 5 * time.Second
	pinger.SetPrivileged(true)

	if err := pinger.Run(); err != nil {
		return PingResult{Host: host, Alive: false, Error: fmt.Sprintf("Ping error: %v", err), LastChecked: time.Now().Format(time.RFC3339)}
	}

	stats := pinger.Statistics()
	return PingResult{
		Host:        host,
		Alive:       stats.PacketsRecv > 0,
		PacketsSent: stats.PacketsSent,
		PacketsRecv: stats.PacketsRecv,
		PacketLoss:  stats.PacketLoss,
		AvgRTT:      stats.AvgRtt.String(),
		LastChecked: time.Now().Format(time.RFC3339),
	}
}

// splitHosts parses a comma-separated list into clean hostnames
func splitHosts(list string) []string {
	parts := strings.Split(list, ",")
	var hosts []string
	for _, h := range parts {
		if trimmed := strings.TrimSpace(h); trimmed != "" {
			hosts = append(hosts, trimmed)
		}
	}
	return hosts
}
