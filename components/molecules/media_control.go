package molecules

import (
	"livekit-poc/components/atoms"

	g "maragu.dev/gomponents"
)

type MediaControlProps struct {
	Type        string // "video", "audio", "screen"
	IsEnabled   bool
	OnClick     string // JavaScript function
	ShowTooltip bool
	ID          string
}

func MediaControl(props MediaControlProps) g.Node {
	var icon atoms.IconType
	var tooltipText string
	var variant atoms.ButtonVariant

	switch props.Type {
	case "video":
		if props.IsEnabled {
			icon = atoms.IconVideo
			tooltipText = "Turn off camera"
			variant = atoms.ButtonSecondary
		} else {
			icon = atoms.IconVideoOff
			tooltipText = "Turn on camera"
			variant = atoms.ButtonDanger
		}
	case "audio":
		if props.IsEnabled {
			icon = atoms.IconMic
			tooltipText = "Mute microphone"
			variant = atoms.ButtonSecondary
		} else {
			icon = atoms.IconMicOff
			tooltipText = "Unmute microphone"
			variant = atoms.ButtonDanger
		}
	case "screen":
		if props.IsEnabled {
			icon = atoms.IconScreenOff
			tooltipText = "Stop sharing"
			variant = atoms.ButtonSecondary
		} else {
			icon = atoms.IconScreen
			tooltipText = "Share screen"
			variant = atoms.ButtonSecondary
		}
	}

	button := atoms.ButtonComponent(atoms.ButtonProps{
		Text:    "",
		Variant: variant,
		Icon:    atoms.GetIconEmoji(icon),
		ID:      props.ID,
		Class:   "p-3 rounded-full",
		Attrs: []g.Node{
			g.Attr("onclick", props.OnClick),
			g.Attr("data-enabled", func() string {
				if props.IsEnabled {
					return "true"
				}
				return "false"
			}()),
		},
	})

	if props.ShowTooltip {
		return atoms.Tooltip(atoms.TooltipProps{
			Text:     tooltipText,
			Position: atoms.TooltipTop,
			Children: button,
		})
	}

	return button
}
