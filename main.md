// package main

// import (
// 	"crypto/sha256"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net"
// 	"net/http"
// 	"os"
// 	"sort"
// 	"strings"
// 	"sync"
// 	"time"
// )

// // entry is one sticky-session record: an IP pinned to a backend.
// type entry struct {
// 	IP        string    `json:"ip"`
// 	Hash      string    `json:"hash"`
// 	Server    string    `json:"server"`
// 	Hits      int       `json:"hits"`
// 	FirstSeen time.Time `json:"first_seen"`
// 	LastSeen  time.Time `json:"last_seen"`
// }

// var (
// 	mu      sync.RWMutex
// 	store   = make(map[string]*entry)
// 	count   int
// 	servers []string

// 	// Trust X-Forwarded-For only when this LB sits behind another proxy.
// 	// Otherwise a client can spoof the header and pick its own backend.
// 	trustXFF = os.Getenv("trust_xff") == "true"

// 	client = &http.Client{
// 		Timeout: 30 * time.Second,
// 		// Don't follow redirects; pass them back to the caller.
// 		CheckRedirect: func(*http.Request, []*http.Request) error {
// 			return http.ErrUseLastResponse
// 		},
// 	}
// )

// // Headers that are connection-scoped and must not be forwarded.
// var hopByHop = []string{
// 	"Connection",
// 	"Proxy-Connection",
// 	"Keep-Alive",
// 	"Proxy-Authenticate",
// 	"Proxy-Authorization",
// 	"Te",
// 	"Trailer",
// 	"Transfer-Encoding",
// 	"Upgrade",
// }

// func stripHopByHop(h http.Header) {
// 	// Anything named in Connection is also hop-by-hop.
// 	for _, f := range h.Values("Connection") {
// 		for _, name := range strings.Split(f, ",") {
// 			if name = strings.TrimSpace(name); name != "" {
// 				h.Del(name)
// 			}
// 		}
// 	}
// 	for _, name := range hopByHop {
// 		h.Del(name)
// 	}
// }

// // peerIP is the address of whoever actually opened the TCP connection.
// func peerIP(r *http.Request) string {
// 	ip, _, err := net.SplitHostPort(r.RemoteAddr)
// 	if err != nil {
// 		return r.RemoteAddr
// 	}
// 	return ip
// }

// // clientIP is the identity used for stickiness.
// func clientIP(r *http.Request) string {
// 	if trustXFF {
// 		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
// 			return strings.TrimSpace(strings.Split(xff, ",")[0])
// 		}
// 	}
// 	return peerIP(r)
// }

// func hashIP(ip string) string {
// 	sum := sha256.Sum256([]byte(ip))
// 	return hex.EncodeToString(sum[:])
// }

// // pick returns the backend for this IP, creating a sticky binding on first sight.
// func pick(ip string) *entry {
// 	hash := hashIP(ip)

// 	mu.Lock()
// 	defer mu.Unlock()

// 	e, ok := store[hash]
// 	if !ok {
// 		now := time.Now()
// 		e = &entry{
// 			IP:        ip,
// 			Hash:      hash,
// 			Server:    servers[count%len(servers)], // round-robin over new IPs only
// 			FirstSeen: now,
// 		}
// 		store[hash] = e
// 		count++
// 	}
// 	e.Hits++
// 	e.LastSeen = time.Now()

// 	// Return a copy so the caller doesn't read fields without the lock.
// 	c := *e
// 	return &c
// }

// func handler(w http.ResponseWriter, r *http.Request) {
// 	ip := clientIP(r)
// 	e := pick(ip)

// 	target := e.Server + r.URL.RequestURI()

// 	req, err := http.NewRequestWithContext(r.Context(), r.Method, target, r.Body)
// 	if err != nil {
// 		http.Error(w, "Failed to create request", http.StatusInternalServerError)
// 		return
// 	}

// 	req.Header = r.Header.Clone()
// 	stripHopByHop(req.Header)

