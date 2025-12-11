package timezones

import (
	_ "embed"
	"encoding/json"
)

//go:embed timezone.json
var timezoneJSON []byte

var TimezoneStrings []string

func init() {
	var zones struct {
		Zones []string `json:"zones"`
	}
	err := json.Unmarshal(timezoneJSON, &zones)
	if err != nil {
		panic(err)
	}
	TimezoneStrings = zones.Zones
}
