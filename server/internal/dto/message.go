package dto

// MessageRequest holds data for sending a direct message.
type MessageRequest struct {
	ReceiverID string `json:"receiverId" binding:"required"`
	Content    string `json:"content" binding:"required,max=2000"`
}
