package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

type Message struct {
	Username  string `json:"username"`
	Text      string `json:"text"`
	Timestamp string `json:"timestamp"`
}

var (
	messages []Message
	mu       sync.Mutex
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	http.HandleFunc("/messages", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"messages": messages})
	})

	http.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
			return
		}

		body, _ := io.ReadAll(r.Body)
		var data struct {
			Username string `json:"username"`
			Text     string `json:"text"`
		}

		if json.Unmarshal(body, &data) != nil || data.Text == "" || data.Username == "" {
			http.Error(w, "Invalid data", http.StatusBadRequest)
			return
		}

		msg := Message{Username: data.Username, Text: data.Text, Timestamp: time.Now().Format("2006-01-02 15:04:05")}
		mu.Lock()
		messages = append(messages, msg)
		mu.Unlock()

		fmt.Printf("[%s] %s: %s\n", msg.Timestamp, msg.Username, msg.Text)
		fmt.Fprintln(w, "OK")
	})

	fmt.Println("Server running on http://localhost:8080")
	os.Chdir("server")
	http.ListenAndServe(":8080", nil)
}
