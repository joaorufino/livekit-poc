package atoms

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type AvatarSize string

const (
	AvatarSmall  AvatarSize = "sm"
	AvatarMedium AvatarSize = "md"
	AvatarLarge  AvatarSize = "lg"
	AvatarXLarge AvatarSize = "xl"
)

type AvatarProps struct {
	Name      string
	ImageURL  string
	Size      AvatarSize
	ShowBadge bool
	BadgeType string // "online", "offline", "busy"
	Class     string
}

func Avatar(props AvatarProps) g.Node {
	sizeClass := getAvatarSizeClass(props.Size)
	initials := getInitials(props.Name)

	avatarContent := g.If(props.ImageURL != "",
		Img(
			Src(props.ImageURL),
			Alt(props.Name),
			Class("w-full h-full object-cover"),
		),
	)

	if props.ImageURL == "" {
		avatarContent = Div(
			Class("w-full h-full flex items-center justify-center bg-gradient-to-br from-blue-500 to-purple-600 text-white font-semibold"),
			g.Text(initials),
		)
	}

	return Div(
		Class("relative inline-block "+props.Class),
		Div(
			Class("overflow-hidden rounded-full "+sizeClass),
			avatarContent,
		),
		g.If(props.ShowBadge,
			Span(
				Class(getBadgeClasses(props.BadgeType, props.Size)),
			),
		),
	)
}

func getAvatarSizeClass(size AvatarSize) string {
	switch size {
	case AvatarSmall:
		return "w-8 h-8 text-xs"
	case AvatarMedium:
		return "w-10 h-10 text-sm"
	case AvatarLarge:
		return "w-12 h-12 text-base"
	case AvatarXLarge:
		return "w-16 h-16 text-lg"
	default:
		return "w-10 h-10 text-sm"
	}
}

func getBadgeClasses(badgeType string, size AvatarSize) string {
	// Position and size based on avatar size
	position := "absolute bottom-0 right-0 transform translate-x-1/4 -translate-y-1/4"

	var sizeClass string
	switch size {
	case AvatarSmall:
		sizeClass = "w-2 h-2"
	case AvatarMedium:
		sizeClass = "w-2.5 h-2.5"
	case AvatarLarge:
		sizeClass = "w-3 h-3"
	case AvatarXLarge:
		sizeClass = "w-4 h-4"
	default:
		sizeClass = "w-2.5 h-2.5"
	}

	var colorClass string
	switch badgeType {
	case "online":
		colorClass = "bg-green-500"
	case "offline":
		colorClass = "bg-gray-500"
	case "busy":
		colorClass = "bg-red-500"
	default:
		colorClass = "bg-gray-500"
	}

	return position + " " + sizeClass + " " + colorClass + " rounded-full border-2 border-gray-900"
}

func getInitials(name string) string {
	if name == "" {
		return "?"
	}

	// Simple implementation - takes first character
	// Could be enhanced to take first letter of first and last name
	runes := []rune(name)
	if len(runes) > 0 {
		return string(runes[0:1])
	}
	return "?"
}
