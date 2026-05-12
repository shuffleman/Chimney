# Chimney Project Guide / 项目指南

> This document provides a comprehensive reference for AI agents collaborating on the Chimney project. It covers architecture, package boundaries, data flow, coding conventions, and current implementation status.

> 本文档为 AI 协作开发提供完整参考，涵盖架构、包边界、数据流、编码规范和当前实现状态。

---

## 1. Project Overview / 项目概述

Chimney is a **Behaviorally Indistinguishable Session-Parasitic Transport** system. It parasitizes real TLS sessions by acting as a pass-through relay between a client and a real origin server. The relay never terminates TLS — it forwards raw bytes, inspects the first TLS Application Data record for an AuthFrame, and either enters covert transport mode (authenticated) or continues as a normal HTTPS relay (unauthenticated).

Chimney 是**行为不可区分的会话寄生式隐匿传输系统**。通过在客户端和真实源站之间充当透传中继，寄生真实 TLS 会话。中继不终止 TLS，而是转发原始字节，检查首个 TLS Application Data 记录中的 AuthFrame，认证成功进入隐匿传输模式，失败则继续作为普通 HTTPS 中继。

**Module path / 模块路径**: `github.com/chimney-project/chimney`
**Language / 语言**: Go 1.25.4
**Platforms / 平台**: Linux + Windows (equal priority / 同等优先级)

---

## 2. Technology Stack / 技术栈

| Component / 组件 | Library / 库 | Purpose / 用途 |
|---|---|---|
| TLS Relay / TLS 中继 | `crypto/tls` (stdlib) | Non-terminating raw byte forwarding / 不终止 TLS 的原始字节转发 |
| Client Fingerprint / 客户端指纹 | `github.com/refraction-networking/utls` v1.8.2 | Browser-like TLS ClientHello / 浏览器级 TLS 握手指纹 |
| HTTP/2 | `golang.org/x/net/http2` v0.43.0 | H2 stream-based covert transport / H2 流式隐匿传输 |
| HTTP/3 / QUIC | `github.com/quic-go/quic-go` v0.59.0 | H3 QUIC stream-based covert transport / H3 QUIC 流式隐匿传输 |
| Config / 配置 | `github.com/BurntSushi/toml` v1.6.0 | TOML configuration parsing / TOML 配置解析 |
| Auth / 认证 | `crypto/hmac` + `crypto/sha256` (stdlib) | HMAC-SHA256 transcript-bound authentication / 绑定 TLS 记录的 HMAC 认证 |

---

## 3. Architecture / 架构

### 3.1 Package Dependency Graph / 包依赖图

```
                          ┌─────────────────┐
                          │   cmd/chimney-*  │  Entry points / 入口
                          └────────┬────────┘
                                   │
              ┌────────────────────┼────────────────────┐
              │                    │                     │
    ┌─────────▼──────────┐  ┌─────▼──────┐  ┌──────────▼──────────┐
    │ adapter/xray/      │  │ adapter/   │  │ adapter/singbox/    │
    │ (build tag: xray)  │  │ adapter.go │  │ (build tag: singbox)│
    └─────────┬──────────┘  └────────────┘  └──────────┬──────────┘
              │                                          │
    ┌─────────▼──────────────────────────────────────────▼──────────┐
    │                                                                │
    │  ┌──────────────┐    ┌──────────────┐                        │
    │  │ relay/       │    │ client/      │                        │
    │  │ (server-side)│    │ (client-side)│                        │
    │  └──────┬───────┘    └──────┬───────┘                        │
    │         │                   │                                 │
    │    ┌────┼───────┬───────┬───┼──────┬──────────┐              │
    │    │    │       │       │   │      │          │              │
    │  ┌─▼─┐ ┌▼──┐ ┌──▼──┐ ┌▼──┐ ┌▼───┐ ┌▼──────┐ ┌▼────┐      │
    │  │tls│ │aut│ │conf │ │tra│ │mim│ │tlspar│ │(main)│     │
    │  │par│ │h  │ │ig   │ │nsp│ │icr│ │se    │ │.go  │      │
    │  │se │ │   │ │     │ │ort│ │y  │ │      │ │stub │      │
    │  └───┘ └───┘ └─────┘ └───┘ └───┘ └──────┘ └─────┘      │
    │                                                                │
    │  Leaf packages (no cross-deps) / 叶子包（无交叉依赖）         │
    └────────────────────────────────────────────────────────────────┘
```

