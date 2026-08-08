package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
)

func getClientIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		ips := strings.Split(xff, ",")
		ip := strings.TrimSpace(ips[0])
		if ip != "" {
			return ip
		}
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

var (
	mu        sync.Mutex
	storeIpS1 = make(map[string]bool)
	storeIpS2 = make(map[string]bool)
	count     int
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	server1 := os.Getenv("server1")
	server2 := os.Getenv("server2")

	ip := getClientIP(r)

	hash := sha256.Sum256([]byte(ip))
	hashString := hex.EncodeToString(hash[:])

	mu.Lock()
	defer mu.Unlock()

	if storeIpS1[hashString] {
		fmt.Fprintf(w, "Server 1: %s", server1)
		return
	}

	if storeIpS2[hashString] {
		fmt.Fprintf(w, "Server 2: %s", server2)
		return
	}

	if count%2 == 0 {
		storeIpS1[hashString] = true
		fmt.Fprintf(w, "Assigned to server 1: %s", server1)
	} else {
		storeIpS2[hashString] = true
		fmt.Fprintf(w, "Assigned to server 2: %s", server2)
	}

	count++
}

func main() {
	http.HandleFunc("/", homeHandler)

	fmt.Println("Server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
