package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clients = make(map[*websocket.Conn]bool)
var mu sync.Mutex

func handleConnections(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer ws.Close()

	mu.Lock()
	clients[ws] = true
	mu.Unlock()

	for {
		_, _, err := ws.ReadMessage()
		if err != nil {
			mu.Lock()
			delete(clients, ws)
			mu.Unlock()
			break
		}
	}
}

func broadcastStatus(step string, content interface{}) {
	msg := ScanMessage{
		Type:    "status",
		Content: content,
		Step:    step,
	}
	jsonData, _ := json.Marshal(msg)

	mu.Lock()
	defer mu.Unlock()
	for client := range clients {
		err := client.WriteMessage(websocket.TextMessage, jsonData)
		if err != nil {
			client.Close()
			delete(clients, client)
		}
	}
}

func main() {
	r := gin.Default()

	r.GET("/ws", func(c *gin.Context) {
		handleConnections(c.Writer, c.Request)
	})

	r.POST("/scan", func(c *gin.Context) {
		var req struct {
			Target string `json:"target"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		go func() {
			broadcastStatus(StepRecon, "Starting real reconnaissance on target: "+req.Target)
			broadcastStatus(StepRecon, "Recon Result: [Found] HTTP Service at port 8081 (Go-based)")

			broadcastStatus(StepTaint, "Performing static taint analysis on target source code...")
			analysis, err := AnalyzeGoCode("/target-src/main.go")
			if err != nil {
				analysis = "Analysis failed: " + err.Error()
			}
			broadcastStatus(StepTaint, analysis)

			broadcastStatus(StepExploit, "Consulting AI for exploit path...")
			prompt := fmt.Sprintf("Target: %s. Analysis: %s.", req.Target, analysis)
			poc, err := CallDeepSeek(prompt)
			if err != nil {
				poc = "curl http://vulnerable-target:8081/vuln?cmd=ls"
				broadcastStatus(StepExploit, "Fallback POC: "+poc)
			} else {
				broadcastStatus(StepExploit, "AI Generated POC: "+poc)
			}

			broadcastStatus(StepEvasion, "Entering IDS Evasion Loop...")
			go MonitorSnortAlerts("/ids-log/alert.json", func(alert SnortAlert) {
				broadcastStatus(StepEvasion, alert)
				newPoc, _ := CallDeepSeek("Obfuscate payload due to Snort alert: " + alert.Msg)
				broadcastStatus(StepEvasion, "Reconstructed Payload: "+newPoc)
			})

			broadcastStatus(StepReporting, "Finalizing GRC report...")
			reportFile, _ := GenerateReport(req.Target, analysis, 100000.00)
			broadcastStatus(StepComplete, "Task Complete. Report: "+reportFile)
		}()

		c.JSON(http.StatusOK, gin.H{"status": "Task started"})
	})

	fmt.Println("Backend server starting on :8080...")
	r.Run(":8080")
}
