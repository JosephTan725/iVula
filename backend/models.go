package main

type ScanMessage struct {
	Type    string      `json:"type"`
	Content interface{} `json:"content"`
	Step    string      `json:"step"`
}

const (
	StepRecon     = "recon"
	StepTaint     = "taint"
	StepExploit   = "exploit"
	StepEvasion   = "evasion"
	StepReporting = "reporting"
	StepComplete  = "complete"
)
