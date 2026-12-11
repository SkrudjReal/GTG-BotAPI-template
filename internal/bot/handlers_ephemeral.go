package bot

import (
	"context"
	"fmt"

	"github.com/SkrudjReal/gtg-bot-template/internal/middleware"
	"github.com/SkrudjReal/gtg-bot-template/internal/rich"
	"github.com/i-execute/GTG/tl"
)

// SendEphemeralRich sends a Bot API 10.2–10.4 ephemeral message
// (ephemeral.sendMessage#ba8d5f35) visible only to receiverUserID and the bot.
func (e *Engine) SendEphemeralRich(ctx context.Context, chatID, receiverUserID int64, queryID int64, rm *rich.Message, kb *rich.Keyboard) error {
	receiver, err := e.inputUserByID(receiverUserID)
	if err != nil {
		return err
	}
	flags := int32(1 << 4) // rich_message
	text, ents, err := rm.FallbackText()
	if err != nil {
		return err
	}
	if text == "" {
		text = "Ephemeral message"
	}
	fields := map[string]any{
		"receiver_id":  receiver,
		"message":      text,
		"rich_message": rm.BuildTL(),
		"random_id":    randomInt64(),
	}
	if peer, ok := e.entities.PeerByID(chatID); ok && chatID != 0 {
		flags |= 1 << 8 // peer
		fields["peer"] = peer
	}
	if queryID != 0 {
		flags |= 1 << 0
		fields["query_id"] = queryID
	}
	if len(ents) > 0 {
		flags |= 1 << 1
		fields["entities"] = ents
	}
	if kb != nil {
		flags |= 1 << 3
		fields["reply_markup"] = kb.BuildTL()
	}
	fields["flags"] = flags
	_, err = e.managed.Call(ctx, tl.Dynamic{Name: "ephemeral.sendMessage", Fields: fields})
	return err
}

// EditEphemeralRich updates an existing ephemeral message (ephemeral.editMessage#cf9c725b).
func (e *Engine) EditEphemeralRich(ctx context.Context, chatID, receiverUserID int64, msgID int32, rm *rich.Message, kb *rich.Keyboard) error {
	receiver, err := e.inputUserByID(receiverUserID)
	if err != nil {
		return err
	}
	flags := int32((1 << 0) | (1 << 4))
	text, ents, err := rm.FallbackText()
	if err != nil {
		return err
	}
	if text == "" {
		text = "Ephemeral message"
	}
	fields := map[string]any{
		"receiver_id":  receiver,
		"id":           msgID,
		"message":      text,
		"rich_message": rm.BuildTL(),
	}
	if peer, ok := e.entities.PeerByID(chatID); ok && chatID != 0 {
		flags |= 1 << 7
		fields["peer"] = peer
	}
	if len(ents) > 0 {
		flags |= 1 << 1
		fields["entities"] = ents
	}
	if kb != nil {
		flags |= 1 << 2
		fields["reply_markup"] = kb.BuildTL()
	}
	fields["flags"] = flags
	_, err = e.managed.Call(ctx, tl.Dynamic{Name: "ephemeral.editMessage", Fields: fields})
	return err
}

// DeleteEphemeral deletes an ephemeral message (ephemeral.deleteMessage#92f6e797).
func (e *Engine) DeleteEphemeral(ctx context.Context, chatID, receiverUserID int64, msgID int32) error {
	receiver, err := e.inputUserByID(receiverUserID)
	if err != nil {
		return err
	}
	flags := int32(0)
	fields := map[string]any{
		"receiver_id": receiver,
		"id":          msgID,
	}
	if peer, ok := e.entities.PeerByID(chatID); ok && chatID != 0 {
		flags |= 1 << 0
		fields["peer"] = peer
	}
	fields["flags"] = flags
	_, err = e.managed.Call(ctx, tl.Dynamic{Name: "ephemeral.deleteMessage", Fields: fields})
	return err
}

func (e *Engine) handleEphemeralDemo(ctx context.Context, ev *middleware.Event) error {
	rm := rich.NewMessage().
		Title(rich.Emoji(rich.DefaultIcons.Shield), rich.Plain(" Private Ephemeral Reply")).
		Paragraph(
			rich.Plain("Only "),
			rich.Bold(rich.Plain(fmt.Sprintf("user #%d", ev.UserID))),
			rich.Plain(" and this bot can see this message — zero noise in group chats (Bot API 10.2–10.4)."),
		).
		FallbackHTML(rich.DefaultIcons.Shield.HTML() + " <b>Private Ephemeral Reply</b>\nVisible only to you and the bot.")

	kb := rich.NewKeyboard().
		Row(
			rich.WebAppButton("Open Mini App", e.cfg.WebAppPublicURL, rich.StylePrimary, rich.DefaultIcons.WebApp.ID),
			rich.DisabledButton("Ephemeral Only", rich.DefaultIcons.Shield.ID),
		)

	if err := e.SendEphemeralRich(ctx, ev.ChatID, ev.UserID, 0, rm, kb); err != nil {
		// Graceful fallback in PM or if peer access_hash is unavailable.
		return e.SendRichMessage(ctx, ev.ChatID, rm, kb)
	}
	return nil
}

func (e *Engine) inputUserByID(userID int64) (tl.Dynamic, error) {
	if peer, ok := e.entities.PeerByID(userID); ok && peer.Name == "inputPeerUser" {
		return tl.Dynamic{
			Name: "inputUser",
			Fields: map[string]any{
				"user_id":     peer.Fields["user_id"],
				"access_hash": peer.Fields["access_hash"],
			},
		}, nil
	}
	return tl.Dynamic{}, fmt.Errorf("bot: unknown inputUser for id=%d", userID)
}
