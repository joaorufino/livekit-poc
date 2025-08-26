package molecules

import (
	"livekit-poc/components/atoms"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/html"
)

type ControlBarProps struct {
	VideoEnabled  bool
	AudioEnabled  bool
	ScreenEnabled bool
	RoomID        string
}

func ControlBar(props ControlBarProps) g.Node {
	return Div(
		ID("control-bar"),
		Class("fixed bottom-4 left-1/2 transform -translate-x-1/2 bg-gray-900 rounded-xl p-4 shadow-xl border border-gray-800"),

		Div(Class("flex items-center space-x-2"),
			// Video toggle
			MediaControl(MediaControlProps{
				Type:        "video",
				IsEnabled:   props.VideoEnabled,
				OnClick:     "toggleVideo()",
				ShowTooltip: true,
				ID:          "toggle-video",
			}),

			// Audio toggle
			MediaControl(MediaControlProps{
				Type:        "audio",
				IsEnabled:   props.AudioEnabled,
				OnClick:     "toggleAudio()",
				ShowTooltip: true,
				ID:          "toggle-audio",
			}),

			// Screen share toggle
			MediaControl(MediaControlProps{
				Type:        "screen",
				IsEnabled:   props.ScreenEnabled,
				OnClick:     "toggleScreen()",
				ShowTooltip: true,
				ID:          "toggle-screen",
			}),

			// Separator
			Div(Class("w-px h-8 bg-gray-700 mx-2")),

			// Settings button
			atoms.ButtonComponent(atoms.ButtonProps{
				Text:    "",
				Icon:    atoms.GetIconEmoji(atoms.IconSettings),
				Variant: atoms.ButtonGhost,
				ID:      "settings-btn",
				Attrs: []g.Node{
					hx.Get("/settings"),
					hx.Target("#modal"),
					hx.Swap("innerHTML"),
				},
			}),

			// Leave button
			atoms.ButtonComponent(atoms.ButtonProps{
				Text:    "Leave",
				Icon:    atoms.GetIconEmoji(atoms.IconLeave),
				Variant: atoms.ButtonDanger,
				ID:      "leave-btn",
				Attrs: []g.Node{
					hx.Post("/room/leave"),
					hx.Vals(`{"room": "` + props.RoomID + `"}`),
				},
			}),
		),
	)
}

func MediaDeviceSelect(deviceType string) g.Node {
	labelText := "Microphone"
	if deviceType == "video" {
		labelText = "Camera"
	}

	return Div(
		Class("flex items-center space-x-2"),

		Label(
			For(deviceType+"-select"),
			Class("text-sm font-medium text-gray-300"),
			g.Text(labelText),
		),

		atoms.SelectInput(
			deviceType+"-select",
			deviceType+"-device",
			"",
			[]atoms.SelectOption{
				{Value: "default", Text: "Default", Selected: true},
			},
			Class("flex-1"),
			hx.Get("/devices/"+deviceType),
			hx.Trigger("load"),
			hx.Swap("innerHTML"),
		),
	)
}
