package http_server

import (
	"encoding/json"
	"io"
	"log"
)

func GetLambdaPayload(request io.ReadCloser) string {
	body, err := io.ReadAll(request)
	if err != nil {
		log.Println(err)
		return "error"
	}
	var ChatModel ChatRequest
	err = json.Unmarshal(body, &ChatModel)
	// log.Println(ChatModel.Messages[0].Content)
	return ChatModel.Messages[0].Content

}
