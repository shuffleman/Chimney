# Chimney Session-Parasitic Transport Implementation Plan

## Goal Description

Implement Chimney, a behaviorally indistinguishable session-parasitic transport system. Chimney parasitizes real TLS sessions by sitting as a pass-through relay between a client and a real origin server. The relay never terminates TLS — it forwards raw bytes, peeks at the first TLS Application Data record to detect an AuthFrame, and either enters covert transport mode (authenticated) or continues as a normal HTTPS reverse proxy (unauthenticated). The entire system must maintain protocol continuity (no semantic discontinuity) and support behavior mimicry to resist active and passive probing.

## Acceptance Criteria

Following TDD philosophy, each criterion includes positive and negative tests for deterministic verification.

- AC-1: Pass-through TLS Relay
  - Positive Tests (expected to PASS):
    - Client connects to relay, relay forwards raw TCP bytes to origin, full TLS handshake completes with real origin certificates and ALPN negotiation
    - Unauthenticated client sees the real origin's HTTPS content without errors
    - TLS 1.3 handshake with 0-RTT is forwarded correctly
    - TLS session resumption (session tickets) is forwarded correctly
  - Negative Tests (expected to FAIL):
    - Relay must NOT terminate TLS (no private key needed for origin's certificate)
    - Relay must NOT modify any TLS handshake bytes (byte-identical forwarding)
    - Connection must NOT succeed if origin server is unreachable (relay does not fabricate responses)
  - AC-1.1: Bidirectional byte splice
    - Positive: Data flows client→relay→origin and origin→relay→client with byte-identical content
    - Negative: Relay must NOT buffer the entire TLS handshake; streaming forwarding is required

- AC-2: TLS Record Inspection (Non-terminating)
  - Positive Tests (expected to PASS):
    - Relay correctly parses TLS record headers (content-type, version, length) from the TCP stream without terminating TLS
    - Relay identifies the transition from handshake records to application data records
    - Relay buffers exactly one complete TLS Application Data record for AuthFrame inspection
  - Negative Tests (expected to FAIL):
    - Relay must NOT consume bytes that belong to the encrypted payload (only reads the 5-byte record header)
    - Parsing must NOT corrupt the TCP stream (all bytes remain available for forwarding)
  - AC-2.1: ClientHello parsing
    - Positive: Relay extracts SNI from ClientHello for origin server selection
    - Negative: Relay must NOT reject connections with unrecognized extensions

- AC-3: Hidden Authentication (Transcript-Bound AuthFrame)
  - Positive Tests (expected to PASS):
    - Client constructs AuthFrame with `{timestamp, client_id, auth_tag}` where `auth_tag = HMAC-SHA256(transcript_hash, shared_key)`
    - Relay verifies AuthFrame against its own computed transcript hash; on success, enters covert transport mode
    - AuthFrame is embedded in TLS Application Data indistinguishable from normal HTTP request payload
  - Negative Tests (expected to FAIL):
    - AuthFrame with incorrect shared_key must be silently rejected (relay continues as normal HTTPS relay)
    - AuthFrame with expired timestamp must be silently rejected
    - AuthFrame with tampered transcript_hash must be silently rejected
    - Replay of a previous session's AuthFrame must be rejected (replay protection)
  - AC-3.1: Authentication data embedding
    - Positive: AuthFrame serialized as bytes that match the length distribution of a normal HTTP POST request body
    - Negative: AuthFrame serialization must NOT include any magic bytes, protocol headers, or fixed-length fields that create distinguishable patterns

- AC-4: Fail-Open Probe Resistance
  - Positive Tests (expected to PASS):
    - Plain TLS probe (no AuthFrame) receives normal HTTPS content from real origin
    - Forged AuthFrame probe receives normal HTTPS content from real origin
    - Abnormal TLS behavior probe is served as normal HTTPS relay
    - Behavioral DPI analysis sees traffic patterns matching normal web browsing
  - Negative Tests (expected to FAIL):
    - Relay must NOT emit any error message, TLS alert, or RST specific to authentication failure
    - Relay must NOT return different content for authenticated vs. unauthenticated connections (cover traffic must be served)
    - Relay must NOT have any timing side-channel that distinguishes auth-success from auth-failure paths
  - AC-4.1: No distinguishable failure path
    - Positive: All four probe categories produce identical observable behavior (normal HTTPS to real origin)
    - Negative: No combination of probes must reveal the existence of the covert channel

- AC-5: Protocol Continuity (Covert Transport Mode)
  - Positive Tests (expected to PASS):
    - After successful authentication, covert data is transported within TLS Records maintaining valid framing
    - When ALPN negotiates h2, covert data is carried over HTTP/2 streams with valid HEADERS and DATA frames
    - When ALPN negotiates h3, covert data is carried over QUIC streams
    - Covert transport maintains session throughout its entire lifecycle without semantic discontinuity
  - Negative Tests (expected to FAIL):
    - Covert transport must NOT cause a transition from valid HTTP/2 framing to raw binary at any point
    - TLS record boundaries must NOT become malformed during covert transport
    - Covert data must NOT produce HTTP/2 protocol errors on any observer

- AC-6: Behavior Mimicry (Traffic Shaping)
  - Positive Tests (expected to PASS):
    - Packet size distribution matches a configurable browser profile (small burst + large stream modes)
    - Inter-packet timing includes realistic RTT jitter and pacing
    - HTTP/2 SETTINGS frame parameters match the configured browser profile
    - Header ordering matches the configured browser profile
  - Negative Tests (expected to FAIL):
    - Covert traffic must NOT exhibit constant inter-packet intervals
    - Covert traffic must NOT have fixed-size packets
    - HTTP/2 fingerprint must NOT match known proxy tool defaults

- AC-7: Technology Stack and Project Scaffolding
  - Positive Tests (expected to PASS):
    - Go module with main package and internal packages builds successfully
    - Async concurrency via goroutines integrates with chosen TLS libraries
    - Project compiles on Linux and Windows targets with equal priority
  - Negative Tests (expected to FAIL):
    - Must NOT rely on reflect-based unsafe hacks to access TLS library internal buffers (use utls for fingerprint, crypto/tls net.Conn for relay)

## Path Boundaries

Path boundaries define the acceptable range of implementation quality and choices.

### Upper Bound (Maximum Acceptable Scope)

Full implementation of all six core subsystems using Go: pass-through TLS relay with bidirectional splice, transcript-bound authentication with replay protection, protocol continuity engine supporting TLS Records + H2 (x/net/http2) + H3 (quic-go) transports, comprehensive behavior mimicry framework with multiple browser profiles via utls, fail-open anti-probe defense with timing normalization, and covert channel multiplexing for multiple logical tunnels per TLS session. Cross-platform support (Linux + Windows, equal priority). Comprehensive test suite including integration tests against real TLS servers. Configuration system with TOML-based profiles. Metrics/telemetry hooks for operator awareness.

### Lower Bound (Minimum Acceptable Scope)

Pass-through TLS relay with bidirectional TCP splice, basic AuthFrame authentication embedded in TLS Application Data, and fail-open behavior that forwards unauthenticated connections to the real origin. Covert data transport over raw TLS Records, H2 streams (x/net/http2), and H3 QUIC streams (quic-go). Basic packet padding to avoid trivial size-based detection. utls for client-side browser TLS fingerprint. Cross-platform build (Linux + Windows).

### Allowed Choices

- Can use: Go with goroutine-based concurrency, crypto/tls for TLS parsing and relay, utls (uTLS) for client-side Chrome/Firefox TLS fingerprint generation, HMAC-SHA256 for authentication, TOML or YAML for configuration, epoll/kqueue for Linux I/O, IOCP for Windows I/O
- Can use: io.Copy / bidirectional TCP splice after AuthFrame inspection
- Can use: HTTP/2 framing via x/net/http2 or custom lightweight framing over TLS Records; QUIC via quic-go for H3 transport
- Cannot use: reflect-based unsafe hacks to access crypto/tls internal buffers (use utls for fingerprint needs instead)
- Cannot use: Any approach that terminates TLS at the relay (defeats the core design)
- Cross-platform support: Linux and Windows with equal priority

> **Note on Deterministic Designs**: The draft specifies several fixed constraints: TLS must not be terminated, AuthFrame must use HMAC(transcript_hash, shared_key), authentication must be embedded in TLS Application Data, and failure must always fall back to normal HTTPS relay. These constraints narrow the implementation space significantly.

## Feasibility Hints and Suggestions

> **Note**: This section is for reference and understanding only. These are conceptual suggestions, not prescriptive requirements.

### Conceptual Approach

```
Architecture Overview:

  Client                        Relay                          Origin
    |                             |                              |
    |--- TCP connect ------------>|                              |
    |                             |--- TCP connect to origin --->|
    |--- ClientHello (raw bytes)->|-- forward raw bytes -------->|
    |<-- ServerHello (raw bytes)--|<-- forward raw bytes --------|
    |   ... TLS handshake ...     |   ... raw byte forwarding ...|
    |<== TLS handshake complete ================================>|
    |                             |                              |
    |--- TLS AppData (AuthFrame)->|-- peek at record header -----|
    |                             |   parse AuthFrame            |
    |                             |   verify HMAC                |
    |                             |                              |
    |                  [auth success]                            |
    |<==== covert tunnel over TLS Records ======================>|
    |                             |   (relay injects/extracts    |
    |                             |    covert data into TLS      |
    |                             |    record stream)            |
    |                             |                              |
    |                  [auth failure]                            |
    |<==== normal HTTPS relay to real origin ===================>|
```

Key implementation insight from prior art analysis:
- **Go crypto/tls net.Conn**: The relay can use standard `crypto/tls` for its own TLS connections while forwarding raw bytes between client and origin. For non-terminating relay, the relay operates at the TCP level — it reads raw bytes from the client socket, forwards them to the origin socket, and vice versa. The relay only peeks at TLS record headers (5-byte header) to detect the handshake-to-appdata transition, without calling `tls.Conn.Handshake()` on the client connection.
- **Client-side uTLS**: The client uses `github.com/refraction-networking/utls` to produce Chrome-like ClientHello fingerprints. uTLS provides `utls.HelloChrome_Auto` and similar presets that mimic real browser TLS behavior. The AuthFrame is embedded in TLS Application Data after the handshake completes.
- **Transcript hash**: Both client and relay independently observe the raw ClientHello and ServerHello bytes. The transcript hash binds the authentication to this specific TLS session, preventing replay across sessions.
- **H3/QUIC**: The `github.com/quic-go/quic-go` library provides HTTP/3 and QUIC support for Go, enabling the H3 transport path.

### Relevant References

- Trojan — passive detection resistance via real TLS termination and fallback to real backend
- XTLS Vision (Xray-core) — terminate-then-splice pattern, closest existing approach to non-terminating relay
- REALITY — SNI-based impersonation with X25519 key exchange in ClientHello extensions
- NaiveProxy — Chromium-based TLS fingerprint matching, HTTP/2 padding protocol
- Hysteria 2 — HTTP/3 camouflage with authentication disguised as normal POST requests
- utls (refraction-networking/utls) — Go uTLS library for client-side browser fingerprint generation
- quic-go — Go QUIC/HTTP3 implementation for H3 transport path
- ShadowTLS v3 — modified TLS handshake then handoff to proxy protocol

## Dependencies and Sequence

### Milestones

1. **M1: Project Foundation and TCP Relay**
   - Phase A: Go module scaffolding, go.mod, package structure
   - Phase B: TCP acceptor and origin connector with bidirectional byte splice
   - Phase C: Configuration system (origin address, listen port, shared key)

2. **M2: TLS Record Inspection**
   - Phase A: TLS record header parser (5-byte header: content-type, version, length)
   - Phase B: Handshake/Application Data boundary detection
   - Phase C: ClientHello SNI extraction for origin server selection

3. **M3: Transcript-Bound Authentication**
   - Phase A: Transcript hash computation from raw ClientHello + ServerHello bytes
   - Phase B: AuthFrame serialization/deserialization (timestamp, client_id, auth_tag)
   - Phase C: HMAC-SHA256 verification with replay protection (timestamp window + nonce)
   - Phase D: AuthFrame embedding in TLS Application Data (HTTP-like framing)

4. **M4: Session Mode State Machine**
   - Phase A: Passthrough mode (default: bidirectional TCP relay)
   - Phase B: Covert transport mode (post-auth: data extraction/injection in TLS records)
   - Phase C: Fail-open behavior (auth failure continues as passthrough)

5. **M5: Protocol Continuity Engine**
   - Phase A: Covert data framing over TLS Records
   - Phase B: HTTP/2 stream-based covert transport (via x/net/http2)
   - Phase C: HTTP/3 QUIC stream-based covert transport (via quic-go)
   - Phase D: Flow control and stream management

6. **M6: Behavior Mimicry and Hardening**
   - Phase A: Packet padding and size distribution engine
   - Phase B: Timing model (RTT jitter, pacing, think-time)
   - Phase C: Browser profile system via utls (Chrome/Firefox fingerprints, H2 SETTINGS, header ordering)
   - Phase D: Anti-probe defense integration and timing normalization

Dependency graph: M1 → M2 → M3 → M4 → M5 → M6 (sequential, each builds on the previous).

## Task Breakdown

Each task must include exactly one routing tag:
- `coding`: implemented by Claude
- `analyze`: executed via Codex (`/humanize:ask-codex`)

| Task ID | Description | Target AC | Tag | Depends On |
|---------|-------------|-----------|-----|------------|
| task1 | Initialize Go module with crypto/tls, utls, quic-go, hmac, and config dependencies | AC-7 | coding | - |
| task2 | Implement TCP listener with goroutine-based accept loop and graceful shutdown | AC-1 | coding | task1 |
| task3 | Implement origin TCP connector with SNI-based server selection | AC-1, AC-2.1 | coding | task1 |
| task4 | Implement bidirectional TCP byte splice (io.Copy bidirectional) | AC-1.1 | coding | task2, task3 |
| task5 | Implement TLS record header parser (5-byte header, non-consuming) | AC-2 | coding | task1 |
| task6 | Implement ClientHello parser for SNI extraction | AC-2.1 | coding | task5 |
| task7 | Implement handshake vs application-data boundary detection | AC-2 | coding | task5 |
| task8 | Analyze TLS transcript hash computation from raw handshake bytes | AC-3 | analyze | task5, task7 |
| task9 | Implement transcript hash module (hash raw ClientHello + ServerHello bytes) | AC-3 | coding | task7 |
| task10 | Implement AuthFrame serialization with HTTP-like framing | AC-3.1 | coding | task1 |
| task11 | Implement AuthFrame HMAC-SHA256 verification with replay protection | AC-3 | coding | task9, task10 |
| task12 | Implement session mode state machine (passthrough / covert / fallback) | AC-4, AC-5 | coding | task4, task11 |
| task13 | Implement fail-open probe resistance: identical behavior for all failure paths | AC-4, AC-4.1 | coding | task12 |
| task14 | Implement covert data framing over TLS Records | AC-5 | coding | task12 |
| task15 | Implement HTTP/2 stream-based covert transport (x/net/http2) | AC-5 | coding | task14 |
| task16 | Implement HTTP/3 QUIC stream-based covert transport (quic-go) | AC-5 | coding | task14 |
| task17 | Implement packet padding engine with configurable size distributions | AC-6 | coding | task14 |
| task18 | Implement timing model (RTT jitter, pacing, think-time) | AC-6 | coding | task14 |
| task19 | Implement browser fingerprint via utls (Chrome/Firefox profiles, H2 SETTINGS) | AC-6 | coding | task1 |
| task20 | Analyze anti-probe defense: timing side-channel audit and test coverage | AC-4.1 | analyze | task13 |
| task21 | Integration tests: end-to-end TLS relay with real origin server | AC-1 through AC-5 | coding | task13, task14, task15, task16 |
| task22 | Integration tests: probe resistance validation against all four probe categories | AC-4, AC-4.1 | coding | task13, task20 |
| task23 | Cross-platform build verification (Linux + Windows, equal priority) | AC-7 | coding | task21 |

## Claude-Codex Deliberation

### Agreements

- Rust with tokio and rustls is the preferred technology stack → **User chose Go with crypto/tls and utls**. Go provides faster development velocity and the utls library handles browser fingerprint generation natively. Non-terminating TLS relay operates at the raw TCP level without needing to access crypto/tls internals via reflect.
- The relay must never terminate TLS — this is the fundamental architectural invariant
- Fail-open behavior (auth failure = normal HTTPS relay) is the primary defense mechanism against active probing
- Transcript-bound authentication (binding AuthFrame to the specific TLS session) prevents cross-session replay
- Phased implementation starting with TCP relay core, then authentication, then protocol continuity is the correct dependency order
- The `utls` library (refraction-networking/utls) is used for client-side browser TLS fingerprint generation (Chrome, Firefox, etc.)
- **User chose full transport scope**: TLS Records + H2 + H3 from the start, using x/net/http2 and quic-go
- **User chose equal platform priority**: Linux and Windows must both be supported with equal priority

### Resolved Disagreements

- **Authentication embedding location**: The draft suggests embedding AuthFrame in "TLS Application Data" generically. Analysis of prior art (REALITY, ShadowTLS) suggests embedding authentication data in ClientHello extensions (session_id, encrypted_client_hello, or key_share) as a potentially stronger approach since it doesn't require waiting for the handshake to complete. However, the draft explicitly specifies TLS Application Data embedding. **User chose Application Data embedding** — follow the draft specification as Phase 1.
- **H2 vs raw TLS Records for covert transport**: H2 framing provides better cover but significantly more implementation complexity. **User chose full scope** — implement TLS Records + H2 + H3 from the start, using x/net/http2 for H2 and quic-go for H3.

### Convergence Status
- Final Status: `partially_converged` (no external Codex review available; Claude-only analysis with research-backed evidence from prior art study)

## Pending User Decisions

- DEC-1: Implementation Language
  - Claude Position: Rust with tokio + rustls is recommended for its explicit I/O model, memory safety, and absence of unsafe TLS buffer hacks
  - Codex Position: N/A - no external review available
  - Tradeoff Summary: Rust has a steeper learning curve but memory safety guarantees. Go provides faster development with utls for fingerprint and goroutines for concurrency. Non-terminating TLS relay in Go operates at raw TCP level, avoiding the need for unsafe reflect hacks.
  - Decision Status: `RESOLVED — Go + crypto/tls + utls`

- DEC-2: Authentication Data Embedding Strategy
  - Claude Position: Follow draft specification (embed in TLS Application Data) as Phase 1; consider ClientHello extension embedding as a future enhancement
  - Codex Position: N/A - no external review available
  - Tradeoff Summary: Application Data embedding is simpler and matches the draft spec. ClientHello embedding provides stronger binding but more complexity.
  - Decision Status: `RESOLVED — TLS Application Data embedding`

- DEC-3: Initial Transport Scope (H2/H3 vs TLS Records Only)
  - Claude Position: Start with raw TLS Record transport for MVP; add H2 and H3 incrementally
  - Codex Position: N/A - no external review available
  - Tradeoff Summary: Full scope increases implementation surface but provides complete protocol coverage from the start.
  - Decision Status: `RESOLVED — Full scope: TLS Records + H2 + H3`

- DEC-4: Client-Side TLS Fingerprint Strategy
  - Claude Position: Use boring (BoringSSL bindings) for Chrome-faithful ClientHello fingerprints
  - Codex Position: N/A - no external review available
  - Tradeoff Summary: User chose utls (refraction-networking/utls) for Go-native browser fingerprint generation with Chrome/Firefox presets.
  - Decision Status: `RESOLVED — utls (refraction-networking/utls)`

- DEC-5: Target Platform Priority
  - Claude Position: Linux as primary target (splice(2) for zero-copy), Windows as secondary
  - Codex Position: N/A - no external review available
  - Tradeoff Summary: Go cross-compiles trivially. User chose equal priority for both platforms.
  - Decision Status: `RESOLVED — Linux + Windows equal priority`

## Implementation Notes

### Code Style Requirements
- Implementation code and comments must NOT contain plan-specific terminology such as "AC-", "Milestone", "Step", "Phase", or similar workflow markers
- These terms are for plan documentation only, not for the resulting codebase
- Use descriptive, domain-appropriate naming in code instead

### Cross-Cutting Concerns

1. **No unsafe TLS access**: Unlike XTLS Vision (Go), Chimney must not rely on reflect-based unsafe hacks to access `crypto/tls` internals. The relay operates at the raw TCP level for byte forwarding, using utls for client-side fingerprint needs.

2. **Timing consistency**: The fail-open design means auth-success and auth-failure paths must be timing-indistinguishable. This requires careful design of the verification code path to avoid side-channels (e.g., early return on HMAC mismatch, different code paths for different error conditions).

3. **Configuration hot-reload**: Shared keys and origin addresses may need rotation without restarting the relay. Consider a SIGHUP-based or file-watch-based config reload mechanism.

4. **Logging discipline**: Logs must never contain information that could distinguish authenticated from unauthenticated sessions. All log events must be safe to expose to an adversary who has compromised the relay host.

---

--- Original Design Draft Start ---

# Session-Parasitic TLS Relay Architecture for Chimney

## Original Idea

# Chimney 核心逻辑与行为模型

---

# 1. 协议定位

Chimney 是一种：

```text
Behaviorally Indistinguishable Session-Parasitic Transport
```

即：

> 行为不可区分的会话寄生式隐匿传输系统。

其目标并非"伪装协议"，而是：

```text
让隐匿通信成为真实互联网行为的一部分
```

---

# 2. 核心思想

Chimney 的核心由四部分组成：

```text
真实入口
+
隐蔽认证
+
连续语义
+
行为拟真
```

---

# 3. 真实入口（Real Entry）

---

## 核心目标

```text
让连接建立阶段完全合法化
```

---

## 核心机制

客户端建立真实 TLS 会话：

```text
Client
    ↓
Relay Node
    ↓
Real Origin
```

其中：

- TLS 握手由真实源站参与
- Relay 不主动终止 TLS
- 使用真实证书链
- 使用真实 ALPN
- 使用真实 Session 生命周期

---

## 设计意义

任何观察者看到的都是：

```text
正常 HTTPS 流量
```

而不是：

```text
代理协议
```

---

# 4. 隐蔽认证（Hidden Authentication）

---

## 核心目标

```text
在合法流量中完成认证
```

---

## 核心机制

认证不使用额外握手。

而是：

```text
绑定 TLS Transcript
```

例如：

```text
HMAC(
    ClientHello +
    ServerHello +
    timestamp
)
```

---

## 认证数据

认证信息嵌入：

```text
TLS Application Data
```

而不是：

- 新协议头
- 特殊 magic
- 独立认证包

---

## 设计意义

```text
认证行为不可见
```

---

# 5. 连续语义（Continuous Semantics）

---

## 核心目标

```text
整个连接生命周期都保持协议一致性
```

---

## 传统问题

很多隐匿协议：

```text
前面像 HTTPS
后面突然不像
```

即：

```text
TLS → Unknown Binary Stream
```

---

## Chimney 对策

后续传输：

- 持续保持 TLS Record 外观
或
- 使用 H2/H3 原生承载

例如：

```text
TLS Record
HTTP/2 Stream
HTTP/3 QUIC Stream
```

---

## 设计意义

避免：

```text
Semantic Discontinuity
```

即：

> 协议语义突变。

---

# 6. 行为拟真（Behavior Mimicry）

---

## 核心目标

```text
让流量行为像真实用户
```

---

## 模拟内容

### 包长分布

- 小包 burst
- 大包视频流

---

### 时间模型

- RTT jitter
- packet pacing
- think time

---

### 浏览器行为

- 多 stream
- keepalive
- idle pattern

---

### HTTP 行为

- Header 顺序
- H2 SETTINGS
- QUIC 参数

---

## 设计意义

不仅：

```text
协议像
```

还要：

```text
行为也像
```

---

# 7. 通信流程

---

# 阶段1：建立真实 TLS 会话

```text
Client
    ↓
Relay
    ↓
Real Origin
```

流程：

1. Client 发起真实 ClientHello
2. Relay 转发
3. Real Origin 返回真实 ServerHello
4. 建立真实 TLS Session

---

# 阶段2：生成会话上下文

双方生成：

```text
Transcript Hash
```

基于：

- ClientHello
- ServerHello
- Session Parameters

---

# 阶段3：隐蔽认证

客户端发送：

```text
AuthFrame
```

例如：

```text
AuthFrame {
    timestamp
    client_id
    auth_tag
}
```

其中：

```text
auth_tag =
HMAC(transcript_hash, shared_key)
```

---

# 阶段4：服务端判定

Relay：

```text
Verify(AuthFrame)
```

---

## 认证成功

切换：

```text
Covert Transport Mode
```

后续：

- 建立内部隐匿通道
- 保持 TLS/H2/H3 外观

---

## 认证失败

继续：

```text
Normal HTTPS Relay
```

---

# 阶段5：隐匿数据传输

数据通过：

- TLS Record
- HTTP/2 Stream
- HTTP/3 QUIC Stream

进行承载。

---

# 8. 探测对抗机制

---

# 核心原则

```text
探测失败 ≠ 拒绝连接
```

而是：

```text
探测失败 = 正常互联网行为
```

---

# 普通 TLS 探测

行为：

- 正常握手
- 正常 HTTPS
- 返回真实内容

---

# 伪造认证探测

行为：

- 不返回错误
- 不暴露协议
- 保持正常网站行为

---

# 异常 TLS 行为探测

行为：

- 降级为普通 HTTPS Relay
- 不进入隐匿模式

---

# 行为级 DPI

对策：

```text
Behavioral Traffic Mimicry
```

模拟：

- 网页流量
- 视频流量
- 浏览器行为

---

# 9. 核心安全原则

---

## Principle 1

```text
No distinguishable failure path
```

没有可区分失败路径。

---

## Principle 2

```text
No semantic discontinuity
```

没有协议语义中断。

---

## Principle 3

```text
No observable protocol transition
```

没有可观测协议切换。

---

## Principle 4

```text
All unauthenticated traffic must remain legitimate
```

所有未认证流量都必须合法化。

---

# 10. 协议本质

Chimney 的本质不是：

```text
隐藏协议
```

而是：

```text
将隐匿通信寄生于真实互联网会话
```

---

# 11. 最终总结

Chimney 的核心逻辑：

```text
真实 TLS 会话
    ↓
隐蔽认证
    ↓
协议一致性维持
    ↓
行为级拟真
    ↓
不可区分传输
```

其最终目标：

```text
让代理通信无法与真实互联网行为区分
```

## Primary Direction: TLS Relay Core

### Rationale

Focus on the network-layer relay architecture: how the relay forwards raw TLS bytes between client and a real origin server without terminating TLS, maintaining genuine certificate chains, ALPN negotiation, and session lifecycle. This direction is distinct because it addresses the physical connection topology and data-plane forwarding — the foundational layer upon which all other Chimney subsystems (authentication, protocol continuity, behavior mimicry) depend.

### Approach Summary

Build a pass-through TLS relay that sits between client and a real origin server, forwarding raw TCP bytes for the TLS handshake (ClientHello, ServerHello, certificates, Finished messages) without terminating the TLS session. The relay would: (a) open a TCP connection to a configured real origin upon receiving an inbound connection; (b) splice/forward all bytes bidirectionally during the handshake phase so the origin completes a genuine TLS handshake with the client; (c) after handshake completion, inspect TLS Application Data records to detect a covert AuthFrame; (d) on successful auth, multiplex covert data streams inside the existing TLS session (e.g., via HTTP/2 stream multiplexing); (e) on auth failure, continue pure byte-level relay (the client sees a normal origin server). The core architectural components would be: a TCP acceptor, an origin connector, a bidirectional byte splicer for handshake passthrough, a TLS record-frame parser (non-terminating, read-only header inspection for content-type/length), an AuthFrame detector, and a session-mode state machine (passthrough vs. covert). This is all greenfield — no implementation exists.

### Objective Evidence

- exploratory, no concrete precedent

### Known Risks

- Non-terminating TLS relay requires careful TCP-level splicing to avoid introducing latency artifacts that DPI could detect.
- Parsing TLS record headers without terminating TLS is subtle: record boundaries must be preserved exactly, and any framing error corrupts the session.
- The relay must handle TLS 1.3 0-RTT, session resumption, and client auth edge cases, all while remaining transparent.
- Origin server selection and SNI-based routing must not leak the relay's existence (e.g., different origin per SNI must appear as a normal reverse proxy).
- No existing code or dependency choices in this repo to anchor on; all technology selection, language, and library choices are open and undecided.
- Bidirectional splice under load has performance implications: zero-copy (sendfile/splice syscalls on Linux, or equivalent on Windows) may be needed to avoid copies, but Windows support for kernel-level splice is limited.

## Alternative Directions Considered

### Alt-1: Transcript-Bound Auth
- Gist: Build a cryptographic authentication module that binds AuthFrame to TLS transcript hash, using HMAC(shared_key, transcript_hash) embedded in TLS Application Data, enabling invisible authentication without distinguishable protocol artifacts. Key components include a TLS transcript hasher that intercepts raw handshake bytes, an AuthFrame serialization layer byte-indistinguishable from normal HTTP payload, an HMAC verification routine using a pre-shared key, and integration hooks into the relay's post-handshake data path.
- Objective Evidence:
  - exploratory, no concrete precedent
- Why not primary: Focuses purely on cryptographic primitives while the relay core is the prerequisite foundation that must exist first.

### Alt-2: Protocol Continuity Engine
- Gist: Build an H2/H3 framing engine that ensures covert data is carried in syntactically valid HTTP/2 or HTTP/3 frames throughout the entire connection lifecycle. Includes a stream multiplexing layer mapping covert payloads onto legitimate H2/H3 streams, SETTINGS and flow-control fidelity matching common browser profiles, a continuity state machine preventing semantic discontinuity, and a covert-to-HTTP framing adapter for segmentation/reassembly.
- Objective Evidence:
  - exploratory, no concrete precedent
- Why not primary: Higher protocol complexity and larger implementation surface than the foundational relay core; depends on the relay existing to frame data through.

### Alt-3: Behavior Mimicry Framework
- Gist: Build a traffic-shaping subsystem with four modules — packet size distribution engine, timing model (RTT jitter, pacing, think-time), browser connection behavior simulator (multi-stream, keepalive, idle patterns), and HTTP/QUIC fingerprint layer — all driven by runtime profile configurations loaded from JSON/TOML, each encoding statistical parameters for one real browser/target scenario.
- Objective Evidence:
  - exploratory, no concrete precedent
- Why not primary: Depends on empirical traffic data corpora and ongoing profile maintenance; is an optimization layer rather than the foundational transport.

### Alt-4: Anti-Probe Defense
- Gist: Build a fail-open security policy decision layer with a ProbeClassifier that inspects incoming TLS sessions for probe signatures, a DecisionEngine routing all probe categories to safe outcomes indistinguishable from normal HTTPS relay, and a BehaviorNormalizer enforcing response timing and payload-size distributions matching the real-origin profile. Enforces the four core invariants: no distinguishable failure path, no semantic discontinuity, no observable protocol transition, all unauthenticated traffic remains legitimate.
- Objective Evidence:
  - exploratory, no concrete precedent
- Why not primary: Defensive strategy layer that adds value on top of the relay core but cannot function without the relay data plane existing first.

### Alt-5: Covert Channel Multiplexing
- Gist: Build a covert data multiplexing layer that assigns user data to specific H2/QUIC stream IDs, generates cover traffic on parallel streams, manages flow-control interaction to avoid timing/volume anomalies, and maps multiple internal logical connections onto distinct stream IDs within the same TLS session with lightweight steganographic internal demux headers.
- Objective Evidence:
  - exploratory, no concrete precedent
- Why not primary: Highest implementation complexity and most fragile component; depends on relay core, authentication, and protocol continuity all being in place first.

## Synthesis Notes

The alternatives are not competing directions but rather complementary layers in a stacked architecture. The Transcript-Bound Auth (Alt-1) and Protocol Continuity Engine (Alt-2) are the natural next steps after the TLS Relay Core, as they complete the "connect, authenticate, transport" pipeline. The Behavior Mimicry Framework (Alt-3) and Anti-Probe Defense (Alt-4) can be integrated incrementally as hardening layers. The Covert Channel Multiplexing (Alt-5) could benefit from borrowing the stream allocator design from Protocol Continuity Engine and the timing model from Behavior Mimicry Framework. In practice, a phased implementation starting with the relay core, then adding authentication and protocol continuity, would produce a minimally functional system before investing in traffic shaping and anti-probe hardening. A key cross-cutting concern is that all layers share a dependency on the technology stack choice (language, TLS library, async runtime) made during relay core implementation — this decision should be made with the full stack in mind to avoid later rework.

--- Original Design Draft End ---
