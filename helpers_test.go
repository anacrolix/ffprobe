package ffprobe

import (
	"encoding/json"
	"testing"
)

func TestAnyAsInt64(t *testing.T) {
	for _, tc := range []struct {
		in      any
		want    int64
		wantErr bool
	}{
		{int64(3), 3, false},
		{json.Number("3"), 3, false}, // as Info has it, decoded with UseNumber
		{float64(3), 3, false},       // as decoded without UseNumber
		{float64(3.5), 0, true},
	} {
		got, err := AnyAsInt64(tc.in)
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("AnyAsInt64(%#v) = %v, %v; want %v, error %v", tc.in, got, err, tc.want, tc.wantErr)
		}
	}
}
