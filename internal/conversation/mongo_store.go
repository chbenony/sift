package conversation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoStore struct {
	collection *mongo.Collection
}

func NewMongoStore(ctx context.Context, uri string) (*MongoStore, error) {
	if uri == "" {
		return nil, fmt.Errorf("mongo db uri must not be empty")
	}

	mongoClient, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	err = mongoClient.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}
	mongoCollection := mongoClient.Database("sift").Collection("conversations")
	return &MongoStore{
		collection: mongoCollection,
	}, nil
}

func (m *MongoStore) CreateConversation(ctx context.Context, ownerID string, messages ...Message) (*Conversation, error) {
	if len(messages) == 0 {
		return nil, errors.New("messages cannot be empty")
	}

	convoUUID := uuid.NewString()

	newConversation := Conversation{
		ConversationID: convoUUID,
		OwnerID:        ownerID,
		CreatedAt:      time.Now(),
		Messages:       messages,
	}
	_, err := m.collection.InsertOne(ctx, newConversation)
	if err != nil {
		return nil, err
	}
	return &newConversation, nil
}

func (m *MongoStore) GetConversation(ctx context.Context, conversationID string) (*Conversation, error) {
	var conversation Conversation

	err := m.collection.FindOne(ctx, bson.M{"_id": conversationID}).Decode(&conversation)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrConversationNotFound
	}
	if err != nil {
		return nil, err
	}
	return &conversation, nil

}

func (m *MongoStore) AppendMessages(ctx context.Context, conversationID string, messages ...Message) error {
	if len(messages) == 0 {
		return errors.New("messages cannot be empty")
	}

	update := bson.M{"$push": bson.M{"messages": bson.M{"$each": messages}}}
	result, err := m.collection.UpdateOne(ctx, bson.M{"_id": conversationID}, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrConversationNotFound
	}

	return nil
}
