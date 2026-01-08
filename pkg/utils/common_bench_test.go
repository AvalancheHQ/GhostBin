package utils

import (
	"testing"
)

func BenchmarkStrToInt(b *testing.B) {
	b.Run("uint8", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var val uint8
			_ = StrToInt("255", &val, 8)
		}
	})

	b.Run("uint64", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var val uint64
			_ = StrToInt("18446744073709551615", &val, 64)
		}
	})
}
