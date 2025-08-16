package provablyfair

import (
	"hash/fnv"
	"reflect"
	"testing"
)

var (
	fixedSeed1 = [32]byte{187, 30, 136, 176, 71, 159, 129, 20, 42, 94, 240, 72, 224, 18, 43, 45, 79, 250, 66, 95, 96, 254, 39, 91, 142, 238, 67, 160, 89, 113, 13, 54}
)

func TestFairnessManager_Dice(t *testing.T) {
	type args struct {
		num    int
		min    int
		max    int
		expand []string
	}
	tests := []struct {
		name string
		m    *FairnessManager
		args args
		want []int
	}{
		{
			name: "1-1 fixed",
			m: &FairnessManager{
				seedOrigin:       fixedSeed1,
				clientSeedOrigin: []string{"fixedSeed1[:]"},
				fnv:              fnv.New64a(),
			},
			args: args{
				num: 5,
				min: 1,
				max: 6,
			},
			want: []int{3, 5, 5, 4, 1},
		},
		{
			name: "1-2 fixed",
			m: &FairnessManager{
				seedOrigin:       fixedSeed1,
				clientSeedOrigin: []string{"fixedSeed1[:]"},
				fnv:              fnv.New64a(),
			},
			args: args{
				num: 3,
				min: 1,
				max: 10,
			},
			want: []int{4, 8, 8},
		},
		{
			name: "1-3 fixed",
			m: &FairnessManager{
				seedOrigin:       fixedSeed1,
				clientSeedOrigin: []string{"fixedSeed1[:]"},
				fnv:              fnv.New64a(),
			},
			args: args{
				num: 4,
				min: 1,
				max: 20,
			},
			want: []int{8, 15, 16, 13},
		}, {
			name: "1-4 fixed",
			m: &FairnessManager{
				seedOrigin:       fixedSeed1,
				clientSeedOrigin: []string{"fixedSeed1[:]"},
				fnv:              fnv.New64a(),
			},
			args: args{
				num: 3,
				min: 1,
				max: 6,
			},
			want: []int{3, 5, 5},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.Dice(tt.args.num, tt.args.min, tt.args.max); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FairnessManager.Dice() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Test_Reproducible 確認同一個fm輸出的 Service base64 seed 再轉換成另外一個fm後可以獲得相同的結果
func Test_Reproducible(t *testing.T) {
	type args struct {
		num    int
		min    int
		max    int
		expand []string
	}
	m1 := NewV1()
	m2, _ := NewV1WithSeedFromBase64(m1.SeedStringBase64())

	tests := []struct {
		name string
		m1   *FairnessManager
		m2   *FairnessManager
		args args
		want []int
	}{
		{
			name: "1-1 fixed",
			m1:   m1,
			m2:   m2,
			args: args{
				num: 5,
				min: 1,
				max: 6,
			},
			want: []int{3, 5, 5, 4, 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got1 := tt.m1.Dice(tt.args.num, tt.args.min, tt.args.max)
			got2 := tt.m2.Dice(tt.args.num, tt.args.min, tt.args.max)

			if !reflect.DeepEqual(got1, got2) {
				t.Errorf("FairnessManager.Dice() = %v, want %v", got1, tt.want)
			}
		})
	}
}

func TestFairnessManager_NewRount(t *testing.T) {
	tests := []struct {
		name string
		m    *FairnessManager
	}{
		{
			name: "1-1 new round",
			m:    NewV1(),
		},
		{
			name: "1-2 new round with custom seed",
			m: func() *FairnessManager {
				m, _ := NewV1WithSeed(fixedSeed1, "customSeed")
				return m
			}(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialSeed := tt.m.SeedString()
			tt.m.NewRount()
			newSeed := tt.m.SeedString()
			if initialSeed == newSeed {
				t.Errorf("FairnessManager.NewRount() did not change the seed, got = %v, want different seed", newSeed)
			}
		})
	}
}
