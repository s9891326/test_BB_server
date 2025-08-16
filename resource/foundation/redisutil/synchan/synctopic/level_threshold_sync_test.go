package synctopic

import (
	"testing"

	"github.com/shopspring/decimal"
)

func Test_levelCache_CheckOverFlow(t *testing.T) {
	levelCacheInit() // 之後改從DB管理的時候 記得要先初始DB才能正常跑測試

	type args struct {
		level    int32
		totalExp decimal.Decimal
	}
	tests := []struct {
		name             string
		args             args
		wantExpOverflow  int64
		wantLevelExpNext int64
	}{
		// TODO: Add test cases.
		{
			name:             "Test_levelCache_CheckOverFlow_1",
			args:             args{level: 1, totalExp: decimal.NewFromInt(0)},
			wantExpOverflow:  0,
			wantLevelExpNext: LevleThresholdCache.levelMap[1].LevelExpTotal.IntPart(),
		}, {
			name:             "Test_levelCache_CheckOverFlow_2",
			args:             args{level: 2, totalExp: LevleThresholdCache.levelMap[1].LevelExpTotal},
			wantExpOverflow:  0,
			wantLevelExpNext: LevleThresholdCache.levelMap[2].LevelExpThreshold.IntPart(),
		}, {
			name:             "Test_levelCache_CheckOverFlow_3",
			args:             args{level: 2, totalExp: LevleThresholdCache.levelMap[1].LevelExpTotal.Add(decimal.NewFromInt(10))},
			wantExpOverflow:  10,
			wantLevelExpNext: LevleThresholdCache.levelMap[2].LevelExpTotal.Sub(LevleThresholdCache.levelMap[1].LevelExpTotal.Add(decimal.NewFromInt(10))).IntPart(),
		}, {
			name:             "Test_levelCache_CheckOverFlow_4",
			args:             args{level: 20, totalExp: LevleThresholdCache.levelMap[19].LevelExpTotal.Add(decimal.NewFromInt(10))},
			wantExpOverflow:  10,
			wantLevelExpNext: LevleThresholdCache.levelMap[20].LevelExpTotal.Sub(LevleThresholdCache.levelMap[19].LevelExpTotal.Add(decimal.NewFromInt(10))).IntPart(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotExpOverflow, gotLevelExpNext := LevleThresholdCache.CheckOverFlow(tt.args.level, tt.args.totalExp)
			if gotExpOverflow != tt.wantExpOverflow {
				t.Errorf("levelCache.CheckOverFlow() gotExpOverflow = %v, want %v", gotExpOverflow, tt.wantExpOverflow)
			}
			if gotLevelExpNext != tt.wantLevelExpNext {
				t.Errorf("levelCache.CheckOverFlow() gotLevelExpNext = %v, want %v", gotLevelExpNext, tt.wantLevelExpNext)
			}
		})
	}
}

func Test_levelCache_Check(t *testing.T) {
	levelCacheInit() // 之後改從DB管理的時候 記得要先初始DB才能正常跑測試

	type args struct {
		level    int32
		totalExp decimal.Decimal
	}
	tests := []struct {
		name             string
		args             args
		wantLevel        int32
		wantExpOverflow  int64
		wantLevelExpNext int64
	}{
		// TODO: Add test cases.
		{
			name:             "Test_levelCache_Check_1",
			args:             args{level: 1, totalExp: decimal.NewFromInt(0)},
			wantLevel:        1,
			wantExpOverflow:  0,
			wantLevelExpNext: LevleThresholdCache.levelMap[1].LevelExpTotal.IntPart(),
		}, {
			name:             "Test_levelCache_Check_2",
			args:             args{level: 2, totalExp: LevleThresholdCache.levelMap[1].LevelExpTotal},
			wantLevel:        2,
			wantExpOverflow:  0,
			wantLevelExpNext: LevleThresholdCache.levelMap[2].LevelExpThreshold.IntPart(),
		}, {
			name:             "Test_levelCache_Check_3",
			args:             args{level: 2, totalExp: LevleThresholdCache.levelMap[1].LevelExpTotal.Add(decimal.NewFromInt(10))},
			wantLevel:        2,
			wantExpOverflow:  10,
			wantLevelExpNext: LevleThresholdCache.levelMap[2].LevelExpTotal.Sub(LevleThresholdCache.levelMap[1].LevelExpTotal.Add(decimal.NewFromInt(10))).IntPart(),
		}, {
			name:             "Test_levelCache_Check_4",
			args:             args{level: 20, totalExp: LevleThresholdCache.levelMap[19].LevelExpTotal.Add(decimal.NewFromInt(10))},
			wantLevel:        20,
			wantExpOverflow:  10,
			wantLevelExpNext: LevleThresholdCache.levelMap[20].LevelExpTotal.Sub(LevleThresholdCache.levelMap[19].LevelExpTotal.Add(decimal.NewFromInt(10))).IntPart(),
		}, {
			name:             "Test_exp_overflow_levelCache_Check_1",
			args:             args{level: 1, totalExp: LevleThresholdCache.levelMap[19].LevelExpTotal.Add(decimal.NewFromInt(10))},
			wantLevel:        20,
			wantExpOverflow:  10,
			wantLevelExpNext: LevleThresholdCache.levelMap[20].LevelExpTotal.Sub(LevleThresholdCache.levelMap[19].LevelExpTotal.Add(decimal.NewFromInt(10))).IntPart(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotLevel, gotExpOverflow, gotLevelExpNext := LevleThresholdCache.Check(tt.args.level, tt.args.totalExp)
			if gotLevel != tt.wantLevel {
				t.Errorf("levelCache.Check() gotLevel = %v, want %v", gotLevel, tt.wantLevel)
			}
			if gotExpOverflow != tt.wantExpOverflow {
				t.Errorf("levelCache.Check() gotExpOverflow = %v, want %v", gotExpOverflow, tt.wantExpOverflow)
			}
			if gotLevelExpNext != tt.wantLevelExpNext {
				t.Errorf("levelCache.Check() gotLevelExpNext = %v, want %v", gotLevelExpNext, tt.wantLevelExpNext)
			}
		})
	}
}
