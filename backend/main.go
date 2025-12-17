package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type PingRequest struct {
	Target  string `json:"target"`
	Count   int    `json:"count"`
	Timeout int    `json:"timeout"`
}

type PingResponse struct {
	Sent     int     `json:"sent"`
	Received int     `json:"received"`
	Loss     float64 `json:"loss"`
	Min      float64 `json:"min"`
	Avg      float64 `json:"avg"`
	Max      float64 `json:"max"`
	Raw      string  `json:"raw"`
}

type TracerouteRequest struct {
	Target string `json:"target"`
}

type Hop struct {
	Hop    int     `json:"hop"`
	IP     string  `json:"ip"`
	TimeMs float64 `json:"time_ms"`
}

type TracerouteResponse struct {
	Hops []Hop  `json:"hops"`
	Raw  string `json:"raw"`
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req PingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Target == "" {
		http.Error(w, "Target is required", http.StatusBadRequest)
		return
	}

	if req.Count <= 0 {
		req.Count = 4
	}
	if req.Timeout <= 0 {
		req.Timeout = 10
	}

	// Execute ping command
	cmd := exec.Command("ping", "-c", strconv.Itoa(req.Count), "-W", strconv.Itoa(req.Timeout), req.Target)
	output, err := cmd.CombinedOutput()
	rawOutput := string(output)

	if err != nil {
		// Ping might fail but still return partial results
		log.Printf("Ping error: %v", err)
	}

	// Parse ping output
	response := parsePingOutput(rawOutput, req.Count)
	response.Raw = rawOutput

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func parsePingOutput(output string, count int) PingResponse {
	resp := PingResponse{
		Sent:     count,
		Received: 0,
		Loss:     100.0,
		Min:      0,
		Avg:      0,
		Max:      0,
	}

	// Pattern for ping statistics: "4 packets transmitted, 4 packets received, 0% packet loss"
	// Try multiple patterns to handle different ping output formats
	patterns := []*regexp.Regexp{
		// Format: "4 packets transmitted, 4 packets received"
		regexp.MustCompile(`(\d+)\s+packets?\s+transmitted,\s+(\d+)\s+packets?\s+received`),
		// Format: "4 packets transmitted, 4 received" (without "packets" before received)
		regexp.MustCompile(`(\d+)\s+packets?\s+transmitted,\s+(\d+)\s+received`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindStringSubmatch(output)
		if len(matches) >= 3 {
			sent, _ := strconv.Atoi(matches[1])
			received, _ := strconv.Atoi(matches[2])
			resp.Sent = sent
			resp.Received = received
			if sent > 0 {
				resp.Loss = float64(sent-received) / float64(sent) * 100.0
			}
			break
		}
	}

	// Pattern for time statistics: "min/avg/max/mdev = 10.123/12.456/15.789/2.123 ms"
	timePattern := regexp.MustCompile(`min/avg/max/[^=]*=\s*([\d.]+)/([\d.]+)/([\d.]+)`)
	timeMatches := timePattern.FindStringSubmatch(output)
	if len(timeMatches) >= 4 {
		resp.Min, _ = strconv.ParseFloat(timeMatches[1], 64)
		resp.Avg, _ = strconv.ParseFloat(timeMatches[2], 64)
		resp.Max, _ = strconv.ParseFloat(timeMatches[3], 64)
	}

	return resp
}

func tracerouteHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TracerouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Target == "" {
		http.Error(w, "Target is required", http.StatusBadRequest)
		return
	}

	// Execute traceroute command with timeout
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "traceroute", req.Target)
	output, err := cmd.CombinedOutput()
	rawOutput := string(output)

	if err != nil {
		log.Printf("Traceroute error: %v", err)
	}

	// Parse traceroute output
	hops := parseTracerouteOutput(rawOutput)
	// Ensure hops is always a valid array (not nil)
	if hops == nil {
		hops = make([]Hop, 0)
	}
	
	response := TracerouteResponse{
		Hops: hops,
		Raw:  rawOutput,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func parseTracerouteOutput(output string) []Hop {
	hops := make([]Hop, 0) // Initialize as empty slice, not nil

	if output == "" {
		return hops
	}

	lines := strings.Split(output, "\n")
	
	// Pattern 1: " 1  hostname (192.168.1.1)  1.23 ms"
	hopPatternWithParens := regexp.MustCompile(`^\s*(\d+)\s+[^\s]+\s+\(([^)]+)\)\s+([\d.]+)\s+ms`)
	// Pattern 2: " 1  192.168.1.1  1.23 ms"
	hopPatternIPOnly := regexp.MustCompile(`^\s*(\d+)\s+([\d.]+(?:\.[\d.]+){3})\s+([\d.]+)\s+ms`)
	// Pattern 3: " 1  hostname  1.23 ms" (fallback, use hostname as IP)
	hopPatternHostname := regexp.MustCompile(`^\s*(\d+)\s+([^\s]+)\s+([\d.]+)\s+ms`)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "traceroute") || strings.HasPrefix(line, "traceroute to") {
			continue
		}

		var hopNum int
		var ip string
		var timeMs float64
		var found bool

		// Try pattern with IP in parentheses (most common)
		matches := hopPatternWithParens.FindStringSubmatch(line)
		if len(matches) >= 4 {
			hopNum, _ = strconv.Atoi(matches[1])
			ip = matches[2]
			timeMs, _ = strconv.ParseFloat(matches[3], 64)
			found = true
		} else {
			// Try pattern with IP only
			matches = hopPatternIPOnly.FindStringSubmatch(line)
			if len(matches) >= 4 {
				hopNum, _ = strconv.Atoi(matches[1])
				ip = matches[2]
				timeMs, _ = strconv.ParseFloat(matches[3], 64)
				found = true
			} else {
				// Try pattern with hostname (fallback)
				matches = hopPatternHostname.FindStringSubmatch(line)
				if len(matches) >= 4 {
					hopNum, _ = strconv.Atoi(matches[1])
					ip = matches[2]
					timeMs, _ = strconv.ParseFloat(matches[3], 64)
					found = true
				}
			}
		}

		if found && hopNum > 0 {
			hops = append(hops, Hop{
				Hop:    hopNum,
				IP:     ip,
				TimeMs: timeMs,
			})
		}
	}

	return hops
}

func main() {
	http.HandleFunc("/api/ping", pingHandler)
	http.HandleFunc("/api/traceroute", tracerouteHandler)

	fmt.Println("Server starting on :8069")
	log.Fatal(http.ListenAndServe(":8069", nil))
}

