package bot

import (
	"context"
	"fmt"
	"time"

	"github.com/SkrudjReal/gtg-bot-template/internal/domain"
	"github.com/SkrudjReal/gtg-bot-template/internal/middleware"
	"github.com/SkrudjReal/gtg-bot-template/internal/rich"
)

func (e *Engine) handleStart(ctx context.Context, ev *middleware.Event, payload string) error {
	_ = e.repo.UpsertUser(ctx, domain.User{
		ID:      ev.UserID,
		IsAdmin: e.cfg.IsAdmin(ev.UserID),
	})
	_ = e.broker.Publish(ctx, domain.AuditEvent{
		Type:      "user.started",
		UserID:    ev.UserID,
		ChatID:    ev.ChatID,
		Payload:   map[string]any{"start_param": payload},
		Timestamp: time.Now().UTC(),
	})

	rm, kb := e.buildStartView(ctx, payload)
	return e.SendRichMessage(ctx, ev.ChatID, rm, kb)
}

func (e *Engine) handleMiniAppShortcut(ctx context.Context, ev *middleware.Event) error {
	rm := rich.NewMessage().
		Title(rich.Emoji(rich.DefaultIcons.WebApp), rich.Plain(" Telegram Mini App")).
		Paragraph(rich.Plain("Launch the embedded Mini App verified with "), rich.Code(rich.Plain("HMAC-SHA256 initData")), rich.Plain(".")).
		FallbackHTML(rich.DefaultIcons.WebApp.HTML() + " <b>Telegram Mini App</b>\nOpen the Mini App using the button below.")

	kb := rich.NewKeyboard().
		Row(rich.WebAppButton("Open Mini App", e.cfg.WebAppPublicURL, rich.StylePrimary, rich.DefaultIcons.WebApp.ID))
	return e.SendRichMessage(ctx, ev.ChatID, rm, kb)
}

func (e *Engine) buildStartView(ctx context.Context, startParam string) (*rich.Message, *rich.Keyboard) {
	stats, _ := e.repo.Stats(ctx)
	subtitle := "Native MTProto 2.0 Bot on GTG (Layer 236)"
	if startParam != "" {
		subtitle += " · param: " + startParam
	}

	rm := rich.NewMessage().
		Title(rich.Emoji(rich.DefaultIcons.Sparkle), rich.Plain(" Welcome to GTG Bot Template")).
		Subtitle(rich.Plain(subtitle)).
		Paragraph(
			rich.Emoji(rich.DefaultIcons.Rocket),
			rich.Plain(" Powered by "),
			rich.Bold(rich.Plain("GTG MTProto 2.0")),
			rich.Plain(" with "),
			rich.Bold(rich.Plain("Premium Emoji")),
			rich.Plain(", "),
			rich.Bold(rich.Plain("Layer 236 RichMessage")),
			rich.Plain(", "),
			rich.Bold(rich.Plain("Throttling")),
			rich.Plain(" & "),
			rich.Bold(rich.Plain("Mini App")),
			rich.Plain("."),
		).
		List(
			rich.Concat(rich.Emoji(rich.DefaultIcons.Check), rich.Plain(fmt.Sprintf(" Registered users: %d", stats.Users))),
			rich.Concat(rich.Emoji(rich.DefaultIcons.Group), rich.Plain(fmt.Sprintf(" Tracked active groups: %d", stats.ActiveChats))),
			rich.Concat(rich.Emoji(rich.DefaultIcons.Shield), rich.Plain(fmt.Sprintf(" Stack: db=%s · cache=%s · broker=%s", e.cfg.DBDriver, e.cfg.CacheDriver, e.cfg.BrokerDriver))),
		).
		Blockquote(
			true,
			rich.Plain("Quick tips"),
			rich.Plain("Type "),
			rich.Code(rich.Plain("@"+e.BotUsername()+" card Hello")),
			rich.Plain(" in any chat to send a RichMessage inline card, or add this bot to a group to auto-register it in the database."),
		).
		FallbackHTML(fmt.Sprintf(
			"%s <b>Welcome to GTG Bot Template</b>\n\n%s Native MTProto 2.0 bot with <b>Premium Emoji</b>, <b>RichMessage</b>, <b>Mini App</b>, and <b>Throttling</b>.\n\n%s Users: <b>%d</b> · Active groups: <b>%d</b>",
			rich.DefaultIcons.Sparkle.HTML(),
			rich.DefaultIcons.Rocket.HTML(),
			rich.DefaultIcons.Group.HTML(),
			stats.Users,
			stats.ActiveChats,
		))

	kb := rich.NewKeyboard().
		Row(
			rich.WebAppButton("Open Mini App", e.cfg.WebAppPublicURL, rich.StylePrimary, rich.DefaultIcons.WebApp.ID),
		).
		Row(
			rich.CallbackButton("Help & Features", "menu:help", rich.StyleSuccess, rich.DefaultIcons.Sparkle.ID),
			rich.CallbackButton("HTML Emoji Demo", "demo:html", rich.StyleDefault, rich.DefaultIcons.Terminal.ID),
		).
		Row(
			rich.SwitchInlineButton(
				"Inline in Any Chat",
				"card ",
				false,
				[]string{"inlineQueryPeerTypePM", "inlineQueryPeerTypeChat", "inlineQueryPeerTypeMegagroup"},
				rich.StyleDefault,
				rich.DefaultIcons.Search.ID,
			),
		)

	return rm, kb
}
