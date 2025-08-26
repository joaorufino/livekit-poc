package pages

import (
	"livekit-poc/components/atoms"
	"livekit-poc/templates"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/html"
)

func HomePage() g.Node {
	return templates.BaseTemplate(templates.BaseTemplateProps{
		Title:       "LiveKit Video Conference",
		Description: "Join or create a video conference room",
		Body: []g.Node{
			Div(Class("min-h-screen flex items-center justify-center p-4 bg-gradient-to-br from-gray-900 via-gray-800 to-gray-900"),
				Div(Class("max-w-md w-full"),
					// Logo/Header with animation
					Div(Class("text-center mb-8 animate-fade-in"),
						// Logo using atoms
						Div(Class("mb-4 flex justify-center"),
							atoms.Avatar(atoms.AvatarProps{
								Name:  "LK",
								Size:  atoms.AvatarXLarge,
								Class: "ring-4 ring-blue-500/50",
							}),
						),
						H1(Class("text-4xl font-bold text-white mb-2"),
							g.Text("LiveKit Conference"),
						),
						P(Class("text-gray-400"),
							g.Text("High-quality video meetings for everyone"),
						),
					),

					// Join form card with better styling
					Div(Class("bg-gray-800/50 backdrop-blur-lg rounded-xl shadow-2xl p-8 border border-gray-700/50"),
						Form(
							ID("join-form"),
							Class("space-y-6"),
							hx.Post("/room/prejoin"),
							hx.Target("#app"),
							hx.Swap("innerHTML"),

							atoms.TextInput(atoms.InputProps{
								ID:          "username",
								Name:        "username",
								Label:       "Your Name",
								Placeholder: "Enter your name",
								Required:    true,
							}),

							atoms.TextInput(atoms.InputProps{
								ID:          "room",
								Name:        "room",
								Label:       "Room Name",
								Placeholder: "Enter or create room name",
								Required:    true,
							}),

							atoms.ButtonComponent(atoms.ButtonProps{
								Text:    "Continue to Setup",
								Variant: atoms.ButtonPrimary,
								Class:   "w-full",
								Attrs: []g.Node{
									Type("submit"),
								},
							}),
						),

						// Divider
						Div(Class("relative my-6"),
							Div(Class("absolute inset-0 flex items-center"),
								Div(Class("w-full border-t border-gray-700")),
							),
							Div(Class("relative flex justify-center text-sm"),
								Span(Class("px-2 bg-gray-800 text-gray-400"),
									g.Text("or"),
								),
							),
						),

						// Quick actions
						Div(Class("space-y-3"),
							atoms.ButtonComponent(atoms.ButtonProps{
								Text:    "Create Instant Room",
								Variant: atoms.ButtonSecondary,
								Class:   "w-full",
								Attrs: []g.Node{
									hx.Post("/room/instant"),
									hx.Target("#app"),
									hx.Swap("innerHTML"),
								},
							}),

							atoms.ButtonComponent(atoms.ButtonProps{
								Text:    "Join with Room Code",
								Variant: atoms.ButtonGhost,
								Class:   "w-full",
								Attrs: []g.Node{
									g.Attr("onclick", "showRoomCodeModal()"),
								},
							}),

							// Sword Health PT Assessment
							Div(Class("pt-3 mt-3 border-t border-gray-700"),
								P(Class("text-xs text-gray-500 mb-2 text-center"),
									g.Text("Sword Health Demo"),
								),
								atoms.ButtonComponent(atoms.ButtonProps{
									Text:    "🤖 AI PT Assessment",
									Variant: atoms.ButtonPrimary,
									Class:   "w-full bg-gradient-to-r from-blue-600 to-teal-600 hover:from-blue-700 hover:to-teal-700",
									Attrs: []g.Node{
										hx.Post("/pt/assessment"),
										hx.Target("#app"),
										hx.Swap("innerHTML"),
									},
								}),
							),
						),
					),

					// Features
					Div(Class("mt-8 grid grid-cols-3 gap-4 text-center"),
						FeatureItem("🎥", "HD Video"),
						FeatureItem("🔊", "Crystal Audio"),
						FeatureItem("🔒", "Secure"),
					),
				),
			),
		},
	})
}

func FeatureItem(icon, text string) g.Node {
	return Div(Class("text-gray-400"),
		Div(Class("text-2xl mb-1"), g.Text(icon)),
		P(Class("text-xs"), g.Text(text)),
	)
}
