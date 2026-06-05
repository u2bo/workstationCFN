package main

import "testing"

func TestDisplayControlPlaneURL(t *testing.T) {
	testCases := []struct {
		name string
		addr string
		want string
	}{
		{
			name: "default port binding",
			addr: ":63382",
			want: "http://localhost:63382",
		},
		{
			name: "all interfaces binding reports localhost",
			addr: "0.0.0.0:63383",
			want: "http://localhost:63383",
		},
		{
			name: "loopback binding preserved",
			addr: "127.0.0.1:63384",
			want: "http://127.0.0.1:63384",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := displayControlPlaneURL(tc.addr); got != tc.want {
				t.Fatalf("displayControlPlaneURL(%q) = %q, want %q", tc.addr, got, tc.want)
			}
		})
	}
}
