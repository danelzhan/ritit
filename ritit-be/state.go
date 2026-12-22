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
	
	log.Printf("before")
	go clearChannelQueue(ctx, conn, out)
	log.Printf("after")

	for {

		log.Printf("loop")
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
		log.Printf("outputContent")
		updateContent(outputContent)
		log.Printf("backToLoop")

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
	log.Printf("updateCalled")
	savedMu.Lock()
	defer savedMu.Unlock()

	//if content == documents[0].Content {
	//	log.Printf("isSame")
	//	return
	//}
	documents[0].Content = content


	for out := range clients {
		log.Printf("channelPushInstance")

		select {
		case out <- content:
			log.Printf("pushedContent")
		default:
			log.Printf("def")
			delete(clients, out)
			close(out)
		}

	}

	log.Printf("terminated")

}

// TODO: goroutine that clears queue when a channel is pushed to
func clearChannelQueue (ctx context.Context, conn *websocket.Conn, out <- chan string) {

	log.Printf("goRoutine called")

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






