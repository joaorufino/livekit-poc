package molecules

import (
	"livekit-poc/components/atoms"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type ParticipantTileProps struct {
	ParticipantID     string
	ParticipantName   string
	VideoTrackID      string
	AudioTrackID      string
	IsMuted           bool
	IsVideoOff        bool
	IsSpeaking        bool
	ConnectionQuality string
}

func ParticipantTile(props ParticipantTileProps) g.Node {
	containerClasses := "relative aspect-video bg-gray-800 rounded-lg overflow-hidden"
	if props.IsSpeaking {
		containerClasses += " ring-2 ring-green-500"
	}

	return Div(
		ID("participant-"+props.ParticipantID),
		Class(containerClasses),

		// Video element or placeholder
		g.If(props.VideoTrackID != "" && !props.IsVideoOff,
			atoms.VideoTrack(atoms.VideoProps{
				ID:       props.VideoTrackID,
				Muted:    true,
				Autoplay: true,
			}),
		),

		// Placeholder when video is off
		g.If(props.IsVideoOff,
			Div(Class("absolute inset-0 flex items-center justify-center bg-gray-900"),
				atoms.Icon(atoms.IconParticipant, "text-6xl text-gray-600"),
			),
		),

		// Audio element (always hidden)
		g.If(props.AudioTrackID != "",
			atoms.AudioTrack(props.AudioTrackID),
		),

		// Participant info overlay
		Div(Class("absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/70 to-transparent p-2"),
			Div(Class("flex items-center justify-between"),
				// Name
				Span(Class("text-sm font-medium text-white truncate"),
					g.Text(props.ParticipantName)),

				// Status indicators
				Div(Class("flex items-center space-x-1"),
					// Mute indicator
					g.If(props.IsMuted,
						atoms.Icon(atoms.IconMicOff, "text-red-500 text-sm"),
					),
					// Connection quality
					atoms.ConnectionQualityIndicator(props.ConnectionQuality),
				),
			),
		),

		// Muted overlay icon
		g.If(props.IsMuted,
			Div(Class("absolute top-2 right-2"),
				atoms.Badge(atoms.BadgeProps{
					Text:    "Muted",
					Variant: atoms.BadgeDanger,
				}),
			),
		),
	)
}

func ParticipantAudioTile(participantID, participantName string, isSpeaking bool) g.Node {
	containerClasses := "flex items-center space-x-3 p-3 bg-gray-800 rounded-lg"
	if isSpeaking {
		containerClasses += " ring-2 ring-green-500"
	}

	return Div(
		ID("participant-audio-"+participantID),
		Class(containerClasses),

		atoms.Icon(atoms.IconParticipant, "text-2xl text-gray-400"),

		Div(Class("flex-1"),
			P(Class("text-sm font-medium text-white"), g.Text(participantName)),
			g.If(isSpeaking,
				P(Class("text-xs text-green-400"), g.Text("Speaking")),
			),
		),

		// Audio visualizer placeholder
		Div(Class("flex items-center space-x-1"),
			g.Raw(`<div class="w-1 h-4 bg-gray-600 rounded-full animate-pulse"></div>`),
			g.Raw(`<div class="w-1 h-6 bg-gray-600 rounded-full animate-pulse" style="animation-delay: 75ms;"></div>`),
			g.Raw(`<div class="w-1 h-4 bg-gray-600 rounded-full animate-pulse" style="animation-delay: 150ms;"></div>`),
		),
	)
}
