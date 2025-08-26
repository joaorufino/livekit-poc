package atoms

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type ButtonVariant string

const (
	ButtonPrimary   ButtonVariant = "primary"
	ButtonSecondary ButtonVariant = "secondary"
	ButtonDanger    ButtonVariant = "danger"
	ButtonGhost     ButtonVariant = "ghost"
)

type ButtonProps struct {
	Text     string
	Variant  ButtonVariant
	Icon     string
	Disabled bool
	ID       string
	Class    string
	Attrs    []g.Node
}

func ButtonComponent(props ButtonProps) g.Node {
	classes := getButtonClasses(props.Variant)
	if props.Class != "" {
		classes += " " + props.Class
	}

	children := []g.Node{}
	if props.Icon != "" {
		children = append(children, Span(Class("mr-2"), g.Text(props.Icon)))
	}
	children = append(children, g.Text(props.Text))

	attrs := []g.Node{
		Class(classes),
	}
	if props.ID != "" {
		attrs = append(attrs, ID(props.ID))
	}
	if props.Disabled {
		attrs = append(attrs, Disabled())
	}
	attrs = append(attrs, props.Attrs...)

	return Button(
		append(attrs, children...)...,
	)
}

func getButtonClasses(variant ButtonVariant) string {
	base := "px-4 py-2 rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-900"

	switch variant {
	case ButtonPrimary:
		return base + " bg-blue-600 hover:bg-blue-700 text-white focus:ring-blue-500"
	case ButtonSecondary:
		return base + " bg-gray-700 hover:bg-gray-600 text-white focus:ring-gray-500"
	case ButtonDanger:
		return base + " bg-red-600 hover:bg-red-700 text-white focus:ring-red-500"
	case ButtonGhost:
		return base + " bg-transparent hover:bg-gray-800 text-gray-300 focus:ring-gray-500"
	default:
		return base + " bg-gray-700 hover:bg-gray-600 text-white focus:ring-gray-500"
	}
}
