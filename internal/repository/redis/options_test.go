package redis

import (
	"testing"
	"time"
)

func TestOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opt  Option
		want Options
	}{
		{
			name: "address",
			opt:  WithAddr("localhost", "6380"),
			want: Options{addr: "localhost:6380"},
		},
		{
			name: "password",
			opt:  WithPassword("secret"),
			want: Options{password: "secret"},
		},
		{
			name: "db",
			opt:  WithDB(5),
			want: Options{db: 5},
		},
		{
			name: "dial timeout",
			opt:  WithDialTimeout(time.Second),
			want: Options{dialTimeout: time.Second},
		},
		{
			name: "read timeout",
			opt:  WithReadTimeout(2 * time.Second),
			want: Options{readTimeout: 2 * time.Second},
		},
		{
			name: "write timeout",
			opt:  WithWriteTimeout(3 * time.Second),
			want: Options{writeTimeout: 3 * time.Second},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var options Options

			tt.opt(&options)

			if options != tt.want {
				t.Errorf("options = %+v, want %+v", options, tt.want)
			}
		})
	}
}
