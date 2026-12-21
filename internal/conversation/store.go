package conversation

import (
	"context"
	"errors"
	"time"
)

type Message struct {
	Role      string    `bson:"role"`
	Content   string    `bson:"content"`
	CreatedAt time.Time `bson:"createdAt"`
}

type Conversation struct {
	ConversationID string    `bson:"_id"`
	OwnerID        string    `bson:"ownerId"`
	CreatedAt      time.Time `bson:"createdAt"`
	Messages       []Message `bson:"messages"`
}

var ErrConversationNotFound = errors.New("conversation not found")

type Store interface {
	// CreateConversation creates a new conversation owned by the ownerID
	// message is the conversation's first message
	CreateConversation(ctx context.Context, ownerID string, message Message) (*Conversation, error)
	// GetConversation retrieves the conversation by the conversationID
	GetConversation(ctx context.Context, conversationID string) (*Conversation, error)
	// AppendMessage adds a new message to an existing conversation
	AppendMessage(ctx context.Context, conversationID string, message Message) error
}
