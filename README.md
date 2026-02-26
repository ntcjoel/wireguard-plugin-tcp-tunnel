# wg-tcp-tunnel

**WireGuard over WebSocket + TLS with DPI Evasion**

A tunnel tool that encapsulates WireGuard traffic into WebSocket connections, using TLS encryption and random padding techniques to effectively evade Deep Packet Inspection (DPI).

> **Disclaimer**: This project is for educational and research purposes only. Please comply with local laws and regulations.
>
> **Security Note**: When deploying, always use your own port numbers, domains, and credentials. Never use example values from this documentation in production.

---

## Features

| Feature | Description |
|---------|-------------|
| Real TLS 1.3 | Traffic flows through standard HTTPS port (443), indistinguishable from regular web traffic |
| WebSocket Encapsulation | Uses standard WS/WSS protocol, can masquerade as browser long-connection |
| Random Padding | Dynamic byte padding breaks fixed WireGuard packet length signatures |
| Zero WireGuard Config Changes | Transparent proxy, no need to modify WireGuard client configuration |
| Nginx Reverse Proxy | Supports sharing the same domain and port with other HTTPS websites |

---

## How It Works (Core Principles)

This project defeats advanced Deep Packet Inspection (DPI) firewalls using a combination of three core mechanisms. Traditional VPNs encrypt content but leave behavioral "postures" exposed. We change the posture entirely.

### 1. Framing (Data Encapsulation)
WireGuard operates on UDP (discrete datagrams), while WebSocket/TCP is a continuous stream. If we naively push UDP into a WebSocket, the receiver loses packet boundaries.
*   **Our Solution (`padding.go`)**: We implemented a micro-protocol header. Every UDP packet is prefixed with a 4-byte header: `[2-byte Padding Length] + [2-byte Original Length]`. This allows the server to accurately slice the exact original WireGuard UDP datagram from the continuous WebSocket stream and deliver it byte-for-byte to the local network interface.

### 2. Random Padding (Length Obfuscation)
*   **The Vulnerability**: WireGuard has a fatal flaw against DPI—its handshake packet sizes are entirely static (e.g., 148 bytes for initiation, 92 bytes for response, 32 bytes for keepalives). Advanced firewalls block connections simply by observing this `148 -> 92` packet length sequence.
*   **Our Solution**: During the framing process, our code uses a cryptographic random number generator to dynamically append `0 to 255 bytes` of useless garbage data to **every single packet**. A highly-recognizable 148-byte handshake packet might appear on the wire as 160, 381, or 400 bytes. This completely destroys the statistical models used by DPI for Packet Length Sequence Analysis.

### 3. Traffic Shaping (Macro Signature Obfuscation)
Even with randomized packet sizes, raw TCP connections have timing and frequency signatures that don't look like standard web traffic.
*   **Our Solution**: Instead of rolling our own encryption, we wrap the framed and padded data inside standard **WebSocket (WS)** protocols and pass it to **Nginx**.
*   **Perfect Camouflage**: Nginx handles the **real TLS 1.3 handshake**. To the DPI firewall, your server is just a normal web server hosting a standard HTTPS website, and the client is establishing a typical WebSocket long-connection (indistinguishable from a live chat or stock ticker web app). The VPN traffic perfectly blends into the ambient background noise of the internet.

---

## Architecture

```
┌─────────────┐      WSS (443)      ┌─────────────┐      UDP      ┌─────────────┐
│   Client    │ ──────────────────► │    Nginx    │ ────────────► │ wg-tcp-     │
│ WireGuard   │   wss://domain/wg   │  Reverse    │   localhost   │ server      │
│ 10.7.x.x/24 │ ◄────────────────── │   Proxy     │ ◄──────────── │ :<PORT>     │
└─────────────┘                     └─────────────┘               └─────────────┘
       │                                                              │
       │ UDP                                                          │ UDP
       ▼                                                              ▼
┌─────────────┐                                                ┌─────────────┐
│  wg-quick   │                                                │ WireGuard   │
│   (local)   │                                                │   Server    │
│  :<PORT>    │                                                │   :<PORT>   │
└─────────────┘                                                └─────────────┘
```

**Note**: All port numbers shown as `<PORT>` are placeholders. Use your own custom ports in production to avoid fingerprinting.

### Frame Format

