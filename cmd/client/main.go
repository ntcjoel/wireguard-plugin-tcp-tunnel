package main

import (
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"wg-tcp-tunnel/internal/framing"
	"wg-tcp-tunnel/internal/transport"
)

var (
	localAddr = flag.String("l", "127.0.0.1:51820", "Local UDP listen address")
	remoteUrl = flag.String("r", "ws://127.0.0.1:8080/wg", "Remote WebSocket URL")
)

func main() {
	flag.Parse()

	addr, err := net.ResolveUDPAddr("udp", *localAddr)
	if err != nil {
		log.Fatalf("resolve addr: %v", err)
	}

	udpConn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalf("listen udp: %v", err)
	}
	defer udpConn.Close()

	log.Printf("Listening on %s, waiting for first packet...", *localAddr)

	buf := make([]byte, 65535)
	n, clientAddr, err := udpConn.ReadFromUDP(buf)
	if err != nil {
		log.Fatalf("read first packet: %v", err)
	}

	log.Printf("Received packet from %s, connecting to %s...", clientAddr, *remoteUrl)

	wsConn, err := transport.Dial(*remoteUrl)
	if err != nil {
		log.Fatalf("dial remote: %v", err)
	}
	defer wsConn.Close()

	wsConn.Write(framing.EncodeFrame(buf[:n]))

	go func() {
		for {
			n, addr, err := udpConn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			// Only accept from the same client
			if addr.String() != clientAddr.String() {
				continue
			}
			wsConn.Write(framing.EncodeFrame(buf[:n]))
		}
	}()

	go func() {
		for {
			n, err := wsConn.Read(buf)
			if err != nil {
				return
			}
			payload, err := framing.DecodeFrame(buf[:n])
			if err != nil {
				continue
			}
			udpConn.WriteToUDP(payload, clientAddr)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
}
