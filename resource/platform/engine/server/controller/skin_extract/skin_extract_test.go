package skin_extract

import (
	"encoding/json"
	"fmt"
	"foundation/general"
	"github.com/shopspring/decimal"
	pb "proto/platform/go"
	"testing"
)

func TestGetMatchedChannels(t *testing.T) {
	type args struct {
		rules          []general.ExtractQuoteRule
		allChannelInfo map[string]*skinExtractPriceInfo
		req            *SkinExtractReq
	}

	// 供應商報價 < 我方價格80%、預計出貨時間 < 72小時
	ruleJson, _ := json.Marshal([]general.QuoteRuleJSON{
		{
			Field:     pb.QuoteRuleField_QUOTE_RULE_FIELD_QUOTE.String(),
			Condition: "<",
			Value:     80, // 意思是供應商價格 > 我方價格 * 80%
		},
		{
			Field:     pb.QuoteRuleField_QUOTE_RULE_FIELD_DELIVERY.String(),
			Condition: "<",
			Value:     72,
		},
	})

	tests := []struct {
		name string
		args args
		want map[string]*skinExtractPriceInfo
	}{
		{
			name: "Success extract skin",
			args: args{
				rules: []general.ExtractQuoteRule{
					{
						Rule: ruleJson,
					},
				},
				allChannelInfo: map[string]*skinExtractPriceInfo{
					"haloSkin": {
						Price:        decimal.NewFromInt(70),
						DeliveryTime: decimal.NewFromInt(36),
					},
				},
				req: &SkinExtractReq{
					MemberSkin: MemberInventorySkin{
						BlindBoxSkin: general.BlindBoxSkin{
							Price: decimal.NewFromInt(100),
						},
					},
				},
			},
			want: map[string]*skinExtractPriceInfo{"haloSkin": {}},
		},
		{
			name: "Failed extract skin because quote price not in threshold",
			args: args{
				rules: []general.ExtractQuoteRule{
					{
						Rule: ruleJson,
					},
				},
				allChannelInfo: map[string]*skinExtractPriceInfo{
					"haloSkin": {
						Price:        decimal.NewFromInt(100),
						DeliveryTime: decimal.NewFromInt(36),
					},
				},
				req: &SkinExtractReq{
					MemberSkin: MemberInventorySkin{
						BlindBoxSkin: general.BlindBoxSkin{
							Price: decimal.NewFromInt(100),
						},
					},
				},
			},
			want: map[string]*skinExtractPriceInfo{},
		},
		{
			name: "Failed extract skin because delivery not in threshold",
			args: args{
				rules: []general.ExtractQuoteRule{
					{
						Rule: ruleJson,
					},
				},
				allChannelInfo: map[string]*skinExtractPriceInfo{
					"haloSkin": {
						Price:        decimal.NewFromInt(70),
						DeliveryTime: decimal.NewFromInt(73),
					},
				},
				req: &SkinExtractReq{
					MemberSkin: MemberInventorySkin{
						BlindBoxSkin: general.BlindBoxSkin{
							Price: decimal.NewFromInt(100),
						},
					},
				},
			},
			want: map[string]*skinExtractPriceInfo{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getMatchedChannels(tt.args.rules, tt.args.allChannelInfo, tt.args.req)
			fmt.Println(got, err)
			if !mapsEqual(got, tt.want) || err != nil {
				t.Errorf("getMatchedChannels() = %v, want %v", got, tt.want)
			}
		})
	}
}

func mapsEqual(m1, m2 map[string]*skinExtractPriceInfo) bool {
	if len(m1) != len(m2) {
		return false
	}

	for key := range m1 {
		if _, ok := m2[key]; !ok {
			return false
		}
	}
	return true
}
