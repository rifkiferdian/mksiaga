package cctv

import "testing"

func TestValidateDetail(t *testing.T) {
	base := Detail{StoreID: 1, AreaID: 2, Code: "MK5-32", Name: "Existing camera", OperationMode: "24H", ActualStatus: "UNKNOWN"}
	for _, tc := range []struct {
		name   string
		change func(*Detail)
	}{
		{"invalid IP", func(d *Detail) { d.IPAddress = "200.0.5.999" }},
		{"invalid direction", func(d *Detail) { d.Direction = "TENGAH" }},
		{"invalid status", func(d *Detail) { d.ActualStatus = "active" }},
		{"invalid operation", func(d *Detail) { d.OperationMode = "INVALID" }},
		{"custom schedule missing", func(d *Detail) { d.OperationMode = "CUSTOM" }},
		{"business hours missing", func(d *Detail) { d.OperationMode = "BUSINESS_HOURS" }},
		{"channel without server", func(d *Detail) { d.Channel = "1" }},
		{"channel overflow", func(d *Detail) { d.Channel = "65536"; d.ServerID = 3 }},
		{"zero channel", func(d *Detail) { d.Channel = "0"; d.ServerID = 3 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := base
			tc.change(&d)
			if _, err := validateDetail(d); err == nil {
				t.Fatal("invalid detail accepted")
			}
		})
	}
	base.Channel, base.ServerID = "001", 3
	base.IPAddress = "2001:0db8:0000:0000:0000:0000:0000:0001"
	base.OperationMode, base.ScheduleNotes = "CUSTOM", "Senin–Jumat, 08.00–22.00 WIB"
	d, err := validateDetail(base)
	if err != nil || d.IPAddress != "2001:db8::1" || d.Channel != "1" {
		t.Fatalf("valid detail not normalized: %+v %v", d, err)
	}
}
