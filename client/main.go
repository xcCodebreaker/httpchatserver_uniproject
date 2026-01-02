package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	var username string
	fmt.Print("Username: ")
	fmt.Scanln(&username)
	if username == "" {
		fmt.Println("Username required!")
		return
	}

	fmt.Printf("Chat as %s (type 'exit' to quit)\n", username)
	for {
		var text string
		fmt.Print("> ")
		fmt.Scanln(&text)

		if text == "exit" {
			break
		}
		if text == "" {
			continue
		}

		payload, _ := json.Marshal(map[string]string{"username": username, "text": text})
		resp, err := http.Post("http://localhost:8080/send", "application/json", bytes.NewBuffer(payload))

		if err != nil || resp.StatusCode != 200 {
			fmt.Println("Error sending message")
		} else {
			fmt.Println("✓ Sent")
		}
		if resp != nil {
			resp.Body.Close()
		}
	}
}
