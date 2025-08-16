package foundation

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"reflect"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/gin-gonic/gin"
	"github.com/mssola/useragent"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/datatypes"
)

func GetEnvInt(key string) int {
	env := GetEnv(key)
	res, err := strconv.Atoi(env)
	if err != nil {
		Panic("getenvInt", "Failed to convert env to int", key, env)
	}
	return res

}
func GetEnv(key string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	Panic("getenv", "Failed to get env", key)
	return ""
}

func Stringu(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}
func Bytesu(s string) []byte {
	return *(*[]byte)(unsafe.Pointer(&s))
}

func BPassword(password string) string {
	bPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bPassword)
}

func JsonString(data any) string {
	b, _ := json.Marshal(data)
	return Stringu(b)
}
func JsonGormString(data any) datatypes.JSON {
	b, _ := json.Marshal(data)
	return datatypes.JSON(b)
}

func UniqueBy[T any, K comparable](items []T, keyFunc func(T) K) []K {
	uniqueKeys := make(map[K]struct{})
	var result []K

	for _, item := range items {
		key := keyFunc(item)
		if _, ok := uniqueKeys[key]; !ok {
			uniqueKeys[key] = struct{}{}
			result = append(result, key)
		}
	}
	return result
}

func IsMoreThanXMonth(start, end time.Time, month int) bool {
	return start.AddDate(0, month, 0).After(end)
}

func ConvertSlice[T, E any](t []T, te func(T) E) []E {
	res := make([]E, len(t))
	for k := range t {
		res[k] = te(t[k])

	}
	return res
}

func SumValues(m map[string]int) int {
	total := 0
	for _, v := range m {
		total += v
	}
	return total
}

func CmdBytes[T ~int32](cmd T) []byte {
	return []byte{
		byte(cmd),
		byte(cmd >> 8),
		byte(cmd >> 16),
		byte(cmd >> 24),
	}
}

func MakeRepeat[T any](t T, n int) []T {
	r := make([]T, 0, n)
	for range n {
		r = append(r, t)
	}
	return r
}

func CmdGen[T ~int32](b []byte) T {
	return T(
		int32(b[0]) |
			int32(b[1])<<8 |
			int32(b[2])<<16 |
			int32(b[3])<<24)
}

// GenerateOrderID 生成訂單號 ORD202504091122xxxxxx
func GenerateOrderID() string {
	now := time.Now()
	timestamp := now.Format("20060102150405")
	randomPart := rand.Intn(900000) + 100000
	return fmt.Sprintf("ORD%s%d", timestamp, randomPart)
}

// CheckMissingFields 會回傳缺少的欄位名稱（零值）
func CheckMissingFields(v any, fields ...string) []string {
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	var missing []string
	for _, field := range fields {
		f := val.FieldByName(field)
		if !f.IsValid() {
			missing = append(missing, field+"(not found)")
		}
		if isZero(f) {
			missing = append(missing, field)
		}
	}

	return missing
}

func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Slice, reflect.Map, reflect.Array:
		return v.Len() == 0
	default:
		return reflect.DeepEqual(v.Interface(), reflect.Zero(v.Type()).Interface())
	}
}

// GetBrowserDeviceInfo 取得用戶的browser、device
func GetBrowserDeviceInfo(c *gin.Context) (browser string, device string) {
	uaString := c.GetHeader("User-Agent")
	ua := useragent.New(uaString)

	name, version := ua.Browser()
	browser = name + " " + version

	if ua.Mobile() {
		device = "Mobile"
	} else {
		device = "Desktop"
	}

	return
}

func ConvertToStringSlice(v interface{}) ([]string, error) {
	switch vv := v.(type) {
	case []interface{}:
		var res []string
		for _, item := range vv {
			str, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("element %v is not a string", item)
			}
			res = append(res, str)
		}
		return res, nil
	case string:
		return []string{vv}, nil
	case float64:
		return []string{fmt.Sprint(vv)}, nil
	default:
		return nil, fmt.Errorf("unexpected type: %T", vv)
	}
}

func GlobalRecover() {
	if err := recover(); err != nil {
		BotLogger.Error(fmt.Sprintf("%v", err))
	}
}

func GoSafe(fn func()) {
	go func() {
		defer GlobalRecover()
		fn()
	}()
}

func RecoveryWithTG() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				Error(fmt.Sprintf("%v\n%s", err, stack))

				lines := strings.Split(string(stack), "\n")
				shortStack := strings.Join(lines[:6], "\n") // 只取前 6 行

				BotLogger.Error(fmt.Sprintf("Gin handler panic: %v\n\n%s", err, shortStack))
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
