package bot

import (
	"context"
	"fmt"
	"time"

	"github.com/SkrudjReal/gtg-bot-template/internal/domain"
	"github.com/SkrudjReal/gtg-bot-template/internal/middleware"
	"github.com/SkrudjReal/gtg-bot-template/internal/rich"
	"github.com/i-execute/GTG/tl"
)

// BotSettingsParams maps directly to Bot API 10.5 bots.setBotSettings#7cc0c0ca.
type BotSettingsParams struct {
	InlineMode            *bool
	InlinePlaceholder     *string
	GuestChat             *bool
	Guard                 *bool
	ForumView             *bool
	ForumCanManageTopics  *bool
	ForumSidebar          *bool
	Business              *bool
	CanManageBots         *bool
	BotToBotCommunication *bool
	CallbackMode          *string
}

func tlBool(v bool) tl.Dynamic {
	if v {
		return tl.Dynamic{Name: "boolTrue", Fields: map[string]any{}}
	}
	return tl.Dynamic{Name: "boolFalse", Fields: map[string]any{}}
}

// ConfigureBotSettings applies Bot API 10.5 settings programmatically via MTProto.
func (e *Engine) ConfigureBotSettings(ctx context.Context, p BotSettingsParams) error {
	flags := int32(0)
	fields := map[string]any{}
	if p.InlineMode != nil {
		flags |= 1 << 1
		fields["inline_mode"] = tlBool(*p.InlineMode)
	}
	if p.InlinePlaceholder != nil {
		flags |= 1 << 2
		fields["inline_placeholder"] = *p.InlinePlaceholder
	}
	if p.Business != nil {
		flags |= 1 << 7
		fields["business"] = tlBool(*p.Business)
	}
	if p.CanManageBots != nil {
		flags |= 1 << 8
		fields["can_manage_bots"] = tlBool(*p.CanManageBots)
	}
	if p.GuestChat != nil {
		flags |= 1 << 9
		fields["guestchat"] = tlBool(*p.GuestChat)
	}
	if p.Guard != nil {
		flags |= 1 << 10
		fields["guard"] = tlBool(*p.Guard)
	}
	if p.ForumView != nil {
		flags |= 1 << 11
		fields["forum_view"] = tlBool(*p.ForumView)
	}
	if p.ForumCanManageTopics != nil {
		flags |= 1 << 12
		fields["forum_can_manage_topics"] = tlBool(*p.ForumCanManageTopics)
	}
	if p.ForumSidebar != nil {
		flags |= 1 << 13
		fields["forum_sidebar"] = tlBool(*p.ForumSidebar)
	}
	if p.BotToBotCommunication != nil {
		flags |= 1 << 14
		fields["bot_to_bot_communication_mode"] = tlBool(*p.BotToBotCommunication)
	}
	if p.CallbackMode != nil {
		flags |= 1 << 15
		fields["callback_mode"] = *p.CallbackMode
	}
	fields["flags"] = flags
	_, err := e.managed.Call(ctx, tl.Dynamic{Name: "bots.setBotSettings", Fields: fields})
	return err
}

// SendChecklist sends a Bot API 9.1+ interactive checklist (inputMediaTodo#9fc55fde).
func (e *Engine) SendChecklist(ctx context.Context, chatID int64, title string, items []string, othersCanComplete bool) error {
	peer, ok := e.entities.PeerByID(chatID)
	if !ok {
		return fmt.Errorf("bot: unknown peer %d", chatID)
	}
	todoItems := make([]any, 0, len(items))
	for i, text := range items {
		todoItems = append(todoItems, tl.Dynamic{
			Name: "todoItem",
			Fields: map[string]any{
				"id": int32(i + 1),
				"title": tl.Dynamic{
					Name:   "textWithEntities",
					Fields: map[string]any{"text": text, "entities": []any{}},
				},
			},
		})
	}
	todoFlags := int32(0)
	todoFields := map[string]any{
		"title": tl.Dynamic{
			Name:   "textWithEntities",
			Fields: map[string]any{"text": title, "entities": []any{}},
		},
		"list": todoItems,
	}
	if othersCanComplete {
		todoFlags |= 1 << 1
		todoFields["others_can_complete"] = true
	}
	todoFields["flags"] = todoFlags

	_, err := e.managed.Call(ctx, tl.Dynamic{
		Name: "messages.sendMedia",
		Fields: map[string]any{
			"flags": int32(0),
			"peer":  peer,
			"media": tl.Dynamic{
				Name:   "inputMediaTodo",
				Fields: map[string]any{"todo": tl.Dynamic{Name: "todoList", Fields: todoFields}},
			},
			"message":   "",
			"random_id": randomInt64(),
		},
	})
	return err
}

