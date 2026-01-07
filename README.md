# Networking Deep Dive: From Packets to Production

A hands-on curriculum for understanding computer networking from first principles. No frameworks, no abstractions—just raw protocols, bytes, and building things yourself.

## Project Repositories

| Project | Language | Repository |
|---------|----------|------------|
| TCP Chat Server | Go | [G1DO/tcp-chat](https://github.com/G1DO/tcp-chat) |
| DNS Resolver | Rust | [G1DO/DNS-Resolver](https://github.com/G1DO/DNS-Resolver) |
| UDP Reliable Transfer | Rust | [G1DO/Reliable-UDP](https://github.com/G1DO/Reliable-UDP) |
| WebSocket Server | Rust | [G1DO/websocket-server](https://github.com/G1DO/websocket-server) |

## Philosophy

Most developers use networking APIs without understanding what happens underneath. This curriculum takes the opposite approach:

- **See before you build** — Use Wireshark to observe real packets before writing code
- **Build from scratch** — No libraries for the protocol itself, only raw sockets
- **Understand trade-offs** — Know when TCP vs UDP, why WebSocket exists, what reliability costs
- **Multiple languages** — Go for concurrency, Rust for low-level control, TypeScript for web

## Learning Flow

```
┌─────────────────────────────────────────────────────────────────────┐
│                         OBSERVATION                                  │
│                                                                      │
│   Wireshark Deep-Dive: See TCP handshakes, HTTP requests,           │
│   DNS queries as raw bytes before writing any code                  │
└─────────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      TCP FUNDAMENTALS                                │
│                                                                      │
│   TCP Chat Server (Go): Sockets, goroutines, concurrent             │
│   connections, broadcast, graceful disconnection                    │
└─────────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                     BINARY PROTOCOLS                                 │
│                                                                      │
│   DNS Resolver (Rust): UDP, binary parsing byte-by-byte,            │
│   reading RFCs, constructing packets manually                       │
└─────────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                    RELIABILITY MECHANISMS                            │
│                                                                      │
│   UDP Reliable Transfer (Rust): Build TCP's soul yourself—          │
│   sequence numbers, ACKs, retransmission, ordering                  │
└─────────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      PROTOCOL UPGRADE                                │
│                                                                      │
│   WebSocket Server (Rust): HTTP upgrade mechanism,                  │
│   binary framing, masking, bidirectional communication              │
└─────────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                       INTEGRATION                                    │
│                                                                      │
│   Multiplayer Game (Go + TypeScript): Real-time sync,               │
│   game loops, all protocols working together                        │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Projects

### Level 0: Wireshark Deep-Dive

**Goal:** Build mental models by observing real traffic before writing code.

**What you observe:**
- TCP three-way handshake (SYN → SYN-ACK → ACK)
- Sequence and acknowledgment numbers
- HTTP as plain text over TCP
- DNS query/response structure (binary)
- Connection termination (FIN sequence)
- RST packets on abrupt disconnect

**Key insight:** Every `socket.connect()` or `http.get()` you call generates these exact packets. Seeing them removes the magic.

**Time:** 3-5 focused sessions, ~2 hours each

---

### Project 1: TCP Chat Server (Go)

📁 **Repository:** [G1DO/tcp-chat](https://github.com/G1DO/tcp-chat)

**What you build:**
- Server accepting multiple concurrent clients
- Broadcast: message from one client reaches all others
- Graceful disconnection handling

**What you learn:**
- Socket API (`net.Listen`, `net.Accept`, `conn.Read`, `conn.Write`)
- Goroutines for concurrent connection handling
- Shared state with mutex synchronization
- Why `go handleClient(conn)` returns immediately

**Code structure:**
```go
var (
    clients = make(map[net.Conn]bool)
    mu      sync.Mutex
)

func handleClient(conn net.Conn) {
    // Read messages, broadcast to others
}

func broadcast(message string, sender net.Conn) {
    mu.Lock()
    defer mu.Unlock()
    for conn := range clients {
        if conn != sender {
            conn.Write([]byte(message))
        }
    }
}
```

**Verification:** Open Wireshark, filter `tcp.port == 9999`, watch your own packets flow.

---

### Project 2: DNS Resolver (Rust)

📁 **Repository:** [G1DO/DNS-Resolver](https://github.com/G1DO/DNS-Resolver)

**What you build:**
- Construct DNS query packets manually
- Send over UDP to DNS server (8.8.8.8)
- Parse binary response
- Extract IP addresses

**What you learn:**
- UDP: no handshake, just send and receive
- Binary protocol parsing (every byte has meaning)
- Domain name encoding: `example.com` → `[7]example[3]com[0]`
- Reading RFCs (RFC 1035)

**Packet structure you build:**
```
+---------------------------+
| Header (12 bytes)         |
|  - Transaction ID         |
|  - Flags                  |
|  - Question count         |
+---------------------------+
| Question                  |
|  - Encoded domain name    |
|  - Type (A = 0x0001)      |
|  - Class (IN = 0x0001)    |
+---------------------------+
```

**Key insight:** DNS is binary, not text. You work with raw bytes:
```rust
// Domain encoding
for label in domain.split('.') {
    packet.push(label.len() as u8);
    packet.extend_from_slice(label.as_bytes());
}
packet.push(0x00);  // null terminator
```

---

### Project 3: UDP Reliable Transfer (Rust)

📁 **Repository:** [G1DO/Reliable-UDP](https://github.com/G1DO/Reliable-UDP)

**What you build:**
- File transfer over UDP
- Your own reliability layer:
  - Sequence numbers
  - Acknowledgments  
  - Retransmission on timeout
  - Reassembly at receiver

**What you learn:**
- Why TCP is complex (you build part of it)
- The cost of reliability (timeouts, retransmits)
- When UDP makes sense (games, streaming, QUIC)

**Protocol you design:**
```
Sender                          Receiver
   |                                |
   |-- [seq=0, DATA, chunk0] ----->|
   |<----- [seq=0, ACK] -----------|
   |                                |
   |-- [seq=1, DATA, chunk1] ----->|
   |        (packet lost)           |
   |   ... timeout 500ms ...        |
   |-- [seq=1, DATA, chunk1] ----->|  (retransmit)
   |<----- [seq=1, ACK] -----------|
```

**Packet format:**
```
+------------------+------------------+------------------+
| Sequence (4 bytes) | Type (1 byte)   | Data (variable)  |
+------------------+------------------+------------------+
```

**Key insight:** TCP does this automatically. Now you know what "reliable delivery" actually means.

---

### Project 4: WebSocket Server (Rust)

📁 **Repository:** [G1DO/websocket-server](https://github.com/G1DO/websocket-server)

**What you build:**
- HTTP upgrade handshake
- Sec-WebSocket-Accept computation (SHA1 + Base64)
- Frame parsing (opcode, length, mask, payload)
- Unmasking client messages
- Sending unmasked responses

**What you learn:**
- Protocol upgrade mechanism (HTTP → WebSocket)
- Binary framing (different from DNS)
- Why masking exists (proxy cache poisoning prevention)
- Bidirectional communication

**Frame structure you parse:**
```
Byte 0: [FIN][RSV1][RSV2][RSV3][OPCODE]
Byte 1: [MASK][PAYLOAD_LEN]
Bytes 2-5: Masking key (if MASK=1)
Remaining: Payload (XOR with mask to decode)
```

**Handshake you implement:**
```
Client:
GET / HTTP/1.1
Upgrade: websocket
Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==

Server:
HTTP/1.1 101 Switching Protocols
Sec-WebSocket-Accept: <SHA1(key + magic) base64>
```

---

### Project 5: Multiplayer Game (Go + TypeScript)

**What you build:**
- Go WebSocket server handling multiple players
- TypeScript browser client with Canvas
- Real-time position synchronization (60 updates/sec)
- Players see each other move instantly

**What you learn:**
- Game loop architecture
- State synchronization patterns
- Putting all protocols together
- Why real-time needs WebSocket, not HTTP polling

**Architecture:**
```
Browser 1 ──WebSocket──┐
                       │
Browser 2 ──WebSocket──┼──> Go Server ──> Game State
                       │         │
Browser 3 ──WebSocket──┘         └──> Broadcast to all (60fps)
```

**The full stack in action:**
```
Browser: Press 'W' key
    ↓
TypeScript: myY -= 5, send {type: "move", x, y}
    ↓
WebSocket frame (masked, binary)
    ↓
TCP segment (seq numbers, ACK)
    ↓
Go server: update player state
    ↓
Broadcast loop: send state to ALL players
    ↓
All browsers: render updated positions
```

---

## Skills Gained

After completing this curriculum:

| Area | What you understand |
|------|---------------------|
| **TCP** | Handshake, sequence numbers, ACKs, flow control, connection states |
| **UDP** | Fire-and-forget, no reliability, when to use it |
| **HTTP** | Text protocol over TCP, request/response structure |
| **DNS** | Binary protocol, UDP-based, domain encoding |
| **WebSocket** | Upgrade mechanism, binary framing, masking, bidirectional |
| **Concurrency** | Goroutines, mutexes, shared state, thread-per-connection vs event-driven |
| **Debugging** | Wireshark packet analysis, understanding what's actually on the wire |

---

## Language Choices

| Language | Why for this curriculum |
|----------|------------------------|
| **Go** | Goroutines make concurrency visible. Great for servers. |
| **Rust** | Forces you to handle every byte. No garbage collector hiding things. |
| **TypeScript** | Browser client for WebSocket. Type safety for game state. |

---

## What's NOT Covered (Know It Exists)

| Topic | Why skipped |
|-------|-------------|
| **epoll/kqueue** | Optimization for scale. Learn when you need 10K+ connections. |
| **TLS/HTTPS** | Important but orthogonal. Add once you understand unencrypted flow. |
| **HTTP/2, HTTP/3** | Binary framing, multiplexing, QUIC. Natural next step. |
| **Load balancing** | Reverse proxy, health checks. Production concern. |
| **Congestion control** | TCP's AIMD, slow start. Deep TCP internals. |

---

## Final Thought

> "The protocols aren't magic anymore."

When something breaks, you can open Wireshark and see what's actually happening. When someone says "WebSocket," you don't just know the API—you know it starts as HTTP, frames have opcodes and masks, and it rides on TCP's reliability.

That's the goal. Not to memorize, but to understand deeply enough to debug, optimize, and build from first principles.