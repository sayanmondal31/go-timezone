package main

import (
	"fmt"
	"gotimezone/timezonemap"
	"time"
)

func main() {
	startTime := time.Now()
	// Get timezone string from lat/long
	timezone := timezonemap.LatLngToTimezoneString(51.46873781483966, -0.4552707335538418)
	// Should print "Timezone: Asia/Shanghai"
	fmt.Printf("Timezone: %s\n", timezone)

	loc, _ := time.LoadLocation(timezone)
	istLoc, _ := time.LoadLocation("Asia/Kolkata")

	now := time.Now().In(loc)
	istNow := time.Now().In(istLoc)

	fmt.Printf("Current time in %s: %s\n", timezone, now.Format("2006-01-02 15:04:05"))
	fmt.Printf("Current time in India Standard Time: %s\n", istNow.Format("2006-01-02 15:04:05"))

	endTime := time.Now()
	fmt.Printf("Execution time: %s\n", endTime.Sub(startTime))
}
