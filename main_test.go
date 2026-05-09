package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "zero size",
			size: 0,
			want: 0,
		},
		{
			name: "negative size",
			size: -10,
			want: 0,
		},
		{
			name: "positive size",
			size: 10,
			want: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			require.Lenf(t, got, tt.want, "expected %d elements for size %d, got %d", tt.want, tt.size, len(got))

			for _, value := range got {
				require.Positivef(
					t,
					value,
					"expected positive value, got %d",
					value,
				)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "nil slice",
			data: nil,
			want: 0,
		},
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "single element",
			data: []int{7},
			want: 7,
		},
		{
			name: "max at beginning",
			data: []int{9, 1, 2, 3},
			want: 9,
		},
		{
			name: "max in middle",
			data: []int{1, 9, 2, 3},
			want: 9,
		},
		{
			name: "max at end",
			data: []int{1, 2, 3, 9},
			want: 9,
		},
		{
			name: "same values",
			data: []int{5, 5, 5},
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			require.Equal(t, tt.want, got)
		})
	}

}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "nil slice",
			data: nil,
			want: 0,
		},
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "single element",
			data: []int{7},
			want: 7,
		},
		{
			name: "less than chunks",
			data: []int{1, 2, 9, 3},
			want: 9,
		},
		{
			name: "exactly chunks",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8},
			want: 8,
		},
		{
			name: "more than chunks with remainder",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8, 99},
			want: 99,
		},
		{
			name: "max at beginning",
			data: []int{100, 1, 2, 3, 4, 5, 6, 7, 8},
			want: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)

			require.Equal(t, tt.want, got)
		})
	}
}
