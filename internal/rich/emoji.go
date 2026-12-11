package rich

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/i-execute/GTG/tl"
)

// CustomEmoji binds a Telegram custom_emoji document_id to its Unicode fallback.
type CustomEmoji struct {
	ID       int64
	Fallback string
}

func (e CustomEmoji) HTML() string {
	return fmt.Sprintf(`<tg-emoji emoji-id="%d">%s</tg-emoji>`, e.ID, e.Fallback)
}

func (e CustomEmoji) MTProtoHTML() string {
	return fmt.Sprintf(`<a href="tg://emoji?id=%d">%s</a>`, e.ID, e.Fallback)
}

func (e CustomEmoji) RichText() tl.Dynamic {
	return tl.Dynamic{
		Name: "textCustomEmoji",
		Fields: map[string]any{
			"document_id": e.ID,
			"alt":         e.Fallback,
		},
	}
}

var DefaultIcons = struct {
	Sparkle  CustomEmoji
	Rocket   CustomEmoji
	Shield   CustomEmoji
	Terminal CustomEmoji
	WebApp   CustomEmoji
	Search   CustomEmoji
	Group    CustomEmoji
	Check    CustomEmoji
	Warning  CustomEmoji
	Close    CustomEmoji
}{
	Sparkle:  CustomEmoji{ID: 5368324170671202286, Fallback: "✨"},
	Rocket:   CustomEmoji{ID: 5372917041193828849, Fallback: "🚀"},
	Shield:   CustomEmoji{ID: 5373107480043724304, Fallback: "🛡️"},
	Terminal: CustomEmoji{ID: 5208968969750330825, Fallback: "⚡"},
	WebApp:   CustomEmoji{ID: 5415968693857298117, Fallback: "🌐"},
	Search:   CustomEmoji{ID: 5415867457183164214, Fallback: "🔎"},
	Group:    CustomEmoji{ID: 6032594876506312598, Fallback: "👥"},
	Check:    CustomEmoji{ID: 6138879610386912023, Fallback: "✅"},
	Warning:  CustomEmoji{ID: 5416032847783799335, Fallback: "⚠️"},
	Close:    CustomEmoji{ID: 5213460324425935151, Fallback: "❌"},
}

// NormalizeTGEmoji rewrites <tg-emoji emoji-id="...">x</tg-emoji> into
// <a href="tg://emoji?id=...">x</a> in a single zero-regex scan.
// Returns source untouched with zero allocations when no <tg-emoji tag is present.
func NormalizeTGEmoji(source string) string {
	const openTag = "<tg-emoji"
	const closeTag = "</tg-emoji>"
	first := strings.Index(source, openTag)
	if first < 0 {
		return source
	}
	var out strings.Builder
	out.Grow(len(source) + 16)
	pos := 0
	for {
		idx := strings.Index(source[pos:], openTag)
		if idx < 0 {
			out.WriteString(source[pos:])
			break
		}
		idx += pos
		out.WriteString(source[pos:idx])

		gt := strings.IndexByte(source[idx:], '>')
		if gt < 0 {
			out.WriteString(source[idx:])
			break
		}
		gt += idx
		end := strings.Index(source[gt+1:], closeTag)
		if end < 0 {
			out.WriteString(source[idx:])
			break
		}
		end += gt + 1

		id, ok := extractEmojiID(source[idx+len(openTag) : gt])
		if !ok {
			out.WriteString(source[idx : end+len(closeTag)])
		} else {
			out.WriteString(`<a href="tg://emoji?id=`)
			out.WriteString(id)
			out.WriteString(`">`)
			out.WriteString(source[gt+1 : end])
			out.WriteString(`</a>`)
		}
		pos = end + len(closeTag)
	}
	return out.String()
}

func extractEmojiID(attrs string) (string, bool) {
	const key = "emoji-id="
	i := strings.Index(attrs, key)
	if i < 0 {
		return "", false
	}
	s := attrs[i+len(key):]
	if len(s) < 3 || (s[0] != '"' && s[0] != '\'') {
		return "", false
	}
	q := s[0]
	end := strings.IndexByte(s[1:], q)
	if end <= 0 {
		return "", false
	}
	id := s[1 : 1+end]
	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		return "", false
	}
	return id, true
}
