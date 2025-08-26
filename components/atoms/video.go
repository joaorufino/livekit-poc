package atoms

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type VideoProps struct {
	ID       string
	Class    string
	Muted    bool
	Autoplay bool
	Controls bool
	Attrs    []g.Node
}

func VideoTrack(props VideoProps) g.Node {
	attrs := []g.Node{}

	if props.ID != "" {
		attrs = append(attrs, ID(props.ID))
	}

	classes := "w-full h-full object-cover bg-gray-800"
	if props.Class != "" {
		classes += " " + props.Class
	}
	attrs = append(attrs, Class(classes))

	if props.Muted {
		attrs = append(attrs, g.Attr("muted"))
	}

	if props.Autoplay {
		attrs = append(attrs, g.Attr("autoplay"))
	}

	if props.Controls {
		attrs = append(attrs, g.Attr("controls"))
	}

	// Always add playsinline for mobile compatibility
	attrs = append(attrs, g.Attr("playsinline"))

	attrs = append(attrs, props.Attrs...)

	return Video(attrs...)
}

func AudioTrack(id string) g.Node {
	return Audio(
		ID(id),
		g.Attr("autoplay"),
		g.Attr("hidden"),
	)
}
