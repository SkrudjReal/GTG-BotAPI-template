package bot

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/SkrudjReal/gtg-bot-template/internal/broker"
	"github.com/SkrudjReal/gtg-bot-template/internal/cache"
	"github.com/SkrudjReal/gtg-bot-template/internal/config"
	"github.com/SkrudjReal/gtg-bot-template/internal/domain"
	"github.com/SkrudjReal/gtg-bot-template/internal/middleware"
	"github.com/SkrudjReal/gtg-bot-template/internal/observability"
	"github.com/SkrudjReal/gtg-bot-template/internal/storage/memory"
	"github.com/i-execute/GTG/tl"
)

func TestBotGroupJoinAndRemovalPersistsChat(t *testing.T) {
	repo := memory.New()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	eng := NewEngine(config.Config{DBDriver: "memory", CacheDriver: "memory", BrokerDriver: "noop"},
		log, repo, cache.NewMemory(64), broker.NoopPublisher{}, observability.NewMetrics("test_bot"))
	eng.selfID = 90001
	eng.chatMeta[555001] = chatSummary{
		Kind:       domain.ChatSupergroup,
		Title:      "Engineering Lounge",
		Username:   "eng_lounge",
		AccessHash: 123456789,
	}

	joinEv := &middleware.Event{
		Kind:   middleware.KindChatMember,
		UserID: 90001,
		ChatID: 555001,
		Raw: tl.Dynamic{
			Name: "updateChannelParticipant",
			Fields: map[string]any{
				"channel_id":      int64(555001),
				"actor_id":        int64(42),
				"user_id":         int64(90001),
				"new_participant": tl.Dynamic{Name: "channelParticipantAdmin", Fields: map[string]any{}},
			},
		},
	}

	if err := eng.handleChatMember(context.Background(), joinEv); err != nil {
		t.Fatalf("handleChatMember join failed: %v", err)
	}
	chat, ok, err := repo.GetChat(context.Background(), 555001)
	if err != nil || !ok {
		t.Fatalf("expected chat in repo, ok=%v err=%v", ok, err)
	}
	if chat.Status != domain.ChatStatusActive || chat.Title != "Engineering Lounge" || chat.AddedBy != 42 {
		t.Fatalf("unexpected chat record: %+v", chat)
	}

	kickEv := &middleware.Event{
		Kind:   middleware.KindChatMember,
		UserID: 90001,
		ChatID: 555001,
		Raw: tl.Dynamic{
			Name: "updateChannelParticipant",
			Fields: map[string]any{
				"channel_id":      int64(555001),
				"actor_id":        int64(42),
				"user_id":         int64(90001),
				"new_participant": tl.Dynamic{Name: "channelParticipantBanned", Fields: map[string]any{}},
			},
		},
	}
	if err := eng.handleChatMember(context.Background(), kickEv); err != nil {
		t.Fatalf("handleChatMember kick failed: %v", err)
	}
	chat, _, _ = repo.GetChat(context.Background(), 555001)
	if chat.Status != domain.ChatStatusKicked {
		t.Fatalf("expected status=kicked, got %s", chat.Status)
	}
}