### 3.2 Leaf Packages (No Internal Cross-Dependencies) / 叶子包

These packages are self-contained and have no dependencies on other internal packages:
这些包是独立的，不依赖其他内部包：

| Package / 包 | Purpose / 用途 | Key Exports / 关键导出 |
|---|---|---|
| `internal/config` | TOML configuration loading / 配置加载 | `Config`, `ClientConfig`, `Load()`, `LoadClient()` |
| `internal/tlsparse` | TLS record header parsing, SNI extraction, handshake detection / TLS 记录解析 | `RecordHeader`, `PeekRecordHeader()`, `ExtractSNI()`, `HandshakeDetector` |
| `internal/auth` | AuthFrame serialization, HMAC verification, replay protection / 认证帧与防重放 | `AuthFrame`, `TranscriptHasher`, `ReplayCache`, `ComputeAuthTag()`, `VerifyAuthTag()` |
| `internal/transport` | Covert frame serialization, H2/H3 transports, session state / 隐匿帧与传输 | `CovertFrame`, `SessionState`, `H2CovertTransport`, `H3CovertTransport` |
| `internal/mimicry` | Padding engine, timing model / 填充引擎与时间模型 | `PaddingEngine`, `TimingModel` |

### 3.3 Orchestration Packages / 编排包

These packages consume leaf packages and implement the core logic:
这些包使用叶子包，实现核心逻辑：

| Package / 包 | Role / 角色 | Depends On / 依赖 |
|---|---|---|
| `internal/relay` | Server-side TLS relay pipeline / 服务端 TLS 中继管线 | `auth`, `config`, `mimicry`, `tlsparse`, `transport` |
| `internal/client` | Client-side covert tunnel establishment / 客户端隐匿隧道建立 | `auth`, `config`, `transport` |

### 3.4 Adapter Layer / 适配器层

Build-tagged integration code for external proxy frameworks:
使用 build tag 隔离的外部代理框架集成代码：

| Package / 包 | Build Tag | Target / 目标 | Key Exports / 关键导出 |
|---|---|---|---|
| `adapter` | (none) | Public interfaces / 公共接口 | `TransportDialer`, `TransportListener`, `ConnHandler` |
| `adapter/xray` | `xray` | Xray-core transport plugin / 传输插件 | `Config`, `Dial()`, `Listen()`, `Listener` |
| `adapter/singbox` | `singbox` | sing-box V2Ray transport / 传输层 | `TransportOptions`, `Outbound`, `Inbound` |

---

## 4. Data Flow / 数据流

### 4.1 Server-Side (Relay) Pipeline / 服务端中继管线

```
TCP Accept
    │
    ▼
PeekRecordHeader ──► Read ClientHello
    │                      │
    │                 ExtractSNI ──► resolveOrigin(sni)
    │                      │
    │                 Dial Origin (TCP)
    │                      │
    │                 Forward First Record ──► FeedClientHello(hasher)
    │                      │
    ▼                      ▼
relayHandshake ◄─────── concurrent goroutines
    │                 ├─ forwardClientHandshake (client→origin)
    │                 └─ forwardOriginHandshake (origin→client, FeedServerHello)
    │
    ▼
HandshakeDetector.IsComplete()?
    │
    ▼ Yes
routeSession ──► Read first Application Data record
    │
    ├─ Deserialize as AuthFrame ──► VerifyAuthTag ──► CheckAndStore (replay)
    │       │
    │       ├─ SUCCESS: TransitionToCovert ──► return clientConn (covert tunnel)
    │       │                                         │
    │       │                                   relayCovertTunnel
    │       │                                   ├─ client→origin: deserialize CovertFrame, forward data
    │       │                                   └─ origin→client: wrap as CovertFrame, pad, inject cover traffic
    │       │
    │       └─ FAILURE (any): goto passthrough
    │
    └─ PASSTHROUGH: StayPassthrough ──► forward first record to origin
                                           └─ spliceBidirectional (io.Copy both ways)
```

