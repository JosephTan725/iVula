# Cyber-Agent Hub (自主网络安全渗透与溯源平台)

这是一个基于 AI Agent 的自主网络安全渗透测试平台原型，旨在实现从资产发现到漏洞挖掘、IDS 绕过及专家级报告生成的全自动化流程。

## 核心特性

- **AI 驱动的漏洞挖掘**：结合 Go AST 静态分析与 DeepSeek 大模型，自动识别源码中的敏感汇聚点（Sink）。
- **IDS 对抗与逃避**：实时监控 Snort 告警日志，通过 AI 动态重构（混淆/编码/分片）攻击载荷。
- **专家级 GRC 报告**：自动计算 ALE (Annual Loss Expectancy)，生成基于 Mermaid.js 的攻击路径图，并映射至 NIST SP 800-53/ISO 27001 合规项。
- **全闭环自动化**：支持从任务下发到报告输出的无人值守流程。

## 技术栈

- **后端**: Go (Gin, WebSocket, fsnotify)
- **前端**: Vue 3 (TypeScript, Element Plus, Mermaid.js)
- **安全组件**: Snort 3, Nmap, Scapy
- **AI 模型**: DeepSeek Reasoner (OpenAI-compatible API)
- **基础设施**: Docker Compose

## 快速开始

### 1. 配置 API Key
在 `.env` 文件或环境变量中配置：
```bash
export DEEPSEEK_API_KEY=your_api_key_here
```

### 2. 启动环境
```bash
docker-compose up --build
```

### 3. 访问平台
- 前端界面: `http://localhost:5173`
- 后端 API: `http://localhost:8080`
- 漏洞靶场: `http://localhost:8081`

## 项目结构

- `/backend`: Go 核心主控逻辑、AI 调用、IDS 监控、AST 分析及报告生成。
- `/frontend`: 基于 Vue 3 的实时监控仪表盘。
- `/ids`: Snort 容器化配置与实时告警目录。
- `/target`: 用于演示的命令注入（Command Injection）漏洞靶场。

## 自动化流程 (MVP)

1. **侦察 (Recon)**: 自动探测目标端口与服务。
2. **分析 (Analysis)**: 挂载目标源码，利用 AST 提取 `os/exec` 等危险函数上下文。
3. **利用 (Exploit)**: DeepSeek 根据分析结果生成初始 POC。
4. **逃避 (Evasion)**: 捕获 Snort 告警并触发 AI 进行 Payload 混淆（如 Hex 编码、流量分片）。
5. **归档 (Reporting)**: 生成 Markdown 报告，计算风险价值并可视化攻击路径。
