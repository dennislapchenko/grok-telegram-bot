package models

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatMessageExpanded struct {
	Role    string               `json:"role"`
	Content []ChatMessageContent `json:"content"`
}

type ChatMessageContent struct {
	Type     string              `json:"type"`
	Text     string              `json:"content,omitempty"`
	ImageURL ChatMessageImageURL `json:"image_url,omitempty"`
}

type ChatMessageImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail"`
}
