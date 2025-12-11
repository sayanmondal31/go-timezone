// package main

// import (
// 	"encoding/json"
// 	"fmt"
// 	"log"
// 	"net/http"
// 	"strconv"
// 	"time"

// 	"gopkg.in/photoprism/go-tz.v2/tz"
// )

// // TimeResponse matches ipgeolocation.io response format
// type TimeResponse struct {
// 	Timezone              string `json:"timezone"`
// 	TimezoneOffset        string `json:"timezone_offset"`
// 	TimezoneOffsetWithDst string `json:"timezone_offset_with_dst"`
// 	CurrentTime           string `json:"current_time"`
// 	CurrentTimeUnix       int64  `json:"current_time_unix"`
// 	IsDaylightSaving      bool   `json:"is_daylight_saving"`
// 	Date                  string `json:"date"`
// 	WeekNumber            int    `json:"week_number"`
// 	WeekDay               string `json:"week_day"`
// 	MonthNumber           int    `json:"month_number"`
// 	MonthName             string `json:"month_name"`
// 	Year                  int    `json:"year"`
// 	Hour                  int    `json:"hour"`
// 	Minute                int    `json:"minute"`
// 	Second                int    `json:"second"`
// }

// // ErrorResponse for error cases
// type ErrorResponse struct {
// 	Status  int    `json:"status"`
// 	Message string `json:"message"`
// }

// func getTimezoneByCoords(lat, lng float64) (*TimeResponse, error) {
// 	// Get timezone using go-tz library - works for entire world
// 	zones, err := tz.GetZone(tz.Point{Lat: lat, Lon: lng})
// 	if err != nil || len(zones) == 0 {
// 		return nil, fmt.Errorf("unable to determine timezone for coordinates: %v", err)
// 	}

// 	tzName := zones[0] // Get first timezone (handles overlapping zones)
// 	fmt.Println("tzname:", tzName)
// 	location, err := time.LoadLocation(tzName)
// 	if err != nil {
// 		return nil, fmt.Errorf("invalid timezone: %v", err)
// 	}

// 	now := time.Now().In(location)
// 	unix := time.Now().Unix()

// 	// Get timezone offset
// 	zoneName, offset := now.Zone()
// 	isDST := zoneName != "GMT" && zoneName != "UTC"

// 	_, week := now.ISOWeek()

// 	resp := &TimeResponse{
// 		Timezone:              location.String(),
// 		TimezoneOffset:        formatOffset(offset, false),
// 		TimezoneOffsetWithDst: formatOffset(offset, isDST),
// 		CurrentTime:           now.Format("2006-01-02 15:04:05"),
// 		CurrentTimeUnix:       unix,
// 		IsDaylightSaving:      isDST,
// 		Date:                  now.Format("2006-01-02"),
// 		WeekNumber:            week,
// 		WeekDay:               now.Weekday().String(),
// 		MonthNumber:           int(now.Month()),
// 		MonthName:             now.Month().String(),
// 		Year:                  now.Year(),
// 		Hour:                  now.Hour(),
// 		Minute:                now.Minute(),
// 		Second:                now.Second(),
// 	}

// 	return resp, nil
// }

// // formatOffset converts seconds to UTC±HH:MM format
// func formatOffset(seconds int, isDST bool) string {
// 	hours := seconds / 3600
// 	minutes := (seconds % 3600) / 60

// 	sign := "+"
// 	if hours < 0 {
// 		sign = "-"
// 		hours = -hours
// 	}

// 	return fmt.Sprintf("UTC%s%02d:%02d", sign, hours, minutes)
// }

// // Handler for /api/timezone endpoint
// func timezoneHandler(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")

// 	// Parse latitude and longitude from query parameters
// 	latStr := r.URL.Query().Get("lat")
// 	lngStr := r.URL.Query().Get("lng")

// 	if latStr == "" || lngStr == "" {
// 		w.WriteHeader(http.StatusBadRequest)
// 		json.NewEncoder(w).Encode(ErrorResponse{
// 			Status:  400,
// 			Message: "Missing required parameters: lat and lng",
// 		})
// 		return
// 	}

