# Chimney Transport Adapters / 传输层适配器

Integration adapters for [Xray-core](https://github.com/xtls/xray-core) and [sing-box](https://github.com/SagerNet/sing-box).

为 Xray-core 和 sing-box 提供的 Chimney 传输层集成适配器。

## Architecture / 架构

```
adapter/
├── adapter.go          # Public transport interfaces / 公共传输接口
├── xray/
│   ├── config.go       # Xray Config struct / Xray 配置结构体
│   ├── dialer.go       # Outbound dialer / 出站拨号器
│   └── listener.go     # Inbound listener / 入站监听器
├── singbox/
│   ├── config.go       # sing-box options / sing-box 配置选项
│   ├── outbound.go     # Client transport / 客户端传输
│   └── inbound.go      # Server transport / 服务端传输
└── README.md
```

Adapter files use Go build tags (`//go:build xray` and `//go:build singbox`) to isolate them from the core Chimney build. They are not compiled by default — only when building within the target platform's source tree.

适配器文件使用 Go build tag（`//go:build xray` 和 `//go:build singbox`）与 Chimney 核心构建隔离。默认不会编译这些文件——仅在目标平台源码树中构建时生效。

---

## Xray-core Integration / Xray-core 集成

### Setup / 安装步骤

1. Copy `adapter/xray/` to `transport/internet/chimney/` in your Xray-core source tree.
2. Uncomment the `init()` registration calls in `dialer.go` and `listener.go`.
3. Add the Chimney import path to your Xray build.

将 `adapter/xray/` 复制到 Xray-core 源码的 `transport/internet/chimney/` 目录，取消 `dialer.go` 和 `listener.go` 中 `init()` 注册调用的注释，然后在 Xray 构建中添加 Chimney 的 import 路径。

### Registration / 注册

The adapter registers via Xray's transport plugin system:

适配器通过 Xray 的传输插件系统注册：

```go
// dialer.go init()
internet.RegisterTransportDialer("chimney", Dial)

// listener.go init()
internet.RegisterTransportListener("chimney", Listen)
```

### Client Configuration / 客户端配置

```json
{
  "outbounds": [
    {
      "protocol": "vless",
      "settings": {
        "vnext": [{
          "address": "target.example.com",
          "port": 443,
          "users": [{"id": "uuid-here"}]
        }]
      },
      "streamSettings": {
        "network": "chimney",
        "chimneySettings": {
          "relay_addr": "relay.example.com:443",
          "shared_key": "my-secret-key",
          "browser_profile": "chrome"
        }
      }
    }
  ]
}
```

### Server Configuration / 服务端配置

```json
{
  "inbounds": [
    {
      "protocol": "vless",
      "settings": {
        "clients": [{"id": "uuid-here"}]
      },
      "streamSettings": {
        "network": "chimney",
        "chimneySettings": {
          "origin_addr": "real-origin.example.com:443",
          "shared_key": "my-secret-key",
          "sni_map": {
            "example.com": "origin.internal:443"
          },
          "replay_window": "30s"
        }
      }
    }
  ]
}
```

### Config Fields / 配置字段

| Field | Type | Client | Server | Description |
|-------|------|--------|--------|-------------|
| `relay_addr` | string | Required | - | Relay server address (host:port) |
| `shared_key` | string | Required | Required | Pre-shared key for HMAC authentication |
| `browser_profile` | string | Optional | - | TLS fingerprint: chrome, firefox, safari, ios, android |
| `origin_addr` | string | - | Required | Default origin server address (host:port) |
| `sni_map` | map | - | Optional | SNI hostname to origin address mapping |
| `replay_window` | string | - | Optional | Replay protection window (default: "30s") |

---

## sing-box Integration / sing-box 集成

### Setup / 安装步骤

1. Copy `adapter/singbox/` to `transport/v2ray/chimney/` in your sing-box source tree.
2. Register the transport in `transport/v2ray/registry.go` (or equivalent).
3. Add the Chimney import path to your sing-box build.

将 `adapter/singbox/` 复制到 sing-box 源码的 `transport/v2ray/chimney/` 目录，在 `transport/v2ray/registry.go` 中注册传输层，然后在 sing-box 构建中添加 Chimney 的 import 路径。

### Interfaces / 接口

The adapter implements sing-box's V2Ray transport interfaces:

适配器实现了 sing-box 的 V2Ray 传输接口：

- **Outbound**: `V2RayClientTransport` — `DialContext(ctx, network, address) (net.Conn, error)`
- **Inbound**: `V2RayServerTransport` — `Network() []string`, `Serve(net.Listener) error`, `ServePacket(net.PacketConn) error`, `Close() error`

### Client Configuration / 客户端配置

```json
{
  "outbounds": [
    {
      "type": "vless",
      "server": "target.example.com",
      "server_port": 443,
      "uuid": "uuid-here",
      "transport": {
        "type": "chimney",
        "relay_addr": "relay.example.com:443",
        "shared_key": "my-secret-key",
        "browser_profile": "chrome"
      }
    }
  ]
}
```

### Server Configuration / 服务端配置

```json
{
  "inbounds": [
    {
      "type": "vless",
      "listen": "::",
      "listen_port": 443,
      "users": [{"uuid": "uuid-here"}],
      "transport": {
        "type": "chimney",
        "origin_addr": "real-origin.example.com:443",
        "shared_key": "my-secret-key",
        "sni_map": {
          "example.com": "origin.internal:443"
        },
        "replay_window": "30s"
      }
    }
  ]
}
```

### Options Fields / 配置字段

Same as Xray config fields above. See table above for details.

与上方 Xray 配置字段相同，详见上方表格。

---

## How It Works / 工作原理

### Outbound (Client) Flow / 出站（客户端）流程

```
Application → VLESS/VMess → Chimney Dialer → utls TLS (browser fingerprint)
    → TCP → Chimney Relay → AuthFrame → Covert Tunnel → Application
```

1. Application sends data through proxy protocol (VLESS, VMess, Trojan, etc.)
2. Chimney dialer establishes TLS connection to relay with browser fingerprint
3. Client sends AuthFrame (HMAC-SHA256 transcript-bound) in first Application Data
4. Relay authenticates and establishes covert tunnel
5. Application data flows through covert frames embedded in TLS records

### Inbound (Server) Flow / 入站（服务端）流程

```
Client TCP → Chimney Listener → TLS Relay → Origin Server
                                  └→ AuthFrame? → Covert Tunnel → Handler
```

1. Listener accepts TCP connections on configured port
2. Each connection passes through Chimney relay pipeline
3. TLS handshake is relayed to real origin (non-terminating)
4. First Application Data inspected for AuthFrame
5. Auth success: covert tunnel established, connection passed to handler
6. Auth failure: transparent passthrough to origin (fail-open)

---

## Security Properties / 安全特性

- **Fail-open**: Authentication failure falls through to normal HTTPS passthrough — no distinguishable failure path
- **Transcript-bound auth**: AuthFrame is bound to the specific TLS session via transcript hash
- **Replay protection**: Timestamp + auth tag cache prevents replay attacks
- **Browser fingerprint**: Client TLS fingerprint matches real browser via utls
- **Cover traffic**: Padding and timing mimicry maintains traffic shape

---

## Build / 构建

These adapter files cannot be compiled standalone in the Chimney repository. They require the target platform's source code and dependencies.

适配器文件无法在 Chimney 仓库中独立编译，需要目标平台的源码和依赖。

```bash
# In Chimney repo: core builds without adapters / 核心构建不包含适配器
go build ./...

# In Xray-core repo with Chimney integrated / 在集成了 Chimney 的 Xray-core 仓库中
go build -tags xray ./...

# In sing-box repo with Chimney integrated / 在集成了 Chimney 的 sing-box 仓库中
go build -tags singbox ./...
```
