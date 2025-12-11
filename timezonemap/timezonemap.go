/** Timezone Mapper
Converts from GPS coordinate latitude/longitude to timezone string.
Translated to golang from https://github.com/drtimcooper/LatLongToTimezone by Mengtian Wen.
The original version is written in java by Tim Cooper.
This code is available under the MIT licence:  https://opensource.org/licenses/MIT  */

package timezonemap

import (
	"gotimezone/timezonemap/timezones"
	"gotimezone/timezonemap/tzfind"
)

// LatLngToTimezoneString converts from GPS coordinate latitude/longitude
// to timezone string, for example: "Asia/Shanghai".
// Invalid or unknown timezone will fall back to empty string "".
// In that case, if you get location by time.LoadLocation(timezone),
// an UTC location will be returned.
func LatLngToTimezoneString(lat, lng float64) string {
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return timezones.TimezoneStrings[0]
	}
	tzId := timezones.TimezoneStrings[tzfind.GetTzInt(lat, lng)]
	return tzId
}
