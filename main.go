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

func homeHandler(w http.ResponseWriter, r *http.Request) {
	server1 := os.Getenv("server1")
	server2 := os.Getenv("server2")

	_ = server1
	_ = server2

	ip := getClientIP(r)

	hash := sha256.Sum256([]byte(ip))

	storeIpS1 := make(map[string]string)
	storeIpS2 := make(map[string]string)

	go func() {
		for _, storedHash := range storeIpS1 {
			if storedHash == hex.EncodeToString(hash[:]) {
				fmt.Println("IP exists in server 1")
				return
			}
		}

		for _, storedHash := range storeIpS2 {
			if storedHash == hex.EncodeToString(hash[:]) {
				fmt.Println("IP exists in server 2")
				return
			}
		}

		fmt.Println("IP does not exist")
	}()

	fmt.Fprintf(w, "Your IP address is: %s", ip)
}

func main() {
	http.HandleFunc("/", homeHandler)

	fmt.Println("Server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
