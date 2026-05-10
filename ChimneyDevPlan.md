# <Plan Title>

## Goal Description
<Clear, direct description of what needs to be accomplished>

## Acceptance Criteria

Following TDD philosophy, each criterion includes positive and negative tests for deterministic verification.

- AC-1: <First criterion>
  - Positive Tests (expected to PASS):
    - <Test case that should succeed when criterion is met>
    - <Another success case>
  - Negative Tests (expected to FAIL):
    - <Test case that should fail/be rejected when working correctly>
    - <Another failure/rejection case>
  - AC-1.1: <Sub-criterion if needed>
    - Positive: <...>
    - Negative: <...>
- AC-2: <Second criterion>
  - Positive Tests: <...>
  - Negative Tests: <...>
...

## Path Boundaries

Path boundaries define the acceptable range of implementation quality and choices.

### Upper Bound (Maximum Acceptable Scope)
<Affirmative description of the most comprehensive acceptable implementation>
<This represents completing the goal without over-engineering>
Example: "The implementation includes X, Y, and Z features with full test coverage"

### Lower Bound (Minimum Acceptable Scope)
<Affirmative description of the minimum viable implementation>
<This represents the least effort that still satisfies all acceptance criteria>
Example: "The implementation includes core feature X with basic validation"

### Allowed Choices
<Options that are acceptable for implementation decisions>
- Can use: <technologies, approaches, patterns that are allowed>
- Cannot use: <technologies, approaches, patterns that are prohibited>

> **Note on Deterministic Designs**: If the draft specifies a highly deterministic design with no choices (e.g., "must use JSON format", "must use algorithm X"), then the path boundaries should reflect this narrow constraint. In such cases, upper and lower bounds may converge to the same point, and "Allowed Choices" should explicitly state that the choice is fixed per the draft specification.

## Feasibility Hints and Suggestions

> **Note**: This section is for reference and understanding only. These are conceptual suggestions, not prescriptive requirements.

### Conceptual Approach
<Text description, pseudocode, or diagrams showing ONE possible implementation path>

### Relevant References
<Code paths and concepts that might be useful>
- <path/to/relevant/component> - <brief description>

## Dependencies and Sequence

### Milestones
1. <Milestone 1>: <Description>
   - Phase A: <...>
   - Phase B: <...>
2. <Milestone 2>: <Description>
   - Step 1: <...>
   - Step 2: <...>

<Describe relative dependencies between components, not time estimates>

## Task Breakdown

Each task must include exactly one routing tag:
- `coding`: implemented by Claude
- `analyze`: executed via Codex (`/humanize:ask-codex`)

| Task ID | Description | Target AC | Tag (`coding`/`analyze`) | Depends On |
|---------|-------------|-----------|----------------------------|------------|
| task1 | <...> | AC-1 | coding | - |
| task2 | <...> | AC-2 | analyze | task1 |

## Claude-Codex Deliberation

### Agreements
- <Point both sides agree on>

### Resolved Disagreements
- <Topic>: Claude vs Codex summary, chosen resolution, and rationale

### Convergence Status
- Final Status: `converged` or `partially_converged`

## Pending User Decisions

- DEC-1: <Decision topic>
  - Claude Position: <...>
  - Codex Position: <...>
  - Tradeoff Summary: <...>
  - Decision Status: `PENDING` or `<User's final decision>`

## Implementation Notes

### Code Style Requirements
- Implementation code and comments must NOT contain plan-specific terminology such as "AC-", "Milestone", "Step", "Phase", or similar workflow markers
- These terms are for plan documentation only, not for the resulting codebase
- Use descriptive, domain-appropriate naming in code instead

## Output File Convention

This template is used to produce the main output file (e.g., `plan.md`).

### Translated Language Variant

When `alternative_plan_language` resolves to a supported language name through merged config loading, a translated variant of the output file is also written after the main file. Humanize loads config from merged layers in this order: default config, optional user config, then optional project config; `alternative_plan_language` may be set at any of those layers. The variant filename is constructed by inserting `_<code>` (the ISO 639-1 code from the built-in mapping table) immediately before the file extension:

- `plan.md` becomes `plan_<code>.md` (e.g. `plan_zh.md` for Chinese, `plan_ko.md` for Korean)
- `docs/my-plan.md` becomes `docs/my-plan_<code>.md`
- `output` (no extension) becomes `output_<code>`

The translated variant file contains a full translation of the main plan file's current content in the configured language. All identifiers (`AC-*`, task IDs, file paths, API names, command flags) remain unchanged, as they are language-neutral.

When `alternative_plan_language` is empty, absent, set to `"English"`, or set to an unsupported language, no translated variant is written. Humanize does not auto-create `.humanize/config.json` when no project config file is present.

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

The alternatives are not competing directions but rather complementary layers in a stacked architecture. The Transcript-Bound Auth (Alt-1) and Protocol Continuity Engine (Alt-2) are the most natural next steps after the TLS Relay Core, as they complete the "connect, authenticate, transport" pipeline. The Behavior Mimicry Framework (Alt-3) and Anti-Probe Defense (Alt-4) can be integrated incrementally as hardening layers. The Covert Channel Multiplexing (Alt-5) could benefit from borrowing the stream allocator design from Protocol Continuity Engine and the timing model from Behavior Mimicry Framework. In practice, a phased implementation starting with the relay core, then adding authentication and protocol continuity, would produce a minimally functional system before investing in traffic shaping and anti-probe hardening. A key cross-cutting concern is that all layers share a dependency on the technology stack choice (language, TLS library, async runtime) made during relay core implementation — this decision should be made with the full stack in mind to avoid later rework.

--- Original Design Draft End ---
