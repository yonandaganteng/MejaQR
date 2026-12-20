package server

import "testing"

func TestIsOriginAllowed(t *testing.T) {
	allowed := []string{
		"https://meja-qr.vercel.app",
		"https://meja-qr-*.vercel.app",
		"https://*.vercel.app",
		"*",
		"http://localhost:5173",
	}

	cases := []struct {
		origin string
		want   bool
	}{
		{"https://meja-qr.vercel.app", true},
		{"https://meja-qr.vercel.app/", true},
		{"https://meja-qr-preview123.vercel.app", true},
		{"http://localhost:5173", true},
		{"https://evil-attacker.vercel.app", false},
		{"https://evil.example.com", false},
		{"", false},
	}

	for _, tc := range cases {
		if got := isOriginAllowed(tc.origin, allowed); got != tc.want {
			t.Fatalf("isOriginAllowed(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}
}
