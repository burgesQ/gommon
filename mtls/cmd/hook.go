package cmd

import (
	"reflect"

	"github.com/burgesQ/gommon/mtls"
	"github.com/mitchellh/mapstructure"
)

// StringToLevelHookFunc returns a mapstructure hook that decodes non-empty
// strings into mtls.Level values using Level.Set.
func StringToLevelHookFunc() mapstructure.DecodeHookFunc {
	return stringToLevelHookFunc
}

func stringToLevelHookFunc(f, t reflect.Type, data interface{}) (interface{}, error) {
	if f.Name() != "string" || t.Name() != "Level" {
		return data, nil
	}

	raw, ok := data.(string)
	if raw == "" || !ok {
		return data, nil
	} else if t != reflect.TypeOf(mtls.NoClientCert) {
		return data, nil
	}

	var lvl mtls.Level
	e := lvl.Set(raw)

	return lvl, e
}
