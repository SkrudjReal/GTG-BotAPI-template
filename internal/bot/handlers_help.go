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
			rich.Concat(rich.Code(rich.Plain("/guest")), rich.Plain(" — Inline Mode & Guest Mode status + @BotFather setup")),
			rich.Concat(rich.Code(rich.Plain("/ai [codex|agy] <prompt>")), rich.Plain(" — Isolated OAuth AI + live RichMessage draft")),
			rich.Concat(rich.Code(rich.Plain("/models [codex|agy] [refresh]")), rich.Plain(" — Discover live Codex & AGY CLI models")),
			rich.Concat(rich.Code(rich.Plain("/decide <text>")), rich.Plain(" — Calibrated decision table (Luna/Jev/Gemini)")),
			rich.Concat(rich.Code(rich.Plain("/ephemeral")), rich.Plain(" — Bot API 10.5 private ephemeral reply")),
			rich.Concat(rich.Code(rich.Plain("/checklist")), rich.Plain(" — Bot API 9.1 interactive checklist")),
			rich.Concat(rich.Code(rich.Plain("/miniapp")), rich.Plain(" — Direct Telegram WebApp launch card")),
			rich.Concat(rich.Code(rich.Plain("/chatinfo")), rich.Plain(" — Inspect current group record in DB")),
		).
		Divider().
		Header(rich.Emoji(rich.DefaultIcons.Search), rich.Plain(" Inline & Guest Mode (works in any chat)")).
		Paragraph(
			rich.Emoji(rich.DefaultIcons.Warning),
			rich.Plain(" Prerequisite: enable Inline Mode ("),
			rich.Code(rich.Plain("/setinline")),
			rich.Plain(") and Guest Mode in "),
			rich.Bold(rich.Plain("@BotFather")),
			rich.Plain(" (or set "),
			rich.Code(rich.Plain("BOT_AUTO_CONFIGURE_SETTINGS=true")),
			rich.Plain(")."),
		).
		CodeBlock("text", fmt.Sprintf("@%s                 # browse inline or guest catalog\n@%s card <text>     # send styled RichMessage card\n@%s chat            # share group status/invite card\n@%s decide <text>   # guest calibrated AI decision\n@%s help            # share quick command guide", botHandle, botHandle, botHandle, botHandle, botHandle)).
		Blockquote(
			true,
			rich.Plain("Enterprise Stack Status"),
			rich.Plain(fmt.Sprintf("DB: %s | Cache/Throttle: %s (%d req / %s) | Broker: %s | Users: %d | Active Chats: %d",
				e.cfg.DBDriver, e.cfg.CacheDriver, e.cfg.ThrottleBurst, e.cfg.ThrottleWindow, e.cfg.BrokerDriver, stats.Users, stats.ActiveChats)),
		).
		FallbackHTML(fmt.Sprintf(
			"%s <b>Help &amp; Inline / Guest Mode</b>\n\n• <code>/start</code>, <code>/help</code>, <code>/guest</code>, <code>/ai</code>, <code>/models</code>, <code>/decide</code>, <code>/ephemeral</code>, <code>/checklist</code>\n\n%s <b>Note:</b> enable <code>/setinline</code> and <b>Guest Mode</b> in <b>@BotFather</b>.\n%s <b>Inline / Guest:</b> <code>@%s card Hello</code>\n<blockquote expandable>DB=%s · Cache=%s · Broker=%s · Users=%d · ActiveGroups=%d</blockquote>",
			rich.DefaultIcons.Terminal.HTML(),
			rich.DefaultIcons.Warning.HTML(),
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
