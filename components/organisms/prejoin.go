package organisms

import (
	"livekit-poc/components/atoms"
	"livekit-poc/components/molecules"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/html"
)

type PreJoinProps struct {
	RoomName string
	UserName string
}

func PreJoin(props PreJoinProps) g.Node {
	return Div(
		ID("prejoin"),
		Class("min-h-screen bg-gray-900 flex items-center justify-center p-4"),

		Div(Class("max-w-4xl w-full bg-gray-800 rounded-xl shadow-2xl overflow-hidden"),
			Div(Class("flex flex-col lg:flex-row"),
				// Preview section
				Div(Class("lg:w-2/3 p-8"),
					H2(Class("text-2xl font-bold text-white mb-6"),
						g.Text("Setup your devices"),
					),

					// Video preview
					Div(Class("aspect-video bg-gray-900 rounded-lg overflow-hidden mb-6"),
						Video(
							ID("preview-video"),
							Class("w-full h-full object-cover"),
							g.Attr("autoplay"),
							g.Attr("muted"),
							g.Attr("playsinline"),
						),

						// Overlay for when video is off
						Div(
							ID("video-off-overlay"),
							Class("hidden absolute inset-0 flex items-center justify-center bg-gray-900"),
							atoms.Icon(atoms.IconVideoOff, "text-6xl text-gray-600"),
						),
					),

					// Device selectors
					Div(Class("space-y-4"),
						molecules.MediaDeviceSelect("video"),
						molecules.MediaDeviceSelect("audio"),

						// Preview controls
						Div(Class("flex space-x-2 mt-4"),
							atoms.ButtonComponent(atoms.ButtonProps{
								Text:    "Test Video",
								Icon:    atoms.GetIconEmoji(atoms.IconVideo),
								Variant: atoms.ButtonSecondary,
								ID:      "test-video",
								Attrs: []g.Node{
									g.Attr("onclick", "testVideo()"),
								},
							}),

							atoms.ButtonComponent(atoms.ButtonProps{
								Text:    "Test Audio",
								Icon:    atoms.GetIconEmoji(atoms.IconMic),
								Variant: atoms.ButtonSecondary,
								ID:      "test-audio",
								Attrs: []g.Node{
									g.Attr("onclick", "testAudio()"),
								},
							}),
						),
					),
				),

				// Join form section
				Div(Class("lg:w-1/3 bg-gray-850 p-8 border-l border-gray-700"),
					H3(Class("text-xl font-semibold text-white mb-6"),
						g.Text("Join Room"),
					),

					Form(
						ID("join-form"),
						Class("space-y-4"),
						hx.Post("/room/join"),
						hx.Target("#app"),
						hx.Swap("innerHTML"),

						// Hidden room name if provided
						g.If(props.RoomName != "",
							Input(
								Type("hidden"),
								Name("room"),
								Value(props.RoomName),
							),
						),

						// Room name input (if not provided)
						g.If(props.RoomName == "",
							atoms.TextInput(atoms.InputProps{
								ID:          "room-name",
								Name:        "room",
								Label:       "Room Name",
								Placeholder: "Enter room name",
								Required:    true,
							}),
						),

						// Display room name if provided
						g.If(props.RoomName != "",
							Div(Class("mb-4"),
								Label(Class("block text-sm font-medium text-gray-300 mb-2"),
									g.Text("Room"),
								),
								Div(Class("px-3 py-2 bg-gray-700 rounded-lg text-white"),
									g.Text(props.RoomName),
								),
							),
						),

						// User name input
						atoms.TextInput(atoms.InputProps{
							ID:          "user-name",
							Name:        "username",
							Label:       "Your Name",
							Placeholder: "Enter your name",
							Value:       props.UserName,
							Required:    true,
						}),

						// Join settings
						Div(Class("space-y-3 py-4"),
							Label(Class("flex items-center space-x-2 text-sm text-gray-300 cursor-pointer"),
								Input(
									Type("checkbox"),
									Name("start-video"),
									ID("start-video"),
									Checked(),
									Class("rounded bg-gray-700 border-gray-600 text-blue-600 focus:ring-blue-500"),
								),
								Span(g.Text("Join with video enabled")),
							),

							Label(Class("flex items-center space-x-2 text-sm text-gray-300 cursor-pointer"),
								Input(
									Type("checkbox"),
									Name("start-audio"),
									ID("start-audio"),
									Checked(),
									Class("rounded bg-gray-700 border-gray-600 text-blue-600 focus:ring-blue-500"),
								),
								Span(g.Text("Join with microphone enabled")),
							),

							// Join button
							atoms.ButtonComponent(atoms.ButtonProps{
								Text:    "Join Room",
								Variant: atoms.ButtonPrimary,
								Class:   "w-full",
								Attrs: []g.Node{
									Type("submit"),
								},
							}),
						),

						// Room info
						g.If(props.RoomName != "",
							Div(Class("mt-6 p-4 bg-gray-700 rounded-lg"),
								P(Class("text-sm text-gray-300"),
									g.Text("Share this room name with others to join:"),
								),
								Div(Class("mt-2 flex items-center space-x-2"),
									Code(Class("flex-1 px-3 py-2 bg-gray-800 rounded text-white text-sm"),
										g.Text(props.RoomName),
									),
									atoms.ButtonComponent(atoms.ButtonProps{
										Text:    "Copy",
										Variant: atoms.ButtonGhost,
										Attrs: []g.Node{
											g.Attr("onclick", `navigator.clipboard.writeText('`+props.RoomName+`')`),
										},
									}),
								),
							),
						),
					),
				),
			),
		),
	)
}