### 4.2 Client-Side Pipeline / 客户端管线

```
Dial(network, addr)
    │
    ▼
TCP connect to RelayAddr
    │
    ▼
utls.UClient with BrowserProfile fingerprint ──► HandshakeContext
    │
    ▼
computeClientTranscript (from utls handshake state: ClientHello + ServerHello raw)
    │
    ▼
ComputeAuthTag(transcriptHash, sharedKey) ──► Construct AuthFrame ──► Serialize
    │
    ▼
padToHTTPSize (mimic HTTP POST body size)
    │
    ▼
tlsConn.Write(paddedAuth)
    │
    ▼
Return covertConn{Conn: tlsConn}
    ├── Read: frameReader ──► DeserializeFrame ──► extract payload
    └── Write: wrap in CovertFrame{Type: Data} ──► Serialize ──► write
```

---

## 5. Wire Formats / 线路格式

### 5.1 AuthFrame (in `internal/auth`)

```
┌──────────┬───────────┬───────────────┬────────────┬──────────┐
│ version  │ timestamp │ client_id_len │ client_id  │ auth_tag │
│ 1 byte   │ 8 bytes   │ 4 bytes       │ N bytes    │ 32 bytes │
│ (uint8)  │ (int64 BE)│ (uint32 BE)   │            │          │
└──────────┴───────────┴───────────────┴────────────┴──────────┘

Minimum size: 1 + 8 + 4 + 0 + 32 = 45 bytes
auth_tag = HMAC-SHA256(transcript_hash, shared_key)
transcript_hash = SHA-256(ClientHello_bytes || ServerHello_bytes)
```

### 5.2 CovertFrame (in `internal/transport`)

```
┌──────┬────────┬─────────┐
│ type │ length │ payload │
│ 1B   │ 4B BE  │ N bytes │
└──────┴────────┴─────────┘

Frame types: 0=Data, 1=Padding, 2=Close
Maximum payload: 16379 bytes (16384 - 5 header)
```

### 5.3 H3 Covert Frame (in `internal/transport`)

```
┌─────────────┬────────┬─────────┐
│ stream_type │ length │ payload │
│ 1B          │ 4B BE  │ N bytes │
└─────────────┴────────┴─────────┘
Maximum payload: 16384 bytes
```

---

## 6. API Reference / API 参考

### 6.1 `internal/config`

```go
// Server config (loaded from TOML)
type Config struct {
    Relay   RelayConfig
    Origin  OriginConfig
    Auth    AuthConfig
    Mimicry MimicryConfig
}

type ClientConfig struct {
    RelayAddr      string
    SharedKey      string
    SOCKS5Addr     string
    BrowserProfile string  // "chrome"|"firefox"|"safari"|"ios"|"android"
}

func Load(path string) (*Config, error)           // Server config
func LoadClient(path string) (*ClientConfig, error) // Client config
```

### 6.2 `internal/relay`

```go
func New(cfg *config.Config) (*Relay, error)

// Run starts the relay server (blocking). Accepts connections in a loop.
func (r *Relay) Run(ctx context.Context) error

// HandleConn processes a single connection through the Chimney pipeline.
// Returns the covert net.Conn on auth success, nil on passthrough.
// This is the public API used by adapter/xray and adapter/singbox.
func (r *Relay) HandleConn(ctx context.Context, clientConn net.Conn) (net.Conn, error)
```

### 6.3 `internal/client`

