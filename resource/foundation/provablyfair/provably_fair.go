package provablyfair

import (
	"crypto/hmac"
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"hash"
	"hash/fnv"
	"math/rand/v2"
)

// 注意預設加鹽不要亂改
const saltV1 = "xxpmioqf41gwe42#$"

type FairnessManager struct {
	seedOrigin       [32]byte
	clientSeedOrigin []string
	clientHash       []byte

	fnv hash.Hash64
	// hmac hash.Hash
	salt string
}

func NewV1() *FairnessManager {
	return NewV1ClientSeed()
}
func NewSeed() []byte {
	seed := make([]byte, 32)
	crand.Read(seed)
	return seed
}

func NewSeedBase64() string {
	return base64.StdEncoding.EncodeToString(NewSeed())
}

func NewSeedBase64Len6() string {
	return base64.StdEncoding.EncodeToString(NewSeed()[:6])
}

func NewV1ClientSeed(clientSeed ...string) *FairnessManager {
	m, _ := NewV1WithSeed(sha256.Sum256(NewSeed()), clientSeed...)
	return m
}

func NewV1WithSeedFromBase64(serverSeedBase64 string, clientSeeds ...string) (*FairnessManager, error) {
	serverSeed, err := base64.StdEncoding.DecodeString(serverSeedBase64)
	if err != nil {
		return nil, err
	}
	if len(serverSeed) != 32 {
		return nil, errors.New("serverSeedBase64 length must be 32")
	}
	var serverSeedByte [32]byte
	copy(serverSeedByte[:], serverSeed)
	return NewV1WithSeed(serverSeedByte, clientSeeds...)
}

func NewV1WithSeed(serverSeed [32]byte, clientSeeds ...string) (*FairnessManager, error) {
	m := &FairnessManager{
		seedOrigin:       serverSeed,
		clientSeedOrigin: []string{},
		clientHash:       []byte{},
		fnv:              fnv.New64a(),
		salt:             saltV1,
	}

	m.fnv.Write(m.seedOrigin[:])
	m.fnv.Write([]byte(m.salt))

	for _, v := range clientSeeds {
		m.JoinSeeds(v)
	}

	return m, nil
}

// NewRount
func (m *FairnessManager) NewRount() *FairnessManager {
	seed := make([]byte, 32)
	crand.Read(seed)
	m.seedOrigin = sha256.Sum256(seed)
	m.clientSeedOrigin = []string{}
	m.clientHash = []byte{}
	m.fnv.Reset()

	m.fnv.Write(m.seedOrigin[:])
	m.fnv.Write([]byte(m.salt))

	return m
}

func (m *FairnessManager) SeedString() string {
	return string(m.seedOrigin[:])
}

func (m *FairnessManager) SeedStringBase64() string {
	return base64.StdEncoding.EncodeToString(m.seedOrigin[:])
}
func (m *FairnessManager) ClientOriginSeeds() []string {
	return m.clientSeedOrigin
}
func (m *FairnessManager) ClientSeedStringBase64() string {
	return base64.StdEncoding.EncodeToString(m.clientHash)
}

func (m *FairnessManager) JoinSeeds(seed string) *FairnessManager {
	m.clientSeedOrigin = append(m.clientSeedOrigin, seed)

	h := hmac.New(sha256.New, m.clientHash)
	h.Write([]byte(seed))

	m.clientHash = h.Sum(nil)
	return m
}

func (m *FairnessManager) Uint64() uint64 {
	m.fnv.Write(m.seedOrigin[:])
	m.fnv.Write(m.clientHash)
	return m.fnv.Sum64()

}

// Dice 生成一個指定範圍內的隨機整數切片。
// 它使用 FairnessManager 的隨機種子來確保公平性。
// 調用此方法會改變 seed。
//
// 參數:
//   - num: 要生成的隨機整數的數量。
//   - min: 隨機整數的最小值（包含）。
//   - max: 隨機整數的最大值（包含）。
//
// 返回值:
//
//	包含生成的隨機數的整數切片。
func (m *FairnessManager) Dice(num, min, max int) []int {
	r := rand.New(m)

	results := make([]int, num)
	for i := range results {
		m.JoinSeeds("xxxsssxxx") //TODO 優化
		results[i] = r.IntN(max-min+1) + min
	}
	return results
}
func (m *FairnessManager) DiceOne(min, max int) int {
	return m.Dice(1, min, max)[0]
}

func (m *FairnessManager) SeedExp() [32]byte {
	return m.seedOrigin
}
func (m *FairnessManager) ClientSeedExp() []byte {
	return m.clientHash
}