// 	lat, err := strconv.ParseFloat(latStr, 64)
// 	if err != nil {
// 		w.WriteHeader(http.StatusBadRequest)
// 		json.NewEncoder(w).Encode(ErrorResponse{
// 			Status:  400,
// 			Message: "Invalid latitude format",
// 		})
// 		return
// 	}

// 	lng, err := strconv.ParseFloat(lngStr, 64)
// 	if err != nil {
// 		w.WriteHeader(http.StatusBadRequest)
// 		json.NewEncoder(w).Encode(ErrorResponse{
// 			Status:  400,
// 			Message: "Invalid longitude format",
// 		})
// 		return
// 	}

// 	// Validate coordinates
// 	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
// 		w.WriteHeader(http.StatusBadRequest)
// 		json.NewEncoder(w).Encode(ErrorResponse{
// 			Status:  400,
// 			Message: "Invalid coordinates: latitude must be -90 to 90, longitude must be -180 to 180",
// 		})
// 		return
// 	}

// 	resp, err := getTimezoneByCoords(lat, lng)
// 	if err != nil {
// 		w.WriteHeader(http.StatusInternalServerError)
// 		json.NewEncoder(w).Encode(ErrorResponse{
// 			Status:  500,
// 			Message: err.Error(),
// 		})
// 		return
// 	}

// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(resp)
// }

// // Handler for /api/timezone/tz endpoint (by timezone name)
// func timezoneByNameHandler(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")

// 	tzName := r.URL.Query().Get("tz")
// 	if tzName == "" {
// 		w.WriteHeader(http.StatusBadRequest)
// 		json.NewEncoder(w).Encode(ErrorResponse{
// 			Status:  400,
// 			Message: "Missing required parameter: tz",
// 		})
// 		return
// 	}

// 	location, err := time.LoadLocation(tzName)
// 	if err != nil {
// 		w.WriteHeader(http.StatusBadRequest)
// 		json.NewEncoder(w).Encode(ErrorResponse{
// 			Status:  400,
// 			Message: fmt.Sprintf("Invalid timezone: %s", tzName),
// 		})
// 		return
// 	}

// 	now := time.Now().In(location)
// 	unix := time.Now().Unix()

// 	zoneName, offset := now.Zone()
// 	isDST := zoneName != "GMT" && zoneName != "UTC"

// 	_, week := now.ISOWeek()

// 	resp := &TimeResponse{
// 		Timezone:              location.String(),
// 		TimezoneOffset:        formatOffset(offset, false),
// 		TimezoneOffsetWithDst: formatOffset(offset, isDST),
// 		CurrentTime:           now.Format("2006-01-02 15:04:05"),
// 		CurrentTimeUnix:       unix,
// 		IsDaylightSaving:      isDST,
// 		Date:                  now.Format("2006-01-02"),
// 		WeekNumber:            week,
// 		WeekDay:               now.Weekday().String(),
// 		MonthNumber:           int(now.Month()),
// 		MonthName:             now.Month().String(),
// 		Year:                  now.Year(),
// 		Hour:                  now.Hour(),
// 		Minute:                now.Minute(),
// 		Second:                now.Second(),
// 	}

// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(resp)
// }

// // Health check endpoint
// func healthHandler(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
// }

// func main() {
// 	http.HandleFunc("/api/timezone", timezoneHandler)
// 	http.HandleFunc("/api/timezone/tz", timezoneByNameHandler)
// 	http.HandleFunc("/health", healthHandler)

// 	fmt.Println("Server starting on http://localhost:8080")
// 	fmt.Println("Example requests:")
// 	fmt.Println("  http://localhost:8080/api/timezone?lat=28.6139&lng=77.2090 (Delhi, India)")
// 	fmt.Println("  http://localhost:8080/api/timezone?lat=51.5074&lng=-0.1278 (London, UK)")
// 	fmt.Println("  http://localhost:8080/api/timezone?lat=40.7128&lng=-74.0060 (New York, USA)")
// 	fmt.Println("  http://localhost:8080/api/timezone/tz?tz=Asia/Kolkata")
// 	fmt.Println("")
// 	fmt.Println("Installation:")
// 	fmt.Println("  go get gopkg.in/photoprism/go-tz.v2")

// 	log.Fatal(http.ListenAndServe(":8080", nil))
// }