```go
func New(cfg *config.ClientConfig) *Client

// Dial connects to relay, performs TLS handshake with browser fingerprint,
// sends AuthFrame, returns a net.Conn representing the covert tunnel.
func (c *Client) Dial(ctx context.Context, network, addr string) (net.Conn, error)
```

### 6.4 `internal/auth`

```go
func ComputeTranscriptHash(clientHello, serverHello []byte) []byte  // SHA-256
func ComputeAuthTag(transcriptHash, sharedKey []byte) []byte        // HMAC-SHA256
func VerifyAuthTag(transcriptHash, sharedKey, providedTag []byte) bool
func Deserialize(data []byte) (*AuthFrame, error)

type TranscriptHasher struct { ... }  // Incremental transcript hash builder
func NewTranscriptHasher() *TranscriptHasher
func (h *TranscriptHasher) FeedClientHello(raw []byte)
func (h *TranscriptHasher) FeedServerHello(raw []byte)
func (h *TranscriptHasher) Sum() ([]byte, error)

type ReplayCache struct { ... }  // Time-windowed replay protection
func NewReplayCache(window time.Duration) *ReplayCache
func (c *ReplayCache) CheckAndStore(authTag []byte) bool
```

### 6.5 `internal/transport`

```go
// Covert frame
type CovertFrame struct { Type uint8; Payload []byte }
func DeserializeFrame(r io.Reader) (*CovertFrame, error)
func (f *CovertFrame) Serialize() ([]byte, error)

// Session state machine
type SessionState struct { ... }
func NewSessionState() *SessionState
func (s *SessionState) Mode() SessionMode          // ModePassthrough or ModeCovert
func (s *SessionState) TransitionToCovert()
func (s *SessionState) StayPassthrough()

// H2 covert transport
type H2CovertTransport struct { ... }
func NewH2CovertTransport(conn net.Conn) *H2CovertTransport
func (t *H2CovertTransport) WriteCovertData(data []byte) error
func (t *H2CovertTransport) ReadCovertData() ([]byte, error)
func ChromeDefaultSettings() map[http2.SettingID]uint32
func FirefoxDefaultSettings() map[http2.SettingID]uint32

// H3 covert transport
type H3CovertTransport struct { ... }
func NewH3CovertTransportClient(ctx context.Context, addr string, tlsConf *tls.Config) (*H3CovertTransport, error)
func NewH3CovertTransport(conn *quic.Conn) *H3CovertTransport
func (t *H3CovertTransport) OpenCovertStream(ctx context.Context) (*quic.Stream, error)
func (t *H3CovertTransport) WriteCovertData(stream *quic.Stream, data []byte) error
```

### 6.6 `internal/tlsparse`

```go
type RecordHeader struct { ContentType uint8; Version uint16; Length uint16 }
func ParseRecordHeader(buf []byte) (RecordHeader, error)
func PeekRecordHeader(r io.Reader) (RecordHeader, []byte, error)  // returns header + raw 5 bytes
func ExtractSNI(handshakeMsg []byte) (string, error)

type HandshakeDetector struct { ... }
func NewHandshakeDetector() *HandshakeDetector
func (d *HandshakeDetector) Feed(h RecordHeader) bool  // true while handshake phase
func (d *HandshakeDetector) IsComplete() bool
```

### 6.7 `internal/mimicry`

```go
type PaddingEngine struct { ... }
func NewPaddingEngine() *PaddingEngine
func (e *PaddingEngine) Pad(payload []byte, blockSize int) []byte
func (e *PaddingEngine) Strip(padded []byte, actualLen int) []byte

type TimingModel struct { ... }
func NewTimingModel(baseRTT time.Duration) *TimingModel
func (t *TimingModel) PacingDelay() time.Duration
func (t *TimingModel) ThinkTime() time.Duration
func (t *TimingModel) BurstInterval() time.Duration
```

---

## 7. File Layout / 文件结构

