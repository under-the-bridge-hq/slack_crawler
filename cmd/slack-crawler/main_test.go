package main

import "testing"

func TestDateToSlackTS(t *testing.T) {
	for _, tc := range []struct {
		flag, date, want string
	}{
		{"since", "1969-12-31", ""},
		{"since", "1970-01-01", ""},
		{"since", "1970-01-02", "86400.000000"},
		{"until", "1970-01-01", "0.000000"},
	} {
		t.Run(tc.flag+"/"+tc.date, func(t *testing.T) {
			got, err := dateToSlackTS(tc.flag, tc.date)
			if err != nil || got != tc.want {
				t.Errorf("got (%q, %v), want (%q, nil)", got, err, tc.want)
			}
		})
	}
	if _, err := dateToSlackTS("since", "invalid"); err == nil {
		t.Error("invalid date accepted")
	}
}
