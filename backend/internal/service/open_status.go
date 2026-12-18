package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mejaqr/backend/internal/model"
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

	openMin := parseHHMM(sched.Open)
	closeMin := parseHHMM(sched.Close)
	curMin := localNow.Hour()*60 + localNow.Minute()

	var isOpen bool
	if closeMin >= openMin {
		isOpen = curMin >= openMin && curMin < closeMin
	} else {
		isOpen = curMin >= openMin || curMin < closeMin
	}

	return OpenStatus{IsOpen: isOpen, TodayHours: todayHours}
}

func parseHHMM(val string) int {
	parts := strings.Split(strings.TrimSpace(val), ":")
	if len(parts) != 2 {
		return 0
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0
	}
	return h*60 + m
}
