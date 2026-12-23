package netx

import "testing"

func TestNormalizeAddrRemovesInvisibleClipboardCharacters(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want string
	}{
		{
			name: "bare IP with zero-width characters and BOM",
			addr: "\uFEFF26.210\u200B.106.81\uFEFF",
			want: "26.210.106.81:7777",
		},
		{
			name: "IP and port with Unicode whitespace",
			addr: "\u00A026.210.106.81\u00A0:\u00A07777\u00A0",
			want: "26.210.106.81:7777",
		},
		{
			name: "scheme with BOM and zero-width space",
			addr: "\uFEFFtcp://26.210.106.81\u200B:7777",
			want: "26.210.106.81:7777",
		},
		{
			name: "host and port separated by comma",
			addr: "26.210.106.81,7777",
			want: "26.210.106.81:7777",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeAddr(tt.addr, "7777")
			if err != nil {
				t.Fatalf("NormalizeAddr() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("NormalizeAddr() = %q, want %q", got, tt.want)
			}
		})
	}
}
