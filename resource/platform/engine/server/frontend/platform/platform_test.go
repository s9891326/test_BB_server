package platform

import (
	"testing"

	"github.com/shopspring/decimal"
)

func Test_urlRegexMatch(t *testing.T) {
	type args struct {
		url []byte
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Valid HTTP",
			args: args{url: []byte("http://example.com")},
			want: true,
		},
		{
			name: "Valid HTTPS",
			args: args{url: []byte("https://example.com")},
			want: true,
		},
		{
			name: "Missing Protocol",
			args: args{url: []byte("://example.com")},
			want: false,
		},
		{
			name: "Invalid Format",
			args: args{url: []byte("http:/example")},
			want: false,
		},
		{
			name: "Empty String",
			args: args{url: []byte("")},
			want: false,
		},
		{
			name: "Invalid URL with Space",
			args: args{url: []byte("http://example .com")},
			want: false,
		},
		{
			name: "Valid URL with Port",
			args: args{url: []byte("http://example.com:8080")},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := urlRegexMatch(tt.args.url); got != tt.want {
				t.Errorf("urlRegexMatch() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_upgradeProbabilityExport(t *testing.T) {
	type args struct {
		amount      decimal.Decimal
		targetValue decimal.Decimal
	}
	tests := []struct {
		name string
		args args
		want decimal.Decimal
	}{
		{
			name: "test 0",
			args: args{
				amount:      decimal.NewFromFloat(40),
				targetValue: decimal.NewFromFloat(60),
			},
			want: decimal.NewFromFloat(0.5787),
		},
		{
			name: "test 1",
			args: args{
				amount:      decimal.NewFromFloat(200000),
				targetValue: decimal.NewFromFloat(200000),
			},
			want: decimal.NewFromFloat(0.8),
		}, {
			name: "test 2",
			args: args{
				amount:      decimal.NewFromFloat(100000),
				targetValue: decimal.NewFromFloat(200000),
			},
			want: decimal.NewFromFloat(0.4599),
		}, {
			name: "test 3",
			args: args{
				amount:      decimal.NewFromFloat(400000),
				targetValue: decimal.NewFromFloat(200000),
			},
			want: decimal.NewFromFloat(0.8),
		}, {
			name: "test 4",
			args: args{
				amount:      decimal.NewFromFloat(1),
				targetValue: decimal.NewFromFloat(2000),
			},
			want: decimal.NewFromFloat(0.0028),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := upgradeProbabilityExport(tt.args.amount, tt.args.targetValue); !got.Equal(tt.want) {
				t.Errorf("upgradeProbabilityExport(x) = %v, want %v", got, tt.want)
			} else {
				t.Logf("upgradeProbabilityExport(o) = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_upgradeProbabilityCheck(t *testing.T) {
	type args struct {
		prob decimal.Decimal
	}
	tests := []struct {
		name                                        string
		args                                        args
		rngCount                                    int64
		wantSuccessGreaterThan, wantSuccessLessThan int64
	}{
		{
			name: "test_1",
			args: args{
				prob: decimal.NewFromFloat(0.001),
			},
			rngCount:               1000000,
			wantSuccessGreaterThan: 900,
			wantSuccessLessThan:    1100,
		}, {
			name: "test_2",
			args: args{
				prob: decimal.NewFromFloat(0.01),
			},
			rngCount:               1000000,
			wantSuccessGreaterThan: 9000,
			wantSuccessLessThan:    11000,
		}, {
			name: "test_2",
			args: args{
				prob: decimal.NewFromFloat(0.5),
			},
			rngCount:               1000000,
			wantSuccessGreaterThan: 470000,
			wantSuccessLessThan:    530000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkMap := map[bool]int64{}
			for range tt.rngCount {
				s, _, _ := upgradeProbabilityCheck(tt.args.prob)
				checkMap[s]++
			}
			if checkMap[true] > tt.wantSuccessLessThan || checkMap[true] < tt.wantSuccessGreaterThan {
				t.Errorf("upgradeProbabilityCheck() = %v, want %v", tt.name, checkMap)
			}
		})
	}
}

func Test_wordNumberMatch(t *testing.T) {
	type args struct {
		word []byte
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Numbers only",
			args: args{word: []byte("12345")},
			want: true,
		},
		{
			name: "Mixed letters and numbers",
			args: args{word: []byte("abc123")},
			want: true,
		},
		{
			name: "Mixed letters and numbers",
			args: args{word: []byte("abA123")},
			want: true,
		}, {
			name: "hun error",
			args: args{word: []byte("又沒出貨好難受阿")},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := clientSeedMatch(tt.args.word); got != tt.want {
				t.Errorf("wordNumberMatch() = %v, want %v", got, tt.want)
			}
		})
	}
}
