package chat_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/chat"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestChatEndpoints(t *testing.T) {
	var (
		wantMethod  string
		wantPath    string
		wantQuery   map[string]string
		wantHeaders map[string]string
		wantBody    bool
		respStatus  int
		respBody    any
	)

	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != wantMethod {
			t.Errorf("method = %s, want %s", r.Method, wantMethod)
		}
		if r.URL.Path != wantPath {
			t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
		}
		for k, want := range wantQuery {
			if got := r.URL.Query().Get(k); got != want {
				t.Errorf("query %s = %q, want %q", k, got, want)
			}
		}
		for k, want := range wantHeaders {
			if got := r.Header.Get(k); got != want {
				t.Errorf("header %s = %q, want %q", k, got, want)
			}
		}
		if wantBody {
			b, err := io.ReadAll(r.Body)
			if err != nil || len(b) == 0 {
				t.Errorf("expected non-empty request body, len=%d err=%v", len(b), err)
			}
		}
		if respStatus == http.StatusNoContent {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		testutil.WriteJSON(w, respStatus, respBody)
	}))
	c := srv.NewClient()
	ctx := context.Background()

	t.Run("DeleteChatsRoomMessage", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/chats/rooms/test-id/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.DeleteChatsRoomMessage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteChatsRoomMessage failed: %v", err)
		}
	})
	t.Run("DeleteChatsRoomMessagesPin", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/chats/rooms/test-id/messages/pins/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.DeleteChatsRoomMessagesPin(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteChatsRoomMessagesPin failed: %v", err)
		}
	})
	t.Run("DeleteChatsRoomParticipant", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/chats/rooms/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.DeleteChatsRoomParticipant(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteChatsRoomParticipant failed: %v", err)
		}
	})
	t.Run("DeleteChatsUserMessage", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/chats/users/test-id/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.DeleteChatsUserMessage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteChatsUserMessage failed: %v", err)
		}
	})
	t.Run("DeleteChatsUserMessagesPin", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/chats/users/test-id/messages/pins/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.DeleteChatsUserMessagesPin(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteChatsUserMessagesPin failed: %v", err)
		}
	})
	t.Run("DeleteChatsUsersMeSettings", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/chats/users/me/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.DeleteChatsUsersMeSettings(ctx, c)
		if err != nil {
			t.Fatalf("DeleteChatsUsersMeSettings failed: %v", err)
		}
	})
	t.Run("GetChatsMessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsMessage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetChatsMessage failed: %v", err)
		}
	})
	t.Run("GetChatsRoom", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/rooms/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsRoom(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetChatsRoom failed: %v", err)
		}
	})
	t.Run("GetChatsRoomMessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/rooms/test-id/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsRoomMessage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetChatsRoomMessage failed: %v", err)
		}
	})
	t.Run("GetChatsRoomMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/rooms/test-id/messages"
		wantQuery = map[string]string{"limit": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsRoomMessages(ctx, c, "test-id", &chat.GetChatsRoomMessagesOptions{Limit: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetChatsRoomMessages failed: %v", err)
		}
	})
	t.Run("GetChatsRoomParticipant", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/rooms/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsRoomParticipant(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetChatsRoomParticipant failed: %v", err)
		}
	})
	t.Run("GetChatsRoomParticipants", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/rooms/test-id/participants"
		wantQuery = map[string]string{"notify": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsRoomParticipants(ctx, c, "test-id", &chat.GetChatsRoomParticipantsOptions{Notify: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetChatsRoomParticipants failed: %v", err)
		}
	})
	t.Run("GetChatsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetChatsSettings failed: %v", err)
		}
	})
	t.Run("GetChatsThreadMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/threads/test-id/messages"
		wantQuery = map[string]string{"limit": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsThreadMessages(ctx, c, "test-id", &chat.GetChatsThreadMessagesOptions{Limit: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetChatsThreadMessages failed: %v", err)
		}
	})
	t.Run("GetChatsUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsUser(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetChatsUser failed: %v", err)
		}
	})
	t.Run("GetChatsUserMessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/users/test-id/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsUserMessage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetChatsUserMessage failed: %v", err)
		}
	})
	t.Run("GetChatsUserMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/users/test-id/messages"
		wantQuery = map[string]string{"limit": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsUserMessages(ctx, c, "test-id", &chat.GetChatsUserMessagesOptions{Limit: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetChatsUserMessages failed: %v", err)
		}
	})
	t.Run("GetChatsUserSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/users/test-id/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsUserSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetChatsUserSettings failed: %v", err)
		}
	})
	t.Run("GetChatsUsersMeSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/chats/users/me/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.GetChatsUsersMeSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetChatsUsersMeSettings failed: %v", err)
		}
	})
	t.Run("PatchChatsRoom", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/chats/rooms/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.PatchChatsRoom(ctx, c, "test-id", &chat.RoomUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchChatsRoom failed: %v", err)
		}
	})
	t.Run("PatchChatsRoomMessage", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/chats/rooms/test-id/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PatchChatsRoomMessage(ctx, c, "test-id", "test-id", &chat.SendMessageBody{})
		if err != nil {
			t.Fatalf("PatchChatsRoomMessage failed: %v", err)
		}
	})
	t.Run("PatchChatsSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/chats/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PatchChatsSettings(ctx, c, &chat.ChatSettings{})
		if err != nil {
			t.Fatalf("PatchChatsSettings failed: %v", err)
		}
	})
	t.Run("PatchChatsUserMessage", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/chats/users/test-id/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PatchChatsUserMessage(ctx, c, "test-id", "test-id", &chat.SendMessageBody{})
		if err != nil {
			t.Fatalf("PatchChatsUserMessage failed: %v", err)
		}
	})
	t.Run("PatchChatsUserSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/chats/users/test-id/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PatchChatsUserSettings(ctx, c, "test-id", &chat.ChatUserSettings{})
		if err != nil {
			t.Fatalf("PatchChatsUserSettings failed: %v", err)
		}
	})
	t.Run("PatchChatsUsersMeSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/chats/users/me/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PatchChatsUsersMeSettings(ctx, c, &chat.UserSettingsForChat{})
		if err != nil {
			t.Fatalf("PatchChatsUsersMeSettings failed: %v", err)
		}
	})
	t.Run("PostChatsRoomMessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/chats/rooms/test-id/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PostChatsRoomMessages(ctx, c, "test-id", &chat.SendMessageBody{})
		if err != nil {
			t.Fatalf("PostChatsRoomMessages failed: %v", err)
		}
	})
	t.Run("PostChatsRoomMessagesPins", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/chats/rooms/test-id/messages/pins"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.PostChatsRoomMessagesPins(ctx, c, "test-id", &chat.PinnedMessageRequest{})
		if err != nil {
			t.Fatalf("PostChatsRoomMessagesPins failed: %v", err)
		}
	})
	t.Run("PostChatsRoomParticipant", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/chats/rooms/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.PostChatsRoomParticipant(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostChatsRoomParticipant failed: %v", err)
		}
	})
	t.Run("PostChatsRooms", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/chats/rooms"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PostChatsRooms(ctx, c, &chat.CreateRoomRequest{})
		if err != nil {
			t.Fatalf("PostChatsRooms failed: %v", err)
		}
	})
	t.Run("PostChatsUserMessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/chats/users/test-id/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PostChatsUserMessages(ctx, c, "test-id", &chat.SendMessageBody{})
		if err != nil {
			t.Fatalf("PostChatsUserMessages failed: %v", err)
		}
	})
	t.Run("PostChatsUserMessagesPins", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/chats/users/test-id/messages/pins"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.PostChatsUserMessagesPins(ctx, c, "test-id", &chat.PinnedMessageRequest{})
		if err != nil {
			t.Fatalf("PostChatsUserMessagesPins failed: %v", err)
		}
	})
	t.Run("PostChatsUsersMeSettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/chats/users/me/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.PostChatsUsersMeSettings(ctx, c, &chat.UserChatSettingsPost{})
		if err != nil {
			t.Fatalf("PostChatsUsersMeSettings failed: %v", err)
		}
	})
	t.Run("PutChatsMessageReactions", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/chats/messages/test-id/reactions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := chat.PutChatsMessageReactions(ctx, c, "test-id", &chat.ChatReactionUpdate{})
		if err != nil {
			t.Fatalf("PutChatsMessageReactions failed: %v", err)
		}
	})
	t.Run("PutChatsSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/chats/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := chat.PutChatsSettings(ctx, c, &chat.ChatSettings{})
		if err != nil {
			t.Fatalf("PutChatsSettings failed: %v", err)
		}
	})
}
