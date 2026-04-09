# Project Report: Cyber-Agent Hub (自主网络安全渗透与溯源平台)

## Title
**Cyber-Agent Hub: An Autonomous Penetration Testing and Forensics Platform driven by AI Agents**

## Team Members
- **Lead Developer**: [Your Name/Role] - Responsible for backend engine, AI logic, and IDS evasion loop.
- **Frontend Engineer**: [Member Name/Role] - Responsible for Vue 3 dashboard and Mermaid visualization.
- **Security Researcher**: [Member Name/Role] - Responsible for Snort configuration, vulnerability lab (Target), and GRC mapping.

## A Short Project Description
### Problem Addressed
Traditional penetration testing is manual, time-consuming, and often fails to bypass modern IDS/IPS systems consistently. Furthermore, generating expert-grade forensics reports that map findings to compliance standards (like NIST) requires significant manual effort.

### Purpose of the Project
To build an end-to-end autonomous "Recon-Analysis-Exploit-Evasion-Report" closed-loop platform using advanced AI Agents (DeepSeek). The project aims to demonstrate how AI can independently discover vulnerabilities through AST-based taint analysis and autonomously evolve attack payloads to evade network defenses in real-time.

## Project Content
### 1. System Architecture
The platform is built on a containerized microservices architecture:
- **Backend (Go)**: The "Brain" that coordinates scanning, AI reasoning, and log monitoring.
- **Frontend (Vue 3)**: A real-time monitoring dashboard using WebSockets.
- **IDS (Snort 3)**: A network defense layer providing feedback for payload mutation.
- **Target (Go/Vuln)**: A controlled environment for demonstrating exploitation.

### 2. Core Modules
- **Static Taint Analysis**: Uses Go's `ast` package to parse source code and identify high-risk "Sinks" (e.g., `os/exec.Command`).
- **AI Evasion Engine**: Integrates with DeepSeek Reasoner API to generate and refactor POCs. It utilizes a feedback loop: when Snort alerts are detected via `fsnotify`, the AI applies fragmentation or encoding to bypass the specific rule.
- **Dynamic Topology**: Automatically renders the attack path using **Mermaid.js**, providing a visual representation of the penetration stages.
- **Risk Quantification (ALE)**: Implements GRC-standard calculations ($ALE = SLE \times ARO$) to provide economic impact assessments.

### 3. Key Achievements
- Accomplished a 100% autonomous pipeline from URL input to report output.
- Successfully implemented an AI-driven "Self-healing" payload mechanism based on real-time IDS logs.
- Automated NIST SP 800-53/ISO 27001 compliance mapping for identified vulnerabilities.

## Conclusion
The Cyber-Agent Hub demonstrates that AI-driven autonomous agents can significantly enhance the efficiency and effectiveness of security assessments. By closing the loop between attack generation and defense feedback, the platform moves beyond simple script execution towards intelligent, adaptive security testing. Future work will involve expanding the toolset plugins and enhancing the multi-agent collaboration for complex internal network pivoting.
