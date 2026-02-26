package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"strconv"

	"wg-tcp-tunnel/internal/framing"
	"wg-tcp-tunnel/internal/transport"
)

var (
	httpPort = flag.Int("port", 8080, "HTTP port to listen on")
	udpAddr  = flag.String("udp", "127.0.0.1:51820", "UDP address of the WireGuard server")
)

func main() {
	flag.Parse()

	udpUDPAddr, err := net.ResolveUDPAddr("udp", *udpAddr)
	if err != nil {
		log.Fatalf("failed to resolve UDP address %s: %v", *udpAddr, err)
	}

	upgrader := transport.NewUpgrader()

	http.HandleFunc("/wg", func(w http.ResponseWriter, r *http.Request) {
		wsConn, err := upgrader.Upgrade(w, r)
		if err != nil {
			log.Printf("websocket upgrade failed: %v", err)
			return
		}
		defer wsConn.Close()

		udpConn, err := net.DialUDP("udp", nil, udpUDPAddr)
		if err != nil {
			log.Printf("failed to dial UDP %s: %v", *udpAddr, err)
			return
		}
		defer udpConn.Close()

		var wg sync.WaitGroup

		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, 65535)
			for {
				n, err := wsConn.Read(buf)
				if err != nil {
					return
				}
				payload, err := framing.DecodeFrame(buf[:n])
				if err != nil {
					continue
				}
				udpConn.Write(payload)
			}
		}()

		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, 65535)
			for {
				n, _, err := udpConn.ReadFromUDP(buf)
				if err != nil {
					return
				}
				framed := framing.EncodeFrame(buf[:n])
				wsConn.Write(framed)
			}
		}()

		wg.Wait()
	})

	srv := &http.Server{Addr: ":" + strconv.Itoa(*httpPort)}
	go func() {
		log.Printf("starting server on :%d", *httpPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("shutting down server")
	srv.Close()
}
