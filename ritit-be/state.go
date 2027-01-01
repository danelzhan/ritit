package main

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

var (
	savedMu sync.Mutex
	clients = make(map[chan string]struct{})
)

func handleWS(c *gin.Context) {
	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{
		OriginPatterns: []string{"localhost:3000"},
	})
	if err != nil {
		log.Printf("accept failed: %v", err)
		return
	}
	defer conn.CloseNow()

	ctx := context.Background()
	out := make(chan string, 16)

	savedMu.Lock()
	clients[out] = struct{}{}
	out <- documents[0].Content
	savedMu.Unlock()

	log.Print("before")
	go writeUpdates(ctx, conn, out)
	log.Print("after")

	for {
		log.Print("loop")
		kind, data, err := conn.Read(ctx)
		if err != nil {
			log.Printf("read failed: %v", err)
			return
		}

		log.Printf("received: %s", data)
		content, response := resolutionStub(data)
		if err := conn.Write(ctx, kind, response); err != nil {
			log.Print("write error")
		}

		log.Print("outputContent")
		updateContent(content)
		log.Print("backToLoop")
	}
}

func getInitialState() []byte {
	data, err := marshalUpdate(documents[0].Content)
	if err != nil {
		log.Print("Failed JSON Write")
		return nil
	}

	return data
}

func resolutionStub(data []byte) (string, []byte) {
	log.Print("resolution")
	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		log.Print("Failed JSON Parse")
		return "", nil
	}

	for i, doc := range documents {
		if doc.ID == state.Document {
			savedMu.Lock()
			documents[i].Content = state.Content
			savedMu.Unlock()
			break
		}
	}

	response, err := json.Marshal(state)
	if err != nil {
		log.Print("Failed JSON Write")
		return "", nil
	}

	log.Print("res done")
	return state.Content, response
}

func updateContent(content string) {
	log.Print("updateCalled")
	savedMu.Lock()
	defer savedMu.Unlock()

	documents[0].Content = content
	for out := range clients {
		log.Print("channelPushInstance")
		select {
		case out <- content:
			log.Print("pushedContent")
		default:
			log.Print("def")
			delete(clients, out)
			close(out)
		}
	}

	log.Print("terminated")
}

func marshalUpdate(content string) ([]byte, error) {
	return json.Marshal(State{
		Document:    documents[0].ID,
		Content:     content,
		CursorIndex: 0,
	})
}

func writeUpdates(ctx context.Context, conn *websocket.Conn, out <-chan string) {
	log.Print("goRoutine called")
	for content := range out {
		data, err := marshalUpdate(content)
		if err != nil {
			log.Print("JSON Write error")
		}

		if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
			log.Print("Write error")
			return
		}
	}
}
