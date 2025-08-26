package molecules

import (
	"livekit-poc/components/atoms"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type ParticipantInfoProps struct {
	Name              string
	Role              string // "host", "participant", "viewer"
	IsSpeaking        bool
	IsMuted           bool
	IsVideoOff        bool
	ConnectionQuality string // "excellent", "good", "poor"
	ShowAvatar        bool
	AvatarURL         string
}

func ParticipantInfo(props ParticipantInfoProps) g.Node {
	return Div(
		Class("flex items-center space-x-3 p-2 rounded-lg bg-gray-800/50"),

		// Avatar
		g.If(props.ShowAvatar,
			atoms.Avatar(atoms.AvatarProps{
				Name:      props.Name,
				ImageURL:  props.AvatarURL,
				Size:      atoms.AvatarMedium,
				ShowBadge: true,
				BadgeType: getStatusFromConnection(props.ConnectionQuality),
			}),
		),

		// Info
		Div(
			Class("flex-1 min-w-0"),
			Div(
				Class("flex items-center space-x-2"),
				P(
					Class("text-sm font-medium text-white truncate"),
					g.Text(props.Name),
				),
				g.If(props.Role == "host",
					atoms.Badge(atoms.BadgeProps{
						Text:    "Host",
						Variant: atoms.BadgePrimary,
					}),
				),
			),

			// Status indicators
			Div(
				Class("flex items-center space-x-2 mt-1"),

				// Speaking indicator
				g.If(props.IsSpeaking,
					Span(
						Class("flex items-center text-xs text-green-400"),
						atoms.Icon(atoms.IconType("speaking"), "w-3 h-3 mr-1"),
						g.Text("Speaking"),
					),
				),

				// Muted indicator
				g.If(props.IsMuted,
					Span(
						Class("text-xs text-gray-500"),
						atoms.Icon(atoms.IconMicOff, "w-3 h-3"),
					),
				),

				// Video off indicator
				g.If(props.IsVideoOff,
					Span(
						Class("text-xs text-gray-500"),
						atoms.Icon(atoms.IconVideoOff, "w-3 h-3"),
					),
				),

				// Connection quality
				ConnectionQualityIndicator(props.ConnectionQuality),
			),
		),
	)
}

func ConnectionQualityIndicator(quality string) g.Node {
	var bars int
	var color string

	switch quality {
	case "excellent":
		bars = 3
		color = "text-green-500"
	case "good":
		bars = 2
		color = "text-yellow-500"
	case "poor":
		bars = 1
		color = "text-red-500"
	default:
		bars = 0
		color = "text-gray-500"
	}

	return Div(
		Class("flex items-center space-x-0.5 "+color),
		g.Map([]int{1, 2, 3}, func(i int) g.Node {
			opacity := "opacity-20"
			if i <= bars {
				opacity = "opacity-100"
			}
			return Div(
				Class("w-1 bg-current "+opacity),
				StyleAttr(func() string {
					height := i * 3
					return "height: " + string(height) + "px"
				}()),
			)
		}),
	)
}

func getStatusFromConnection(quality string) string {
	switch quality {
	case "excellent", "good":
		return "online"
	case "poor":
		return "busy"
	default:
		return "offline"
	}
}
