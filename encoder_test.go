package ical

import (
	"bytes"
	"testing"
)

func TestEncoder(t *testing.T) {
	var buf bytes.Buffer
	if err := NewEncoder(&buf).Encode(exampleCalendar); err != nil {
		t.Fatalf("Encode() = %v", err)
	}
	s := buf.String()

	if s != exampleCalendarStr {
		t.Errorf("Encode() = \n%v\nbut want:\n%v", s, exampleCalendarStr)
	}
}

func TestEncoderParamLineBreak(t *testing.T) {
	for _, v := range []string{"a\r\nATTACH:b", "a\rb", "a\nb"} {
		prop := Prop{Name: PropAttendee, Params: Params{ParamCommonName: {v}}, Value: "mailto:a@example.org"}
		if err := NewEncoder(&bytes.Buffer{}).encodeProp(&prop); err == nil {
			t.Errorf("encodeProp() with param value %q = nil, want an error", v)
		}
	}
}

// A subscription feed has to be able to publish "nothing scheduled". RFC 5545
// 3.4 wants 1*component, so this stays opt-in: the default encoder still
// refuses, which keeps an invite that lost its VEVENT from going out silently.
func TestEncoderEmptyCalendar(t *testing.T) {
	newEmpty := func() *Calendar {
		cal := NewCalendar()
		cal.Props.SetText(PropProductID, "-//test//EN")
		cal.Props.SetText(PropVersion, "2.0")
		return cal
	}

	t.Run("rejected by default", func(t *testing.T) {
		var buf bytes.Buffer
		if err := NewEncoder(&buf).Encode(newEmpty()); err == nil {
			t.Errorf("Encode() = nil, expected an error")
		}
	})

	t.Run("allowed when opted in", func(t *testing.T) {
		var buf bytes.Buffer
		enc := NewEncoder(&buf)
		enc.AllowEmptyCalendar = true
		if err := enc.Encode(newEmpty()); err != nil {
			t.Fatalf("Encode() = %v", err)
		}

		want := toCRLF("BEGIN:VCALENDAR\nPRODID:-//test//EN\nVERSION:2.0\nEND:VCALENDAR\n")
		if got := buf.String(); got != want {
			t.Errorf("Encode() = \n%v\nbut want:\n%v", got, want)
		}
	})

	t.Run("non-empty still encodes", func(t *testing.T) {
		var buf bytes.Buffer
		enc := NewEncoder(&buf)
		enc.AllowEmptyCalendar = true
		if err := enc.Encode(exampleCalendar); err != nil {
			t.Fatalf("Encode() = %v", err)
		}
		if got := buf.String(); got != exampleCalendarStr {
			t.Errorf("Encode() = \n%v\nbut want:\n%v", got, exampleCalendarStr)
		}
	})
}
