package organisms

import (
	"livekit-poc/components/molecules"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type VideoGridLayout string

const (
	GridLayoutAuto     VideoGridLayout = "auto"
	GridLayoutGrid     VideoGridLayout = "grid"
	GridLayoutFocus    VideoGridLayout = "focus"
	GridLayoutCarousel VideoGridLayout = "carousel"
)

type Participant struct {
	ID                string
	Name              string
	VideoTrackID      string
	AudioTrackID      string
	IsMuted           bool
	IsVideoOff        bool
	IsSpeaking        bool
	IsScreenSharing   bool
	ConnectionQuality string
}

type VideoGridProps struct {
	Participants     []Participant
	Layout           VideoGridLayout
	LocalParticipant *Participant
}

func VideoGrid(props VideoGridProps) g.Node {
	gridClass := getGridClass(len(props.Participants), props.Layout)

	return Div(
		ID("video-grid"),
		Class("relative h-full w-full p-4"),

		// Main grid
		Div(
			Class(gridClass),

			g.Group(g.Map(props.Participants, func(p Participant) g.Node {
				return molecules.ParticipantTile(molecules.ParticipantTileProps{
					ParticipantID:     p.ID,
					ParticipantName:   p.Name,
					VideoTrackID:      p.VideoTrackID,
					AudioTrackID:      p.AudioTrackID,
					IsMuted:           p.IsMuted,
					IsVideoOff:        p.IsVideoOff,
					IsSpeaking:        p.IsSpeaking,
					ConnectionQuality: p.ConnectionQuality,
				})
			})),
		),

		// Local participant preview
		func() g.Node {
			if props.LocalParticipant != nil {
				return LocalVideoPreview(*props.LocalParticipant)
			}
			return nil
		}(),
	)
}

func LocalVideoPreview(participant Participant) g.Node {
	return Div(
		ID("local-preview"),
		Class("absolute bottom-4 right-4 w-64 z-10"),

		Div(
			Class("relative aspect-video bg-gray-900 rounded-lg overflow-hidden shadow-xl border border-gray-700"),

			// Video or placeholder
			g.If(participant.VideoTrackID != "" && !participant.IsVideoOff,
				Video(
					ID("local-video"),
					Class("w-full h-full object-cover"),
					g.Attr("autoplay"),
					g.Attr("muted"),
					g.Attr("playsinline"),
				),
			),

			g.If(participant.IsVideoOff,
				Div(Class("absolute inset-0 flex items-center justify-center"),
					Span(Class("text-4xl text-gray-600"), g.Text("📹")),
				),
			),

			// Label
			Div(Class("absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/70 to-transparent p-2"),
				Span(Class("text-xs text-white"), g.Text("You")),
			),
		),
	)
}

func getGridClass(participantCount int, layout VideoGridLayout) string {
	baseClass := "grid gap-4 h-full"

	switch layout {
	case GridLayoutFocus:
		return baseClass + " grid-cols-1"
	case GridLayoutCarousel:
		return "flex space-x-4 overflow-x-auto h-full"
	case GridLayoutGrid:
		fallthrough
	default:
		// Auto-adjust grid based on participant count
		switch {
		case participantCount <= 1:
			return baseClass + " grid-cols-1"
		case participantCount <= 2:
			return baseClass + " grid-cols-1 md:grid-cols-2"
		case participantCount <= 4:
			return baseClass + " grid-cols-2"
		case participantCount <= 6:
			return baseClass + " grid-cols-2 md:grid-cols-3"
		case participantCount <= 9:
			return baseClass + " grid-cols-3"
		default:
			return baseClass + " grid-cols-3 md:grid-cols-4"
		}
	}
}

func FocusLayout(mainParticipant Participant, otherParticipants []Participant) g.Node {
	return Div(
		Class("flex h-full"),

		// Main focused participant
		Div(Class("flex-1 p-4"),
			molecules.ParticipantTile(molecules.ParticipantTileProps{
				ParticipantID:     mainParticipant.ID,
				ParticipantName:   mainParticipant.Name,
				VideoTrackID:      mainParticipant.VideoTrackID,
				AudioTrackID:      mainParticipant.AudioTrackID,
				IsMuted:           mainParticipant.IsMuted,
				IsVideoOff:        mainParticipant.IsVideoOff,
				IsSpeaking:        mainParticipant.IsSpeaking,
				ConnectionQuality: mainParticipant.ConnectionQuality,
			}),
		),

		// Side panel with other participants
		g.If(len(otherParticipants) > 0,
			Div(Class("w-64 overflow-y-auto p-4 space-y-2 bg-gray-900 border-l border-gray-800"),
				g.Group(g.Map(otherParticipants, func(p Participant) g.Node {
					return Div(Class("aspect-video"),
						molecules.ParticipantTile(molecules.ParticipantTileProps{
							ParticipantID:     p.ID,
							ParticipantName:   p.Name,
							VideoTrackID:      p.VideoTrackID,
							AudioTrackID:      p.AudioTrackID,
							IsMuted:           p.IsMuted,
							IsVideoOff:        p.IsVideoOff,
							IsSpeaking:        p.IsSpeaking,
							ConnectionQuality: p.ConnectionQuality,
						}),
					)
				})),
			),
		),
	)
}
