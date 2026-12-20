package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mejaqr/backend/pkg/model"
)

type OpenStatus struct {
	IsOpen     bool
	TodayHours string
}

func ComputeOpenStatus(cafe model.CafeProfile, now time.Time) OpenStatus {
	loc, err := time.LoadLocation(cafe.Timezone)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	localNow := now.In(loc)

	var sched model.DayOperatingHours
	switch localNow.Weekday() {
	case time.Monday:
		sched = cafe.OperatingHours.Mon
	case time.Tuesday:
		sched = cafe.OperatingHours.Tue
	case time.Wednesday:
		sched = cafe.OperatingHours.Wed
	case time.Thursday:
		sched = cafe.OperatingHours.Thu
	case time.Friday:
		sched = cafe.OperatingHours.Fri
	case time.Saturday:
		sched = cafe.OperatingHours.Sat
	case time.Sunday:
		sched = cafe.OperatingHours.Sun
	}

	todayHours := "Libur"
	if !sched.Closed {
		todayHours = fmt.Sprintf("%s - %s", sched.Open, sched.Close)
	}

	if cafe.IsForceClosed || sched.Closed {
		return OpenStatus{IsOpen: false, TodayHours: todayHours}
	}

	openMin, okOpen := parseHHMM(sched.Open)
	closeMin, okClose := parseHHMM(sched.Close)
	if !okOpen || !okClose {
		return OpenStatus{IsOpen: false, TodayHours: todayHours}
	}

	if openMin == closeMin {
		return OpenStatus{IsOpen: true, TodayHours: "24 Jam"}
	}

	curMin := localNow.Hour()*60 + localNow.Minute()

	var isOpen bool
	if closeMin > openMin {
		isOpen = curMin >= openMin && curMin < closeMin
	} else {
		isOpen = curMin >= openMin || curMin < closeMin
	}

	return OpenStatus{IsOpen: isOpen, TodayHours: todayHours}
}

func parseHHMM(val string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(val), ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}
