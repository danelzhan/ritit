package main

import (
  "log"
  "encoding/json"
  "context"
  "sync"

  "github.com/gin-gonic/gin"
  "github.com/coder/websocket"
)


var savedMu sync.Mutex
var clients = make(map[chan string]struct{})

func handleWS (c *gin.Context) {

	conn, err := websocket.Accept(
		c.Writer, 
		c.Request, 
		&websocket.AcceptOptions {OriginPatterns: []string{"localhost:3000"},},
	)

	if err != nil {
		log.Printf("accept failed: %v", err)
		return 
	}

	// scheudles for when the function returns
	defer conn.CloseNow()
	
	
	ctx := context.Background()

	out := make(chan string, 16)
	savedMu.Lock()
	clients[out] = struct{}{}
	out <- documents[0].Content
	savedMu.Unlock()

	go clearChannelQueue(ctx, conn, out)

	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			log.Printf("read failed: %v", err)
			return
		}

		log.Printf("received: %s", data)
		outputContent, outputData := resolutionStub(data)

		err = conn.Write(ctx, kind, outputData)
		if err != nil {
			log.Printf("write error")
		}

		updateContent(outputContent)

	}

}
// TODO
func getInitialState () []byte{

	state := State{
		Document: documents[0].ID,
		Content: documents[0].Content,
		CursorIndex: 0,
	}

	data, err := json.Marshal(state)
	if err != nil {
		log.Printf("Failed JSON Write")
		return nil
	}

	return data

}

// TODO
func resolutionStub (data []byte) (string, []byte) {
	log.Printf("resolution")
	var state State	
	err := json.Unmarshal(data, &state)
	if err != nil {
		log.Printf("Failed JSON Parse")
		return "", nil
	}

	text := state.Content
	documentId := state.Document

	for i, d := range documents {
		if d.ID == documentId {
			savedMu.Lock()
			documents[i].Content = text
			savedMu.Unlock()
			break
		}
	}

	state = State{
		Document: documentId,
		Content: text,
		CursorIndex: state.CursorIndex,
	}

	outputData, err:= json.Marshal(state)
	if err != nil {
		log.Printf("Failed JSON Write")
		return "", nil
	}

	log.Printf("res done")
	return text, outputData

}

// TODO
func updateContent(content string) {
	savedMu.Lock()
	defer savedMu.Lock()

	if content == documents[0].Content {
		return
	}
	documents[0].Content = content

	for out := range clients {

		select {
		case out <- content:
		default:
			delete(clients, out)
			close(out)
		}

	}

}

// TODO: goroutine that clears queue when a channel is pushed to
func clearChannelQueue (ctx context.Context, conn *websocket.Conn, out <- chan string) {
	for content := range out {

		state := State {
			Document: documents[0].ID,
			Content: content,
			CursorIndex: 0,
		}

		data, dataErr := json.Marshal(state)
		if dataErr != nil{
			log.Printf("JSON Write error")
		}

		err := conn.Write(ctx, websocket.MessageText, data)
		if err != nil {
			log.Printf("Write error")
			return
		}
	}
}






