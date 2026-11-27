package logger

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewZap(t *testing.T) {
	tests := []struct {
		name    string
		level   string
		wantErr bool
	}{
		{
			name:    "info level",
			level:   "info",
			wantErr: false,
		},
		{
			name:    "debug level",
			level:   "debug",
			wantErr: false,
		},
		{
			name:    "invalid level",
			level:   "none",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, err := NewZap(SetLevel(tt.level))
			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, l)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, l)
		})
	}
}
