package utils

import (
	"testing"
)

func BenchmarkHexStr(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = HexStr(123456789)
	}
}

func BenchmarkParseSizeToBytes(b *testing.B) {
	testCases := []string{
		"1KB",
		"10MB",
		"100GB",
		"512Kb",
	}

	for _, tc := range testCases {
		b.Run(tc, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = ParseSizeToBytes(tc)
			}
		})
	}
}
