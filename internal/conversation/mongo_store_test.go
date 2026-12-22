package conversation

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// newTestStore starts a disposable Mongo container for the duration of the
// test and returns a MongoStore connected to it. The container is torn down
// automatically when the test (and any subtests) finish.
func newTestStore(t *testing.T) *MongoStore {
	t.Helper()
	ctx := context.Background()

	container, err := mongodb.Run(ctx, "mongo:6")
	if err != nil {
		t.Fatalf("failed to start mongodb container: %v", err)
	}
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Logf("failed to terminate mongodb container: %v", err)
		}
	})

	uri, err := container.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get mongodb connection string: %v", err)
	}

	store, err := NewMongoStore(ctx, uri)
	if err != nil {
		t.Fatalf("failed to create mongo store: %v", err)
	}
	t.Cleanup(func() {
		if err := store.collection.Database().Client().Disconnect(context.Background()); err != nil {
			t.Logf("failed to disconnect mongo client: %v", err)
		}
	})
	return store
}

func TestCreateConversation(t *testing.T) {
	testStore := newTestStore(t)
	ownerID := uuid.NewString()
	assistantMessage := Message{Role: "assistant", Content: "hi there", CreatedAt: time.Now()}
	userMessage := Message{Role: "user", Content: "hello", CreatedAt: time.Now()}
	expected := &Conversation{
		OwnerID:  ownerID,
		Messages: []Message{userMessage, assistantMessage},
	}
	conversation, err := testStore.CreateConversation(context.Background(), ownerID, userMessage, assistantMessage)
	if err != nil {
		t.Fatalf("CreateConversation return error: %v", err)
	}

	var persisted Conversation
	err = testStore.collection.FindOne(context.Background(),
		bson.M{"_id": conversation.ConversationID}).Decode(&persisted)
	if err != nil {
		t.Fatalf("FindOne returned error: %v", err)
	}

	assert.Equal(t, expected.OwnerID, persisted.OwnerID)
	assert.Equal(t, len(expected.Messages), len(persisted.Messages))

	for i := range persisted.Messages {
		assert.Equal(t, expected.Messages[i].Content, persisted.Messages[i].Content)
		assert.Equal(t, expected.Messages[i].Role, persisted.Messages[i].Role)
	}

}

func TestCreateConversation_MessagesCannotBeEmpty(t *testing.T) {
	testStore := newTestStore(t)
	ownerID := uuid.NewString()
	conversation, err := testStore.CreateConversation(context.Background(), ownerID)
	assert.ErrorIs(t, err, ErrMessagesCannotBeEmpty)
	assert.Nil(t, conversation)
}

func TestGetConversation(t *testing.T) {
	testStore := newTestStore(t)
	ownerID := uuid.NewString()

	assistantMessage := Message{Role: "assistant", Content: "hi there", CreatedAt: time.Now()}
	userMessage := Message{Role: "user", Content: "hello", CreatedAt: time.Now()}

	convoUUID := uuid.NewString()
	newConversation := Conversation{
		ConversationID: convoUUID,
		OwnerID:        ownerID,
		CreatedAt:      time.Now(),
		Messages:       []Message{userMessage, assistantMessage},
	}
	_, err := testStore.collection.InsertOne(context.Background(), newConversation)
	if err != nil {
		t.Fatalf("CreateConversation failed with error: %v", err)
	}

	actual, err := testStore.GetConversation(context.Background(), convoUUID)
	if err != nil {
		t.Fatalf("GetConversation failed with error %v", err)
	}

	assert.Equal(t, newConversation.ConversationID, actual.ConversationID)
	assert.Equal(t, newConversation.OwnerID, actual.OwnerID)
	assert.Equal(t, len(newConversation.Messages), len(actual.Messages))

	for i := range actual.Messages {
		assert.Equal(t, newConversation.Messages[i].Content, actual.Messages[i].Content)
		assert.Equal(t, newConversation.Messages[i].Role, actual.Messages[i].Role)
	}
}

func TestGetConversation_NotFound(t *testing.T) {
	testStore := newTestStore(t)
	_, err := testStore.GetConversation(context.Background(), uuid.NewString())
	assert.ErrorIs(t, err, ErrConversationNotFound)

}

func TestAppendMessages(t *testing.T) {
	testStore := newTestStore(t)
	assistantMessage := Message{Role: "assistant", Content: "hi there", CreatedAt: time.Now()}
	userMessage := Message{Role: "user", Content: "hello", CreatedAt: time.Now()}

	ownerID := uuid.NewString()

	convoUUID := uuid.NewString()
	newConversation := Conversation{
		ConversationID: convoUUID,
		OwnerID:        ownerID,
		CreatedAt:      time.Now(),
		Messages:       []Message{userMessage, assistantMessage},
	}
	_, err := testStore.collection.InsertOne(context.Background(), newConversation)
	if err != nil {
		t.Fatalf("CreateConversation failed with error: %v", err)
	}

	newMessage := Message{Role: "user", Content: "world", CreatedAt: time.Now()}
	newAssistantMessage := Message{Role: "assistant", Content: "hello", CreatedAt: time.Now()}
	err = testStore.AppendMessages(context.Background(), convoUUID, newMessage, newAssistantMessage)
	if err != nil {
		t.Fatalf("AppendMessages failed with error: %v", err)
	}

	var persisted Conversation
	err = testStore.collection.FindOne(context.Background(),
		bson.M{"_id": newConversation.ConversationID}).Decode(&persisted)
	if err != nil {
		t.Fatalf("FindOne returned error: %v", err)
	}

	expected := []Message{userMessage, assistantMessage, newMessage, newAssistantMessage}

	assert.Equal(t, len(expected), len(persisted.Messages))
	for i := range persisted.Messages {
		assert.Equal(t, expected[i].Content, persisted.Messages[i].Content)
		assert.Equal(t, expected[i].Role, persisted.Messages[i].Role)
	}
}

func TestAppendMessages_MessagesCannotBeEmpty(t *testing.T) {
	testStore := newTestStore(t)
	conversationID := uuid.NewString()
	err := testStore.AppendMessages(context.Background(), conversationID)
	assert.ErrorIs(t, err, ErrMessagesCannotBeEmpty)
}

func TestAppendMessages_NotFound(t *testing.T) {
	testStore := newTestStore(t)

	ownerID := uuid.NewString()
	assistantMessage := Message{Role: "assistant", Content: "hi there", CreatedAt: time.Now()}
	userMessage := Message{Role: "user", Content: "hello", CreatedAt: time.Now()}
	newConversation := Conversation{
		ConversationID: uuid.NewString(),
		OwnerID:        ownerID,
		CreatedAt:      time.Now(),
		Messages:       []Message{userMessage, assistantMessage},
	}

	err := testStore.AppendMessages(context.Background(), uuid.NewString(), newConversation.Messages...)
	assert.ErrorIs(t, err, ErrConversationNotFound)
}