// 	// NewRequest can't infer the body size from an io.ReadCloser, so carry it over.
// 	// Without this, every proxied request goes out chunked.
// 	req.ContentLength = r.ContentLength
// 	req.Host = r.Host

// 	// Standard proxy breadcrumbs.
// 	if prior := r.Header.Get("X-Forwarded-For"); prior != "" {
// 		req.Header.Set("X-Forwarded-For", prior+", "+peerIP(r))
// 	} else {
// 		req.Header.Set("X-Forwarded-For", peerIP(r))
// 	}
// 	req.Header.Set("X-Forwarded-Host", r.Host)
// 	if r.TLS != nil {
// 		req.Header.Set("X-Forwarded-Proto", "https")
// 	} else {
// 		req.Header.Set("X-Forwarded-Proto", "http")
// 	}

// 	resp, err := client.Do(req)
// 	if err != nil {
// 		log.Printf("proxy %s -> %s: %v", ip, target, err)
// 		http.Error(w, "Backend server unavailable", http.StatusBadGateway)
// 		return
// 	}
// 	defer resp.Body.Close()

// 	stripHopByHop(resp.Header)

// 	dst := w.Header()
// 	for key, values := range resp.Header {
// 		dst[key] = values // values is []string — this is the fix
// 	}
// 	// Handy when debugging which backend answered.
// 	dst.Set("X-Upstream", e.Server)

// 	w.WriteHeader(resp.StatusCode)
// 	io.Copy(w, resp.Body)
// }

// func checkHandler(w http.ResponseWriter, r *http.Request) {
// 	mu.RLock()
// 	entries := make([]entry, 0, len(store))
// 	perServer := make(map[string]int, len(servers))
// 	for _, e := range store {
// 		entries = append(entries, *e)
// 		perServer[e.Server]++
// 	}
// 	total := count
// 	mu.RUnlock()

// 	// Newest bindings last, so the list reads chronologically.
// 	sort.Slice(entries, func(i, j int) bool {
// 		return entries[i].FirstSeen.Before(entries[j].FirstSeen)
// 	})

// 	for _, s := range servers {
// 		if _, ok := perServer[s]; !ok {
// 			perServer[s] = 0
// 		}
// 	}

// 	out := struct {
// 		Servers       []string       `json:"servers"`
// 		TotalIPs      int            `json:"total_ips"`
// 		NextIPGoesTo  string         `json:"next_new_ip_goes_to"`
// 		CountByServer map[string]int `json:"count_by_server"`
// 		Entries       []entry        `json:"entries"`
// 	}{
// 		Servers:       servers,
// 		TotalIPs:      total,
// 		NextIPGoesTo:  servers[total%len(servers)],
// 		CountByServer: perServer,
// 		Entries:       entries,
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	enc := json.NewEncoder(w)
// 	enc.SetIndent("", "  ")
// 	enc.Encode(out)
// }

// // resetHandler clears the sticky table — useful while testing.
// func resetHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "POST only", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	mu.Lock()
// 	store = make(map[string]*entry)
// 	count = 0
// 	mu.Unlock()
// 	fmt.Fprintln(w, "ok")
// }

// func main() {
// 	// Read env once at startup and fail loudly if it's missing,
// 	// instead of silently proxying to "" on every request.
// 	for _, name := range []string{"server1", "server2"} {
// 		v := strings.TrimRight(os.Getenv(name), "/")
// 		if v == "" {
// 			log.Fatalf("env %s is not set", name)
// 		}
// 		servers = append(servers, v)
// 	}

// 	mux := http.NewServeMux()
// 	mux.HandleFunc("/check", checkHandler)
// 	mux.HandleFunc("/check/reset", resetHandler)
// 	mux.HandleFunc("/", handler)

// 	fmt.Println("Load balancer running on :8080")
// 	fmt.Println("Backends:", strings.Join(servers, ", "))
// 	fmt.Println("Debug:    http://localhost:8080/check")

// 	log.Fatal(http.ListenAndServe(":8080", mux))
// }
