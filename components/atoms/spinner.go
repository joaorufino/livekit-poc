package atoms

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type SpinnerSize string

const (
	SpinnerSmall  SpinnerSize = "sm"
	SpinnerMedium SpinnerSize = "md"
	SpinnerLarge  SpinnerSize = "lg"
)

type SpinnerProps struct {
	Size  SpinnerSize
	Color string // Tailwind color class like "text-blue-500"
	Class string
}

func Spinner(props SpinnerProps) g.Node {
	sizeClass := getSpinnerSizeClass(props.Size)
	color := props.Color
	if color == "" {
		color = "text-white"
	}

	return Div(
		Class("inline-block "+props.Class),
		g.Raw(`<svg class="animate-spin `+sizeClass+` `+color+`" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
			<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
			<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
		</svg>`),
	)
}

func getSpinnerSizeClass(size SpinnerSize) string {
	switch size {
	case SpinnerSmall:
		return "h-4 w-4"
	case SpinnerMedium:
		return "h-6 w-6"
	case SpinnerLarge:
		return "h-8 w-8"
	default:
		return "h-6 w-6"
	}
}

// Loading skeleton for content placeholders
type SkeletonProps struct {
	Width  string // e.g., "w-full", "w-32"
	Height string // e.g., "h-4", "h-32"
	Class  string
	Round  bool
}

func Skeleton(props SkeletonProps) g.Node {
	classes := "animate-pulse bg-gray-700 "

	if props.Width != "" {
		classes += props.Width + " "
	} else {
		classes += "w-full "
	}

	if props.Height != "" {
		classes += props.Height + " "
	} else {
		classes += "h-4 "
	}

	if props.Round {
		classes += "rounded-full "
	} else {
		classes += "rounded "
	}

	classes += props.Class

	return Div(Class(classes))
}
