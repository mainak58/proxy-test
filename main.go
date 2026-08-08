package main

import (
	"net/http"
	"sync"
)

type entry struct {
	IP     string `json:"ip"`
	Hash   string `json:"hash"`
	Server string `json:"server"`
	Hits   int    `json:"hits"`
}

var (
	mu    sync.RWMutex
	store = make(map[string]*entry) // key: hash
	count int
)

func getClientIP(r *http.Request) string { /* as you have it */ }

func getHash(ip string) string { /* as you have it */ }

// pick returns the sticky backend for this IP, creating the binding on first sight.
func pick(ip string) *entry {
	// mu.Lock() / defer mu.Unlock()
	// look up hash; if missing -> servers[count%2], store it, count++
	// e.Hits++
	// return a *copy* so caller reads fields without the lock
}

// ---- handlers -------------------------------------------------------------

func handler(w http.ResponseWriter, r *http.Request) {
	// 1. ip := getClientIP(r); e := pick(ip)
	// 2. build outbound req to e.Server + r.URL.RequestURI()
	// 3. req.Header = r.Header.Clone()
	//    req.ContentLength = r.ContentLength   <-- else body goes out chunked
	// 4. do the request
	// 5. copy resp headers:  w.Header()[key] = values   <-- values, not value
	// 6. WriteHeader + io.Copy
}

func checkHandler(w http.ResponseWriter, r *http.Request) {
	// mu.RLock()
	//   copy map values into a []entry
	// mu.RUnlock()
	//
	// encode AFTER releasing the lock (don't hold RLock across I/O)
	// w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode(...)
}

// ---- wiring ---------------------------------------------------------------

func main() {
	// read server1 / server2 from env ONCE here, not per-request

	mux := http.NewServeMux()
	mux.HandleFunc("/check", checkHandler) // longest-match wins, so this
	mux.HandleFunc("/", handler)           // never reaches the proxy

	// http.ListenAndServe(":8080", mux)
}
