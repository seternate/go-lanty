package paths

import (
	"errors"
	"net/url"
)

type GameParams struct {
	Slug string
}

func (p GameParams) Apply(path string) (string, error) {
	if p.Slug == "" {
		return "", errors.New("slug is required")
	}
	return replaceParams(path, "slug", p.Slug), nil
}

type GameLaunchSpecParams struct {
	Slug string
	Mode string
}

func (p GameLaunchSpecParams) Apply(path string) (string, error) {
	if p.Slug == "" || p.Mode == "" {
		return "", errors.New("slug and mode are required")
	}
	path = replaceParams(path, "slug", url.PathEscape(p.Slug))
	return replaceParams(path, "mode", url.PathEscape(p.Mode)), nil
}
