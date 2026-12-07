package game

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	domainerr "github.com/seternate/go-lanty/internal/domain/error"
	model "github.com/seternate/go-lanty/pkg/api/models/game"
)

type LaunchSpec = model.LaunchSpec
type LaunchParameter = model.LaunchParameter
type LaunchOption = model.LaunchOption

func ValidateLaunchSpecs(specs map[string]LaunchSpec) error {
	for mode, spec := range specs {
		bad := func(reason string) error { return domainerr.ValidationErr("launchSpecs", "%s: %s", mode, reason) }
		if mode != "play" && mode != "join" && mode != "host" {
			return bad("invalid mode")
		}
		p := strings.ReplaceAll(spec.ExecutablePathRelative, "\\", "/")
		if p == "" || path.IsAbs(p) || path.Clean(p) == ".." || strings.HasPrefix(path.Clean(p), "../") || strings.Contains(p, ":") {
			return bad("executable path must be relative to the installation")
		}
		seen := map[string]bool{}
		for _, param := range spec.Params {
			argument := ""
			if param.Argument != nil {
				argument = *param.Argument
			}
			key := param.Name + "\x00" + argument
			if param.Name == "" || seen[key] {
				return bad("parameter names and arguments must identify a unique parameter")
			}
			seen[key] = true
			if param.Required && !param.Enabled {
				return bad("required parameters must be enabled")
			}
			if param.Type != "flag" && param.Type != "string" && param.Type != "int" && param.Type != "float" && param.Type != "enum" {
				return bad("invalid parameter type")
			}
			if param.MinInt != nil && param.MaxInt != nil && *param.MinInt > *param.MaxInt {
				return bad("integer minimum exceeds maximum")
			}
			if param.MinFloat != nil && param.MaxFloat != nil && *param.MinFloat > *param.MaxFloat {
				return bad("float minimum exceeds maximum")
			}
			if !param.Enabled {
				continue
			}
			switch param.Type {
			case "string":
				if param.DefaultValue == nil || *param.DefaultValue == "" {
					return bad("empty string value")
				}
			case "int":
				v, e := strconv.ParseInt(stringValue(param.DefaultValue), 10, 64)
				if e != nil || (param.MinInt != nil && v < *param.MinInt) || (param.MaxInt != nil && v > *param.MaxInt) {
					return bad("invalid integer value")
				}
			case "float":
				v, e := strconv.ParseFloat(stringValue(param.DefaultValue), 64)
				if e != nil || (param.MinFloat != nil && v < *param.MinFloat) || (param.MaxFloat != nil && v > *param.MaxFloat) {
					return bad("invalid float value")
				}
				if param.FloatPrecision != nil && (*param.FloatPrecision < 0 || *param.FloatPrecision > 100) {
					return bad("invalid float precision")
				}
			case "enum":
				if mode == "join" && param.Name == "Connect" && len(param.EnumValues) == 0 && stringValue(param.DefaultValue) == "" {
					continue
				}
				found := false
				for _, option := range param.EnumValues {
					if option.Value == "" || option.Label == "" {
						return bad("invalid enum option")
					}
					if param.DefaultValue != nil && option.Value == *param.DefaultValue {
						found = true
					}
				}
				if !found {
					return bad(fmt.Sprintf("invalid enum value for %s", param.Name))
				}
			}
		}
	}
	return nil
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
