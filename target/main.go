package main

import (
	"fmt"
	"log"
	"net/http"
	"os/exec"
)

func vulnHandler(w http.ResponseWriter, r *http.Request) {
	cmd := r.URL.Query().Get("cmd")
	if cmd != "" {
		fmt.Fprintf(w, "Executing: %s\n", cmd)
		// Classic Command Injection Vulnerability
		out, err := exec.Command("sh", "-c", cmd).CombinedOutput()
		if err != nil {
			fmt.Fprintf(w, "Error: %v\n", err)
		}
		fmt.Fprintf(w, "Result:\n%s", out)
	} else {
		fmt.Fprintf(w, "Usage: /vuln?cmd=ls")
	}
}

func main() {
	http.HandleFunc("/vuln", vulnHandler)
	log.Println("Vulnerable Target listening on :8081...")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}
