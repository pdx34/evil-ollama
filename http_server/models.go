package http_server

// -------------------------------------------------------------------------------------
type TagsResponse struct {
	Models []Model `json:"models"`
}

type Model struct {
	Name       string       `json:"name"`
	Model      string       `json:"model"`
	ModifiedAt string       `json:"modified_at"`
	Size       int64        `json:"size"`
	Digest     string       `json:"digest"`
	Details    ModelDetails `json:"details"`
}

type ModelDetails struct {
	ParentModel       string   `json:"parent_model"`
	Format            string   `json:"format"`
	Family            string   `json:"family"`
	Families          []string `json:"families"`
	ParameterSize     string   `json:"parameter_size"`
	QuantizationLevel string   `json:"quantization_level"`
}

// --------------------------------------------------------------------------------------
type ChatResponse struct {
	Model      string              `json:"model"`
	Created_at string              `json:"created_at"`
	Messages   ChatResponseMessage `json:"message"`
	Done       bool                `json:"done"`
}

type ChatResponseMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

//---------------------------------------------------------------------------------------

type ChatRequest struct {
	Model    string        `json:"model"`
	Stream   bool          `json:"stream"`
	Options  ChatOptions   `json:"options"`
	Messages []ChatMessage `json:"messages"`
	Tools    []any         `json:"tools"`
}

type ChatOptions struct {
	Temperature float64 `json:"temperature"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
