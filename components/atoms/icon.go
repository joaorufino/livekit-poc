package atoms

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type IconType string

const (
	IconVideo       IconType = "video"
	IconVideoOff    IconType = "video-off"
	IconMic         IconType = "mic"
	IconMicOff      IconType = "mic-off"
	IconScreen      IconType = "screen"
	IconScreenOff   IconType = "screen-off"
	IconChat        IconType = "chat"
	IconSettings    IconType = "settings"
	IconParticipant IconType = "participant"
	IconLeave       IconType = "leave"
)

func Icon(iconType IconType, class string) g.Node {
	emoji := GetIconEmoji(iconType)
	return Span(Class("inline-block "+class), g.Text(emoji))
}

func GetIconEmoji(iconType IconType) string {
	switch iconType {
	case IconVideo:
		return "📹"
	case IconVideoOff:
		return "📹❌"
	case IconMic:
		return "🎤"
	case IconMicOff:
		return "🔇"
	case IconScreen:
		return "🖥️"
	case IconScreenOff:
		return "🖥️❌"
	case IconChat:
		return "💬"
	case IconSettings:
		return "⚙️"
	case IconParticipant:
		return "👤"
	case IconLeave:
		return "🚪"
	default:
		return "❓"
	}
}

// SVG Icon component for more professional icons
func SVGIcon(iconType IconType, class string) g.Node {
	svgContent := getSVGPath(iconType)
	return g.Raw(`<svg class="` + class + `" fill="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">` + svgContent + `</svg>`)
}

func getSVGPath(iconType IconType) string {
	switch iconType {
	case IconVideo:
		return `<path d="M17 10.5V7c0-.55-.45-1-1-1H4c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.55 0 1-.45 1-1v-3.5l4 4v-11l-4 4z"/>`
	case IconVideoOff:
		return `<path d="M21 6.5l-4 4V7c0-.55-.45-1-1-1H9.82L21 17.18V6.5zM3.27 2L2 3.27 4.73 6H4c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.21 0 .39-.08.54-.18L19.73 21 21 19.73 3.27 2z"/>`
	case IconMic:
		return `<path d="M12 14c1.66 0 2.99-1.34 2.99-3L15 5c0-1.66-1.34-3-3-3S9 3.34 9 5v6c0 1.66 1.34 3 3 3zm5.3-3c0 3-2.54 5.1-5.3 5.1S6.7 14 6.7 11H5c0 3.41 2.72 6.23 6 6.72V21h2v-3.28c3.28-.48 6-3.3 6-6.72h-1.7z"/>`
	case IconMicOff:
		return `<path d="M19 11h-1.7c0 .74-.16 1.43-.43 2.05l1.23 1.23c.56-.98.9-2.09.9-3.28zm-4.02.17c0-.06.02-.11.02-.17V5c0-1.66-1.34-3-3-3S9 3.34 9 5v.18l5.98 5.99zM4.27 3L3 4.27l6.01 6.01V11c0 1.66 1.33 3 2.99 3 .22 0 .44-.03.65-.08l1.66 1.66c-.71.33-1.5.52-2.31.52-2.76 0-5.3-2.1-5.3-5.1H5c0 3.41 2.72 6.23 6 6.72V21h2v-3.28c.91-.13 1.77-.45 2.54-.9L19.73 21 21 19.73 4.27 3z"/>`
	case IconScreen:
		return `<path d="M20 18c1.1 0 1.99-.9 1.99-2L22 6c0-1.11-.9-2-2-2H4c-1.11 0-2 .89-2 2v10c0 1.1.89 2 2 2H0v2h24v-2h-4zm-7-3.53v-2.19c-2.78 0-4.61.85-6 2.72.56-2.67 2.11-5.33 6-5.87V7l4 3.73-4 3.74z"/>`
	default:
		return ""
	}
}
