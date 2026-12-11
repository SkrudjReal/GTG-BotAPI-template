package bot

import (
	"context"
	"fmt"

	"github.com/SkrudjReal/gtg-bot-template/internal/middleware"
	"github.com/SkrudjReal/gtg-bot-template/internal/rich"
)

func (e *Engine) handleHelp(ctx context.Context, ev *middleware.Event) error {
	rm, kb := e.buildHelpView(ctx)
	return e.SendRichMessage(ctx, ev.ChatID, rm, kb)
}

func (e *Engine) buildHelpView(ctx context.Context) (*rich.Message, *rich.Keyboard) {
	botHandle := e.BotUsername()
	if botHandle == "" {
		botHandle = "your_bot"
	}
	stats, _ := e.repo.Stats(ctx)

	rm := rich.NewMessage().
		Title(rich.Emoji(rich.DefaultIcons.Terminal), rich.Plain(" Command & Architecture Reference")).
		Header(rich.Plain("Slash Commands")).
		List(
			rich.Concat(rich.Code(rich.Plain("/start")), rich.Plain(" — RichMessage home, stats & Mini App button")),
			rich.Concat(rich.Code(rich.Plain("/help")), rich.Plain(" — This reference with expandable blocks")),
			rich.Concat(rich.Code(rich.Plain("/miniapp")), rich.Plain(" — Direct Telegram WebApp launch card")),
			rich.Concat(rich.Code(rich.Plain("/chatinfo")), rich.Plain(" — Inspect current group record in DB")),
		).
		Divider().
		Header(rich.Emoji(rich.DefaultIcons.Search), rich.Plain(" Inline Commands (works in any chat)")).
		CodeBlock("text", fmt.Sprintf("@%s                 # browse inline catalog\n@%s card <text>     # send styled RichMessage card\n@%s chat            # share group status/invite card\n@%s help            # share quick command guide", botHandle, botHandle, botHandle, botHandle)).
		Blockquote(
			true,
			rich.Plain("Enterprise Stack Status"),
			rich.Plain(fmt.Sprintf("DB: %s | Cache/Throttle: %s (%d req / %s) | Broker: %s | Users: %d | Active Chats: %d",
				e.cfg.DBDriver, e.cfg.CacheDriver, e.cfg.ThrottleBurst, e.cfg.ThrottleWindow, e.cfg.BrokerDriver, stats.Users, stats.ActiveChats)),
		).
		FallbackHTML(fmt.Sprintf(
			"%s <b>Help &amp; Inline Commands</b>\n\n• <code>/start</code> — Main RichMessage + Mini App\n• <code>/help</code> — Feature guide\n• <code>/chatinfo</code> — Group DB record\n\n%s <b>Inline:</b> <code>@%s card Hello</code>\n<blockquote expandable>DB=%s · Cache=%s · Broker=%s · Users=%d · ActiveGroups=%d</blockquote>",
			rich.DefaultIcons.Terminal.HTML(),
			rich.DefaultIcons.Search.HTML(),
			botHandle,
			e.cfg.DBDriver, e.cfg.CacheDriver, e.cfg.BrokerDriver, stats.Users, stats.ActiveChats,
		))

	kb := rich.NewKeyboard().
		Row(
			rich.CallbackButton("Back to Start", "menu:start", rich.StylePrimary, rich.DefaultIcons.Rocket.ID),
			rich.WebAppButton("Mini App", e.cfg.WebAppPublicURL, rich.StyleSuccess, rich.DefaultIcons.WebApp.ID),
		).
		Row(
			rich.SwitchInlineButton("Try Inline Here", "card Hello!", true, nil, rich.StyleDefault, rich.DefaultIcons.Search.ID),
			rich.CallbackButton("Close", "menu:close", rich.StyleDanger, rich.DefaultIcons.Close.ID),
		)

	return rm, kb
}