```
chimney/
├── main.go                         # Stub placeholder / 占位入口
├── go.mod                          # Module: github.com/chimney-project/chimney
├── CLAUDE.md                       # Project instructions (this file is read by AI)
├── ChimneyDevPlan.md               # Full implementation plan / 完整实现计划
│
├── cmd/
│   ├── chimney-relay/main.go       # Relay server entry point / 中继服务入口
│   └── chimney-client/main.go      # Client stub entry point / 客户端入口（未完成）
│
├── internal/
│   ├── config/
│   │   ├── config.go               # Config structs + TOML loading
│   │   └── config_test.go          # 4 tests
│   ├── tlsparse/
│   │   ├── record.go               # TLS record header parser
│   │   ├── sni.go                  # ClientHello SNI extraction
│   │   ├── handshake.go            # Handshake boundary detector
│   │   ├── record_test.go          # Tests
│   │   └── sni_test.go             # Tests
│   ├── auth/
│   │   ├── auth.go                 # AuthFrame, TranscriptHasher, ReplayCache
│   │   └── auth_test.go            # 7 tests
│   ├── transport/
│   │   ├── frame.go                # CovertFrame serialization
│   │   ├── session.go              # Session state machine
│   │   ├── h2.go                   # HTTP/2 covert transport
│   │   ├── h3.go                   # HTTP/3 QUIC covert transport
│   │   ├── frame_test.go           # Tests
│   │   └── session_test.go         # 3 tests
│   ├── mimicry/
│   │   ├── padding.go              # Packet padding engine
│   │   ├── timing.go               # Timing model (RTT jitter, pacing)
│   │   └── mimicry_test.go         # 8 tests
│   ├── client/
│   │   └── client.go               # Client: utls fingerprint + AuthFrame + covertConn
│   └── relay/
│       ├── relay.go                # Relay: full pipeline (accept → TLS → auth → covert/passthrough)
│       └── relay_test.go           # 8 tests
│
├── adapter/
│   ├── adapter.go                  # Public interfaces: TransportDialer, TransportListener
│   ├── README.md                   # Integration documentation (bilingual)
│   ├── xray/                       # Xray-core adapter (build tag: xray)
│   │   ├── config.go               # Config struct (JSON-tagged)
│   │   ├── dialer.go               # Dial() + extractConfig()
│   │   └── listener.go             # Listener struct + Serve() + parseReplayWindow()
│   └── singbox/                    # sing-box adapter (build tag: singbox)
│       ├── config.go               # TransportOptions struct
│       ├── outbound.go             # Outbound: DialContext + Close
│       └── inbound.go              # Inbound: Serve + ServePacket + Close
│
├── .humanize/
│   ├── bitlesson.md                # Lessons learned across rounds
│   └── rlcr/chimney/
│       ├── goal-tracker.md         # Implementation progress tracker
│       ├── round-0-summary.md      # Round 0 summary
│       └── round-1-summary.md      # Round 1 summary (all core tasks complete)
│
└── (config files, go.sum, etc.)
```

---

## 8. Configuration / 配置

### 8.1 Server Config (TOML) / 服务端配置

```toml
[relay]
listen_addr = "0.0.0.0:443"

[origin]
default = "real-origin.example.com:443"
[origin.sni_map]
"example.com" = "origin.internal:443"
"other.com" = "other.internal:8443"

[auth]
shared_key = "my-secret-key"
replay_window = "30s"

[mimicry]
browser_profile = "chrome"
```

### 8.2 Client Config (TOML) / 客户端配置

```toml
relay_addr = "relay.example.com:443"
shared_key = "my-secret-key"
socks5_addr = "127.0.0.1:1080"
browser_profile = "chrome"
```

---

## 9. Test Suite / 测试套件

Total: **39 tests** across 6 packages.

