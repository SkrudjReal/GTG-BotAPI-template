package bot

import (
	"context"
	"fmt"

	"github.com/SkrudjReal/gtg-bot-template/internal/middleware"
	"github.com/SkrudjReal/gtg-bot-template/internal/rich"
)

func (e *Engine) handleCallback(ctx context.Context, ev *middleware.Event) error {
	switch ev.Data {
	case "menu:start":
		rm, kb := e.buildStartView(ctx, "")
		_ = e.AnswerCallback(ctx, ev.QueryID, "", false)
		if e.cfg.StartPreviewURL != "" {
			opt := WebPreviewOptions{
				URL:        e.cfg.StartPreviewURL,
				AboveText:  e.cfg.StartPreviewAbove,
				SmallMedia: e.cfg.StartPreviewSmall,
			}
			if err := e.EditHTMLWithPreview(ctx, ev.ChatID, ev.MessageID, rm.RawFallbackHTML(), opt, kb); err == nil {
				return nil
			}
		}
		return e.EditRichMessage(ctx, ev.ChatID, ev.MessageID, rm, kb)

	case "menu:help":
		rm, kb := e.buildHelpView(ctx)
		_ = e.AnswerCallback(ctx, ev.QueryID, "", false)
		return e.EditRichMessage(ctx, ev.ChatID, ev.MessageID, rm, kb)

	case "demo:html":
		_ = e.AnswerCallback(ctx, ev.QueryID, "Sending HTML + Premium Emoji demo", false)
		htmlDemo := fmt.Sprintf(
			"%s <b>HTML + Premium Emoji Demo</b>\n\n"+
				"%s Works with <code>&lt;tg-emoji&gt;</code> converted directly into MTProto <code>messageEntityCustomEmoji</code>.\n"+
				"<tg-spoiler>Spoiler text rendered via MTProto entities</tg-spoiler>\n"+
				"<blockquote expandable>%s Expandable blockquote with custom emoji inside!</blockquote>",
			rich.DefaultIcons.Sparkle.HTML(),
			rich.DefaultIcons.Check.HTML(),
			rich.DefaultIcons.Rocket.HTML(),
		)
		kb := rich.NewKeyboard().
			Row(rich.CallbackButton("Back to Start", "menu:start", rich.StylePrimary, rich.DefaultIcons.Rocket.ID))
		return e.SendHTML(ctx, ev.ChatID, htmlDemo, kb)

	case "menu:close":
		_ = e.AnswerCallback(ctx, ev.QueryID, "Closed", false)
		return e.DeleteMessages(ctx, ev.ChatID, []int32{ev.MessageID})

	default:
		return e.AnswerCallback(ctx, ev.QueryID, "Unknown action", true)
	}
}