```
+----------------+-----------------+-----------------------------------+
| Padding Length | Original Length | Payload (WG UDP Packet) + Padding |
|    (2 Bytes)   |    (2 Bytes)    |          (Variable)               |
+----------------+-----------------+-----------------------------------+
```

---

## Installation

### Build from Source

```bash
# Clone the repository
git clone https://github.com/ntcjoel/wg-tcp-tunnel.git
cd wg-tcp-tunnel

# Build client and server
cd cmd/client && go build -o wg-tcp-client
cd ../server && go build -o wg-tcp-server
```

### Pre-built Binaries

Download pre-compiled binaries from [Releases](https://github.com/ntcjoel/wg-tcp-tunnel/releases).

---

## Quick Start

### Server Side

**1. Install wg-tcp-server**

```bash
# Upload binary to server
scp wg-tcp-server user@your-vps:/usr/local/bin/
chmod +x /usr/local/bin/wg-tcp-server
```

**2. Create systemd Service**

```ini
# /etc/systemd/system/wg-tcp-server.service
[Unit]
Description=WireGuard TCP Tunnel WebSocket Server
After=network.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/wg-tcp-server -port 8080 -udp 127.0.0.1:<WG_PORT>
Restart=always

[Install]
WantedBy=multi-user.target
```

```bash
systemctl daemon-reload
systemctl enable --now wg-tcp-server
```

**3. Configure Nginx**

```nginx
server {
    listen 443 ssl;
    server_name your-domain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location /wg {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "Upgrade";
        proxy_set_header Host $host;
        proxy_read_timeout 86400s;
        proxy_send_timeout 86400s;
        proxy_buffering off;
    }
}
```

### Client Side

**1. Run wg-tcp-client**

```bash
# Listen on localhost:<PORT>, forward to remote WebSocket
./wg-tcp-client -l 127.0.0.1:<PORT> -r wss://your-domain.com/wg
```

**2. Configure WireGuard**

```ini
# /etc/wireguard/wg0.conf
[Interface]
PrivateKey = <your-private-key>
Address = 10.7.x.x/24
MTU = 1300

[Peer]
PublicKey = <server-public-key>
AllowedIPs = 0.0.0.0/0
Endpoint = 127.0.0.1:<PORT>
PersistentKeepalive = 5
```

**3. Start WireGuard**

```bash
wg-quick up wg0
```

---

## Testing

```bash
# Test connectivity
ping 10.7.x.x

# Check WireGuard status
wg show

# View tunnel logs
journalctl -u wg-tcp-client -f
```

---

## Dependencies & Third-Party Code

### What We Use

| Component | Source | Purpose |
|-----------|--------|---------|
| WebSocket Protocol | gorilla/websocket (MIT License) | Go WebSocket client/server implementation |
| TLS/HTTPS | Nginx + Let's Encrypt | Industry-standard TLS termination |
| WireGuard | WireGuard (GPLv2) | Underlying VPN protocol (unchanged) |

### What We Built (Original Code)

| Component | Description |
|-----------|-------------|
| Framing/Padding Logic | internal/framing/padding.go - Custom frame encoding with random padding |
| UDP to WebSocket Bridge | cmd/client/main.go & cmd/server/main.go - Bidirectional traffic forwarding |
| Transport Layer | internal/transport/ws.go - WebSocket connection wrapper implementing net.Conn |

**Summary**: The only third-party dependency is gorilla/websocket for WebSocket handling. All DPI evasion logic (padding, framing, traffic shaping) is original code written for this project.

---

## Advanced Configuration

### Adjust MTU

If connection is unstable, try lowering MTU:

```ini
# WireGuard config
MTU = 1200
```

### Customize Padding Range

Modify internal/framing/padding.go to adjust random padding length:

```go
// Default: 0-255 bytes
padLenBig, _ := rand.Int(rand.Reader, big.NewInt(256))
```

---

## Requirements

- Go 1.21+
- WireGuard
- Nginx (with WebSocket support)
- TLS Certificate (Let's Encrypt or self-signed)

---

## License

MIT License

---

## Acknowledgments

- WireGuard - Next-generation VPN protocol
- Gorilla WebSocket - Go WebSocket library
- Nginx - High-performance reverse proxy

---

## Contact

- GitHub Issues: Report a Problem via GitHub Issues
- Email: See repository collaborators for contact

---

Made with care by Ellie and Joel