| Package / 包 | Test Count / 测试数 | Coverage Focus / 覆盖范围 |
|---|---|---|
| `internal/auth` | 7 | AuthFrame serialize/deserialize, HMAC verify, transcript hash, replay cache |
| `internal/config` | 4 | Config loading, client config, missing file, missing required field |
| `internal/mimicry` | 8 | Padding engine (basic/empty/default/strip), timing model (pacing/RTT/think/burst) |
| `internal/relay` | 8 | SNI resolution, covert frame round-trip, splice, handshake buffer, AuthFrame integration |
| `internal/tlsparse` | 7 | Record header parsing, SNI extraction, handshake detection |
| `internal/transport` | 5 | Frame serialize/deserialize, session state transitions |

```bash
# Run all tests / 运行所有测试
go test ./internal/...

# Build verification / 构建验证
go build ./...

# Cross-platform build / 跨平台构建
GOOS=linux GOARCH=amd64 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

---

## 10. Implementation Status / 实现状态

### Completed / 已完成

| Milestone / 里程碑 | Status / 状态 | Details / 详情 |
|---|---|---|
| M1: Project Foundation & TCP Relay | Done | Module scaffolding, TCP acceptor, origin connector, bidirectional splice |
| M2: TLS Record Inspection | Done | Record header parser, SNI extraction, handshake boundary detection |
| M3: Transcript-Bound Authentication | Done | TranscriptHasher, AuthFrame, HMAC-SHA256, ReplayCache |
| M4: Session Mode State Machine | Done | Passthrough ↔ Covert transition, fail-open behavior |
| M5: Protocol Continuity Engine | Done | TLS Records, H2 stream transport, H3 QUIC transport |
| M6: Behavior Mimicry | Done | PaddingEngine, TimingModel, utls browser fingerprints |
| Adapter Layer | Done | Xray-core + sing-box integration adapters with build tags |

### Deferred / 待后续 / TODO

| Item / 项目 | Priority / 优先级 | Notes / 备注 |
|---|---|---|
| Client SOCKS5 proxy loop | Medium | `cmd/chimney-client/main.go` is a stub; needs actual SOCKS5 → covert tunnel loop |
| End-to-end TLS relay integration test | Medium | Requires real TLS certificate + network; existing tests are unit-level |
| H2/H3 integration with relay | Medium | H2/H3 transports are standalone; not yet wired into relay pipeline |
| Anti-probe timing side-channel audit | High | Timing consistency between auth-success and auth-failure paths |
| Configuration hot-reload | Low | SIGHUP or file-watch based config rotation |
| Logging discipline enforcement | High | Logs must not distinguish auth-success from auth-failure |
| Flow control for H2/H3 | Low | Stream management and flow-control interaction |
| Covert channel multiplexing | Low | Multiple logical tunnels per TLS session |

---

## 11. Coding Conventions / 编码规范

1. **No workflow markers in code**: Do not use "AC-", "Milestone", "Phase", "Step" in code or comments.
2. **Minimal comments**: Only add comments when the WHY is non-obvious (hidden constraint, subtle invariant, workaround).
3. **No emojis**: Unless explicitly requested by the user.
4. **Build tags for adapters**: Adapter files MUST use `//go:build xray` or `//go:build singbox`. They are not compiled in the core Chimney build.
5. **quic-go v0.59.0**: Uses concrete types (`*quic.Conn`, `*quic.Stream`), NOT interfaces (`quic.Connection`, `quic.Stream`).
6. **utls fingerprint**: Always use pointer types. `utls.ClientHelloID` is a value type but `utls.UClient()` returns `*utls.UConn`.
7. **Fail-open invariant**: Authentication failure MUST produce identical observable behavior to a normal HTTPS relay. Never emit errors, TLS alerts, or RST specific to auth failure.
8. **No reflect-based unsafe hacks**: Do not access `crypto/tls` internal buffers via reflect. Use utls for fingerprint needs, raw TCP for relay.
9. **Cross-platform**: Code must work on both Linux and Windows. No platform-specific syscalls without a fallback.
10. **Bilingual documentation**: All generated documentation must be in both English and Chinese (中文).

---

## 12. Key Design Decisions / 关键设计决策

