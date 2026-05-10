# Chimney 核心逻辑与行为模型

---

# 1. 协议定位

Chimney 是一种：

```text
Behaviorally Indistinguishable Session-Parasitic Transport
```

即：

> 行为不可区分的会话寄生式隐匿传输系统。

其目标并非“伪装协议”，而是：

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
