package atoms

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type TooltipPosition string

const (
	TooltipTop    TooltipPosition = "top"
	TooltipBottom TooltipPosition = "bottom"
	TooltipLeft   TooltipPosition = "left"
	TooltipRight  TooltipPosition = "right"
)

type TooltipProps struct {
	Text     string
	Position TooltipPosition
	Children g.Node
}

func Tooltip(props TooltipProps) g.Node {
	positionClasses := getTooltipPositionClasses(props.Position)

	return Div(
		Class("relative group inline-block"),
		props.Children,
		Div(
			Class("absolute z-50 invisible group-hover:visible opacity-0 group-hover:opacity-100 transition-all duration-200 "+positionClasses),
			Div(
				Class("bg-gray-900 text-white text-xs rounded py-1 px-2 whitespace-nowrap border border-gray-700"),
				g.Text(props.Text),
			),
		),
	)
}

func getTooltipPositionClasses(position TooltipPosition) string {
	switch position {
	case TooltipTop:
		return "bottom-full left-1/2 transform -translate-x-1/2 mb-2"
	case TooltipBottom:
		return "top-full left-1/2 transform -translate-x-1/2 mt-2"
	case TooltipLeft:
		return "right-full top-1/2 transform -translate-y-1/2 mr-2"
	case TooltipRight:
		return "left-full top-1/2 transform -translate-y-1/2 ml-2"
	default:
		return "bottom-full left-1/2 transform -translate-x-1/2 mb-2"
	}
}