| Decision / 决策 | Choice / 选择 | Rationale / 理由 |
|---|---|---|
| Language | Go | Faster dev velocity; utls provides browser fingerprinting; goroutines for concurrency |
| TLS handling | Non-terminating relay | Core design invariant: relay must never terminate TLS |
| Auth embedding | TLS Application Data | Follows draft spec; avoids distinguishable protocol artifacts |
| Auth binding | HMAC-SHA256(transcript_hash, shared_key) | Binds auth to specific TLS session; prevents cross-session replay |
| Probe defense | Fail-open | Auth failure = normal HTTPS relay; no distinguishable failure path |
| Transport scope | TLS Records + H2 + H3 | Full coverage from the start |
| Platform priority | Linux = Windows | Equal priority per project requirement |
| Config format | TOML | Simple, human-readable, Go-native via BurntSushi/toml |
| Adapter isolation | Build tags | Clean separation; adapters don't pollute core build |

---

## 13. Known Pitfalls / 已知陷阱

### quic-go v0.59.0 API

```go
// WRONG / 错误:
var conn quic.Connection
var stream quic.Stream

// CORRECT / 正确:
var conn *quic.Conn
var stream *quic.Stream
// Stream.Read() has pointer receiver, so *quic.Stream satisfies io.Reader
```

### PeekRecordHeader is Non-Consuming

`PeekRecordHeader` reads exactly 5 bytes and returns both the parsed `RecordHeader` and the raw bytes. The caller MUST forward the raw bytes to the origin — they are NOT consumed from the stream perspective of the relay.

`PeekRecordHeader` 读取 5 字节并返回解析后的 `RecordHeader` 和原始字节。调用者必须将原始字节转发给源站——它们并未从流中消费。

### HandleConn Return Values

```go
conn, err := relay.HandleConn(ctx, clientConn)
// err != nil           → connection error, clientConn already closed
// conn != nil, err=nil → covert mode: conn is the covert tunnel (clientConn wrapper)
// conn == nil, err=nil → passthrough mode: bidirectional splice already done
```

### Relay Never Terminates TLS

The relay operates at the raw TCP level. It does NOT call `tls.Server()` or `tls.Client()` on the client connection. It reads raw bytes, parses TLS record headers for routing decisions, and forwards everything byte-identically.

---

## 14. When Adding New Features / 添加新功能时

1. **Understand the pipeline**: Read `internal/relay/relay.go` `HandleConn()` to understand the full server-side pipeline. Read `internal/client/client.go` `Dial()` for the client-side pipeline.
2. **Respect the dependency graph**: Leaf packages (`tlsparse`, `auth`, `transport`, `mimicry`, `config`) must NOT import orchestration packages (`relay`, `client`).
3. **Maintain fail-open**: Any new authentication or routing logic must preserve the fail-open invariant — unauthenticated traffic must always produce normal HTTPS relay behavior.
4. **Add tests**: Each new package or significant function should have corresponding tests in `*_test.go` files.
5. **Check build tags**: If modifying adapter files, ensure they still have the correct `//go:build` tags.
6. **Run all tests**: `go test ./internal/...` must pass before considering work done.
7. **Cross-platform build**: `GOOS=linux GOARCH=amd64 go build ./...` and `GOOS=windows GOARCH=amd64 go build ./...` must both succeed.

---

## 15. Configuration for AI Assistants / AI 助手配置

This project uses CLAUDE.md as the primary instruction file for AI assistants. Key directives:
本项目使用 CLAUDE.md 作为 AI 助手的主要指令文件。关键指令：

- Documentation must be bilingual (English + Chinese) / 文档必须中英双语
- The project is a transport layer for integration into Xray-core and sing-box / 本项目是传输层，将集成到 Xray-core 和 sing-box
- All technology choices are finalized (see Section 2) / 所有技术选型已确定（见第 2 节）
- Implementation plan is in `ChimneyDevPlan.md` / 实现计划见 `ChimneyDevPlan.md`