// ToggleSuggestedPostApproval approves or rejects a Bot API 9.2 suggested post.
func (e *Engine) ToggleSuggestedPostApproval(ctx context.Context, chatID int64, msgID int32, reject bool, comment string) error {
	peer, ok := e.entities.PeerByID(chatID)
	if !ok {
		return fmt.Errorf("bot: unknown peer %d", chatID)
	}
	flags := int32(0)
	fields := map[string]any{
		"peer":   peer,
		"msg_id": msgID,
	}
	if reject {
		flags |= 1 << 1
		fields["reject"] = true
		if comment != "" {
			flags |= 1 << 2
			fields["reject_comment"] = comment
		}
	}
	fields["flags"] = flags
	_, err := e.managed.Call(ctx, tl.Dynamic{Name: "messages.toggleSuggestedPostApproval", Fields: fields})
	return err
}

// handleGuestQuery answers Bot API 10.0 Guest Mode queries (updateBotGuestChatQuery#cdd4093d).
func (e *Engine) handleGuestQuery(ctx context.Context, ev *middleware.Event) error {
	rm := rich.NewMessage().
		Title(rich.Emoji(rich.DefaultIcons.Sparkle), rich.Plain(" Guest Mode Reply")).
		Paragraph(rich.Plain("Answered without joining the chat (Bot API 10.0 Guest Mode)."))

	_, err := e.managed.Call(ctx, tl.Dynamic{
		Name: "messages.setBotGuestChatResult",
		Fields: map[string]any{
			"query_id": ev.QueryID,
			"result": tl.Dynamic{
				Name: "inputBotInlineResult",
				Fields: map[string]any{
					"flags":       int32((1 << 1) | (1 << 2)),
					"id":          fmt.Sprintf("guest-%d", ev.QueryID),
					"type":        "article",
					"title":       "Guest Reply",
					"description": "GTG Bot API 10.0 Guest Mode",
					"send_message": tl.Dynamic{
						Name:   "inputBotInlineMessageRichMessage",
						Fields: map[string]any{"flags": int32(0), "rich_message": rm.BuildTL()},
					},
				},
			},
		},
	})
	return err
}

// handlePrecheckout approves Telegram Stars / invoice pre-checkout queries.
func (e *Engine) handlePrecheckout(ctx context.Context, ev *middleware.Event) error {
	_ = e.broker.Publish(ctx, domain.AuditEvent{
		Type:      "payment.precheckout",
		UserID:    ev.UserID,
		Payload:   map[string]any{"query_id": ev.QueryID},
		Timestamp: time.Now().UTC(),
	})
	_, err := e.managed.Call(ctx, tl.Dynamic{
		Name: "messages.setBotPrecheckoutResults",
		Fields: map[string]any{
			"flags":    int32(1 << 1),
			"success":  true,
			"query_id": ev.QueryID,
		},
	})
	return err
}

func (e *Engine) handleChecklistDemo(ctx context.Context, ev *middleware.Event) error {
	return e.SendChecklist(ctx, ev.ChatID, "GTG Bot API 10.5 Launch Checklist", []string{
		"Verify MTProto 2.0 encrypted vault",
		"Configure PostgreSQL / Redis / Kafka",
		"Test Ephemeral & Streaming RichMessage",
		"Connect Codex / AGY OAuth isolated HOME",
	}, true)
}
