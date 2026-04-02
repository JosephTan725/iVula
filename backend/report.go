package main

import (
	"fmt"
	"os"
)

func GenerateReport(target string, analysis string, ale float64) (string, error) {
	report := fmt.Sprintf(`# Cyber-Agent Hub: Vulnerability & Forensics Report
## 1. Executive Summary
Target: %s
Found vulnerability: Command Injection
Risk Level: CRITICAL

## 2. Technical Details
- **Taint Analysis**: %s
- **POC Payload**: curl http://target:8081/vuln?cmd=...

## 3. Risk Assessment (GRC)
- **ALE (Annual Loss Expectancy)**: $%.2f
- **NIST SP 800-53 Mapping**: AC-2 (Account Management), SI-10 (Information Input Validation)

## 4. Attack Path Visualization
%s
graph LR
    A[Recon] --> B[Identification] --> C[Exploitation] --> D[Exfiltration]
%s

## 5. Defense & Forensics
AI Insight: This attack leaves logs in /var/log/auth.log with traces of "sh -c".
Recommended fix: Use parameterized input and avoid direct shell execution.
`, target, analysis, ale, "```mermaid", "```")

	err := os.WriteFile("report.md", []byte(report), 0644)
	return "report.md", err
}
