package sonyflake

import (
	"database/sql/driver"
	"testing"
)

func TestIDScan(t *testing.T) {
	tests := []struct {
		name    string
		src     interface{}
		want    ID
		wantErr bool
	}{
		{
			name:    "nil",
			src:     nil,
			want:    0,
			wantErr: false,
		},
		{
			name:    "int64",
			src:     int64(12345678901234567),
			want:    ID(12345678901234567),
			wantErr: false,
		},
		{
			name:    "uint64",
			src:     uint64(12345678901234567),
			want:    ID(12345678901234567),
			wantErr: false,
		},
		{
			name:    "string",
			src:     "12345678901234567",
			want:    ID(12345678901234567),
			wantErr: false,
		},
		{
			name:    "empty string",
			src:     "",
			want:    0,
			wantErr: false,
		},
		{
			name:    "[]byte",
			src:     []byte("12345678901234567"),
			want:    ID(12345678901234567),
			wantErr: false,
		},
		{
			name:    "empty []byte",
			src:     []byte{},
			want:    0,
			wantErr: false,
		},
		{
			name:    "invalid string",
			src:     "invalid",
			want:    0,
			wantErr: true,
		},
		{
			name:    "invalid []byte",
			src:     []byte("invalid"),
			want:    0,
			wantErr: true,
		},
		{
			name:    "unsupported type",
			src:     float64(123),
			want:    0,
			wantErr: true,
		},
		{
			name:    "negative int64",
			src:     int64(-12345678901234567),
			want:    ID(-12345678901234567),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var id ID
			err := id.Scan(tt.src)
			if (err != nil) != tt.wantErr {
				t.Errorf("ID.Scan() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && id != tt.want {
				t.Errorf("ID.Scan() = %v, want %v", id, tt.want)
			}
		})
	}
}

func TestIDValue(t *testing.T) {
	tests := []struct {
		name    string
		id      ID
		want    driver.Value
		wantErr bool
	}{
		{
			name:    "zero",
			id:      ID(0),
			want:    int64(0),
			wantErr: false,
		},
		{
			name:    "positive",
			id:      ID(12345678901234567),
			want:    int64(12345678901234567),
			wantErr: false,
		},
		{
			name:    "negative",
			id:      ID(-12345678901234567),
			want:    int64(-12345678901234567),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.id.Value()
			if (err != nil) != tt.wantErr {
				t.Errorf("ID.Value() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ID.Value() = %v, want %v", got, tt.want)
			}
		})
	}
}
