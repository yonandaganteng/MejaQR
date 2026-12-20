package service

import (
	"testing"
	"time"

	"github.com/mejaqr/backend/pkg/model"
)

func TestComputeOpenStatus(t *testing.T) {
	loc := time.FixedZone("WIB", 7*3600)
	base := func(open, close string, closed, forceClosed bool) model.CafeProfile {
		day := model.DayOperatingHours{Open: open, Close: close, Closed: closed}
		return model.CafeProfile{
			Timezone:      "Asia/Jakarta",
			IsForceClosed: forceClosed,
			OperatingHours: model.OperatingHours{
				Mon: day, Tue: day, Wed: day, Thu: day, Fri: day, Sat: day, Sun: day,
			},
		}
	}

	noon := time.Date(2026, 12, 21, 12, 0, 0, 0, loc)
	late := time.Date(2026, 12, 21, 23, 30, 0, 0, loc)
	afterMidnight := time.Date(2026, 12, 22, 1, 0, 0, 0, loc)

	if st := ComputeOpenStatus(base("08:00", "22:00", false, false), noon); !st.IsOpen {
		t.Fatal("expected daytime open")
	}
	if st := ComputeOpenStatus(base("08:00", "22:00", false, false), late); st.IsOpen {
		t.Fatal("expected daytime closed at 23:30")
	}
	if st := ComputeOpenStatus(base("18:00", "02:00", false, false), afterMidnight); !st.IsOpen {
		t.Fatal("expected overnight schedule open at 01:00")
	}
	if st := ComputeOpenStatus(base("00:00", "00:00", false, false), noon); !st.IsOpen || st.TodayHours != "24 Jam" {
		t.Fatalf("expected 24h open, got %+v", st)
	}
	if st := ComputeOpenStatus(base("00:00", "00:00", false, true), noon); st.IsOpen {
		t.Fatal("expected force closed to override 24h")
	}
	if st := ComputeOpenStatus(base("99:99", "22:00", false, false), noon); st.IsOpen {
		t.Fatal("expected invalid time to evaluate closed")
	}
}
