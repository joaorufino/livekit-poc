package atoms

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type InputProps struct {
	ID          string
	Name        string
	Type        string
	Placeholder string
	Value       string
	Required    bool
	Class       string
	Label       string
	Attrs       []g.Node
}

func TextInput(props InputProps) g.Node {
	inputType := props.Type
	if inputType == "" {
		inputType = "text"
	}

	classes := "w-full px-3 py-2 bg-gray-800 text-white rounded-lg border border-gray-700 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-opacity-50"
	if props.Class != "" {
		classes += " " + props.Class
	}

	attrs := []g.Node{
		Type(inputType),
		Class(classes),
	}

	if props.ID != "" {
		attrs = append(attrs, ID(props.ID))
	}
	if props.Name != "" {
		attrs = append(attrs, Name(props.Name))
	}
	if props.Placeholder != "" {
		attrs = append(attrs, Placeholder(props.Placeholder))
	}
	if props.Value != "" {
		attrs = append(attrs, Value(props.Value))
	}
	if props.Required {
		attrs = append(attrs, Required())
	}

	attrs = append(attrs, props.Attrs...)

	inputElement := Input(attrs...)

	if props.Label != "" {
		return Div(Class("space-y-2"),
			Label(
				g.If(props.ID != "", For(props.ID)),
				Class("block text-sm font-medium text-gray-300"),
				g.Text(props.Label),
			),
			inputElement,
		)
	}

	return inputElement
}

func SelectInput(id, name, label string, options []SelectOption, attrs ...g.Node) g.Node {
	selectAttrs := []g.Node{
		ID(id),
		Name(name),
		Class("w-full px-3 py-2 bg-gray-800 text-white rounded-lg border border-gray-700 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-opacity-50"),
	}
	selectAttrs = append(selectAttrs, attrs...)

	optionNodes := []g.Node{}
	for _, opt := range options {
		optionAttrs := []g.Node{Value(opt.Value), g.Text(opt.Text)}
		if opt.Selected {
			optionAttrs = append([]g.Node{Selected()}, optionAttrs...)
		}
		optionNodes = append(optionNodes, Option(optionAttrs...))
	}

	selectElement := Select(append(selectAttrs, optionNodes...)...)

	if label != "" {
		return Div(Class("space-y-2"),
			Label(For(id), Class("block text-sm font-medium text-gray-300"), g.Text(label)),
			selectElement,
		)
	}

	return selectElement
}

type SelectOption struct {
	Value    string
	Text     string
	Selected bool
}
