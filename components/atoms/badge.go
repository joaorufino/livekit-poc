package atoms

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type BadgeVariant string

const (
	BadgePrimary   BadgeVariant = "primary"
	BadgeSecondary BadgeVariant = "secondary"
	BadgeSuccess   BadgeVariant = "success"
	BadgeWarning   BadgeVariant = "warning"
	BadgeDanger    BadgeVariant = "danger"
	BadgeInfo      BadgeVariant = "info"
	BadgeDefault   BadgeVariant = "default"
)

type BadgeProps struct {
	Text    string
	Variant BadgeVariant
	Size    string // "sm", "md", "lg"
	Dot     bool   // Show a dot indicator
	Class   string
}

func Badge(props BadgeProps) g.Node {
	sizeClasses := getBadgeSizeClasses(props.Size)
	variantClasses := getBadgeVariantClasses(props.Variant)

	classes := "inline-flex items-center font-medium " + sizeClasses + " " + variantClasses
	if props.Class != "" {
		classes += " " + props.Class
	}

	return Span(
		Class(classes),
		g.If(props.Dot,
			Span(Class("w-1.5 h-1.5 rounded-full bg-current mr-1.5")),
		),
		g.Text(props.Text),
	)
}

func getBadgeSizeClasses(size string) string {
	switch size {
	case "sm":
		return "px-2 py-0.5 text-xs rounded"
	case "lg":
		return "px-3 py-1 text-sm rounded-md"
	default: // md
		return "px-2.5 py-0.5 text-xs rounded-full"
	}
}

func getBadgeVariantClasses(variant BadgeVariant) string {
	switch variant {
	case BadgePrimary:
		return "bg-blue-900 text-blue-300"
	case BadgeSecondary:
		return "bg-gray-700 text-gray-300"
	case BadgeSuccess:
		return "bg-green-900 text-green-300"
	case BadgeWarning:
		return "bg-yellow-900 text-yellow-300"
	case BadgeDanger:
		return "bg-red-900 text-red-300"
	case BadgeInfo:
		return "bg-blue-900 text-blue-300"
	default:
		return "bg-gray-700 text-gray-300"
	}
}

func ConnectionQualityIndicator(quality string) g.Node {
	var variant BadgeVariant
	var text string

	switch quality {
	case "excellent":
		variant = BadgeSuccess
		text = "●●●"
	case "good":
		variant = BadgeSuccess
		text = "●●○"
	case "poor":
		variant = BadgeWarning
		text = "●○○"
	default:
		variant = BadgeDanger
		text = "○○○"
	}

	return Badge(BadgeProps{
		Text:    text,
		Variant: variant,
	})
}
