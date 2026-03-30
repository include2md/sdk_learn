package inbox

type SendMessageRequest struct {
	MessageID string `json:"message_id"`
	Sender    string `json:"sender"`
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
}

type GetMessageRequest struct {
	MessageID string `json:"message_id"`
}
