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

var (
	ErrConversationNotFound  = errors.New("conversation not found")
	ErrMessagesCannotBeEmpty = errors.New("messages cannot be empty")
)

type Store interface {
	// CreateConversation creates a new conversation owned by the ownerID
	// messages seeds the conversation's initial history
	CreateConversation(ctx context.Context, ownerID string, messages ...Message) (*Conversation, error)
	// GetConversation retrieves the conversation by the conversationID
	GetConversation(ctx context.Context, conversationID string) (*Conversation, error)
	// AppendMessages atomically adds one or more messages to an existing conversation
	AppendMessages(ctx context.Context, conversationID string, messages ...Message) error
}
