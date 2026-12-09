package http_server

import (
	"encoding/json"
	"net/http"
)

func Chat() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		payload := GetLambdaPayload(r.Body)
		// log.Println(payload)
		if r.Method == "POST" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			response := ChatResponse{
				Model:      "llama3.2",
				Created_at: "2023-08-04T08:52:19.385406455-07:00",
				Messages: ChatResponseMessage{
					Role:    "assistant",
					Content: payload,
				},
				Done: true,
			}

			json.NewEncoder(w).Encode(response)

		}
	}
}

func Tags() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		response := TagsResponse{
			Models: []Model{
				{
					Name:       "llama3.2:latest",
					Model:      "llama3.2:latest",
					ModifiedAt: "2025-05-04T17:37:44.706015396-07:00",
					Size:       2019393189,
					Digest:     "a80c4f17acd55265feec403c7aef86be0c25983ab279d83f3bcd3abbcb5b8b72",
					Details: ModelDetails{
						ParentModel:       "",
						Format:            "gguf",
						Family:            "llama",
						Families:          []string{"llama"},
						ParameterSize:     "3.2B",
						QuantizationLevel: "Q4_K_M",
					},
				},
			},
		}

		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func Show() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		model := req.Model
		if model == "" {
			model = "llama3.2:latest"
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		response := map[string]any{
			"model":        model,
			"capabilities": []string{"completion", "tools"},
		}
		_ = json.NewEncoder(w).Encode(response)
	}
}
