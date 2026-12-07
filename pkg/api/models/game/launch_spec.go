package gamemodel

type LaunchOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}
type LaunchParameter struct {
	Type              string         `json:"type"`
	Name              string         `json:"name"`
	Description       *string        `json:"description,omitempty"`
	Argument          *string        `json:"argument,omitempty"`
	DefaultValue      *string        `json:"defaultValue,omitempty"`
	EnumValues        []LaunchOption `json:"enumValues"`
	Required          bool           `json:"required"`
	Enabled           bool           `json:"enabled"`
	ArgumentSeparator *string        `json:"argumentSeparator,omitempty"`
	ValueSeparator    *string        `json:"valueSeparator,omitempty"`
	Category          *string        `json:"category,omitempty"`
	FloatPrecision    *int64         `json:"floatPrecision"`
	MinInt            *int64         `json:"minInt"`
	MaxInt            *int64         `json:"maxInt"`
	MinFloat          *float64       `json:"minFloat"`
	MaxFloat          *float64       `json:"maxFloat"`
}
type LaunchSpec struct {
	ExecutablePathRelative string            `json:"executablePathRelative"`
	Params                 []LaunchParameter `json:"params"`
}
