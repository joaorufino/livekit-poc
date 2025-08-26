package templates

import (
	g "maragu.dev/gomponents"
	c "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

type BaseTemplateProps struct {
	Title       string
	Description string
	Body        []g.Node
}

func BaseTemplate(props BaseTemplateProps) g.Node {
	return c.HTML5(c.HTML5Props{
		Title:       props.Title,
		Description: props.Description,
		Language:    "en",
		Head: []g.Node{
			Meta(Charset("utf-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),

			// Tailwind CSS
			Script(Src("https://cdn.tailwindcss.com")),

			// Custom Tailwind config
			Script(g.Raw(`
				tailwind.config = {
					theme: {
						extend: {
							animation: {
								'pulse': 'pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite',
							}
						}
					}
				}
			`)),

			// HTMX
			Script(Src("https://unpkg.com/htmx.org@1.9.10")),
			Script(Src("https://unpkg.com/htmx.org@1.9.10/dist/ext/ws.js")),

			// LiveKit Client SDK - using unpkg CDN which is more reliable
			Script(Src("https://cdn.jsdelivr.net/npm/livekit-client@2.15.5/dist/livekit-client.umd.min.js")),

			// Check if LiveKit loaded
			Script(g.Raw(`
				window.addEventListener('load', function() {
					console.log('Window loaded, checking LiveKit availability:');
					console.log('- LiveKitClient:', typeof LiveKitClient);
					console.log('- LiveKit:', typeof LiveKit);
					console.log('- livekit:', typeof livekit);
					console.log('- window keys with "live":', Object.keys(window).filter(k => k.toLowerCase().includes('live')));
				});
			`)),

			// Custom styles
			StyleEl(g.Raw(`
				.aspect-video {
					aspect-ratio: 16 / 9;
				}
				
				@keyframes pulse {
					0%, 100% {
						opacity: 1;
					}
					50% {
						opacity: .5;
					}
				}
				
				.animate-pulse {
					animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
				}
				
				/* Custom scrollbar */
				::-webkit-scrollbar {
					width: 8px;
					height: 8px;
				}
				
				::-webkit-scrollbar-track {
					background: #1f2937;
				}
				
				::-webkit-scrollbar-thumb {
					background: #4b5563;
					border-radius: 4px;
				}
				
				::-webkit-scrollbar-thumb:hover {
					background: #6b7280;
				}
			`)),

			// App JavaScript
			Script(Src("/static/js/app.js"), Defer()),
			Script(Src("/static/js/devices.js"), Defer()),
		},
		Body: append([]g.Node{
			Class("bg-gray-900 text-white min-h-screen"),
			ID("app"),
		}, props.Body...),
	})
}
