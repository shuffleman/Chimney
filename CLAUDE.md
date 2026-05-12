该项目是作为一个传输层，后期会集成到Xray-core和sing-box，生成的文档需要中英文双语版本

## 项目文档

- **ARCHITECTURE.md** — 完整项目指南（架构、API、数据流、编码规范），供 AI 协作开发使用
- **ChimneyDevPlan.md** — 完整实现计划（验收标准、任务分解）
- **adapter/README.md** — Xray-core 和 sing-box 集成说明

## 已决策的技术选型

- 语言: Go
- TLS: crypto/tls (中继) + utls/refraction-networking/utls (客户端浏览器指纹)
- HTTP/2: x/net/http2
- HTTP/3: quic-go
- 认证: TLS Application Data 嵌入 AuthFrame (HMAC-SHA256 transcript-bound)
- 传输: TLS Records + H2 + H3 全覆盖
- 平台: Linux + Windows 同等优先级
- 配置: TOML
- 实现计划: ChimneyDevPlan.md