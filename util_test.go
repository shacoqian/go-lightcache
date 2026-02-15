package lightcache

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ==================== convertNumber ====================

func TestConvertNumber_JsonNumber_ToInt(t *testing.T) {
	n := json.Number("42")
	result, ok := convertNumber[int](n)
	assert.True(t, ok)
	assert.Equal(t, 42, result)
}

func TestConvertNumber_JsonNumber_ToInt64(t *testing.T) {
	n := json.Number("9999999999")
	result, ok := convertNumber[int64](n)
	assert.True(t, ok)
	assert.Equal(t, int64(9999999999), result)
}

func TestConvertNumber_JsonNumber_ToUint(t *testing.T) {
	n := json.Number("100")
	result, ok := convertNumber[uint](n)
	assert.True(t, ok)
	assert.Equal(t, uint(100), result)
}

func TestConvertNumber_JsonNumber_ToUint_Negative(t *testing.T) {
	n := json.Number("-1")
	_, ok := convertNumber[uint](n)
	assert.False(t, ok)
}

func TestConvertNumber_JsonNumber_ToFloat64(t *testing.T) {
	n := json.Number("3.14")
	result, ok := convertNumber[float64](n)
	assert.True(t, ok)
	assert.InDelta(t, 3.14, result, 0.001)
}

func TestConvertNumber_JsonNumber_ToFloat32(t *testing.T) {
	n := json.Number("2.5")
	result, ok := convertNumber[float32](n)
	assert.True(t, ok)
	assert.InDelta(t, float32(2.5), result, 0.001)
}

func TestConvertNumber_JsonNumber_InvalidNumber(t *testing.T) {
	n := json.Number("not_a_number")
	_, ok := convertNumber[int](n)
	assert.False(t, ok)
}

func TestConvertNumber_JsonNumber_UnsupportedType(t *testing.T) {
	n := json.Number("42")
	_, ok := convertNumber[string](n)
	assert.False(t, ok)
}

func TestConvertNumber_Float64_ToInt(t *testing.T) {
	result, ok := convertNumber[int](float64(42))
	assert.True(t, ok)
	assert.Equal(t, 42, result)
}

func TestConvertNumber_Float64_ToInt64(t *testing.T) {
	result, ok := convertNumber[int64](float64(100))
	assert.True(t, ok)
	assert.Equal(t, int64(100), result)
}

func TestConvertNumber_Float64_ToUint(t *testing.T) {
	result, ok := convertNumber[uint](float64(50))
	assert.True(t, ok)
	assert.Equal(t, uint(50), result)
}

func TestConvertNumber_Float64_ToUint_Negative(t *testing.T) {
	_, ok := convertNumber[uint](float64(-1))
	assert.False(t, ok)
}

func TestConvertNumber_Float64_ToFloat32(t *testing.T) {
	result, ok := convertNumber[float32](float64(1.5))
	assert.True(t, ok)
	assert.InDelta(t, float32(1.5), result, 0.001)
}

func TestConvertNumber_Float64_ToFloat64(t *testing.T) {
	result, ok := convertNumber[float64](float64(1.5))
	assert.True(t, ok)
	assert.InDelta(t, 1.5, result, 0.001)
}

func TestConvertNumber_UnsupportedInputType(t *testing.T) {
	_, ok := convertNumber[int]("not a number")
	assert.False(t, ok)
}

// ==================== GetAs ====================

func TestGetAs_DirectType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", "hello")
	result, ok := GetAs[string](c, "key")
	assert.True(t, ok)
	assert.Equal(t, "hello", *result)
}

func TestGetAs_IntType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", 42)
	result, ok := GetAs[int](c, "key")
	assert.True(t, ok)
	assert.Equal(t, 42, *result)
}

func TestGetAs_PointerType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	val := "hello"
	c.Set("key", &val)

	result, ok := GetAs[string](c, "key")
	assert.True(t, ok)
	assert.Equal(t, "hello", *result)
}

func TestGetAs_StructType(t *testing.T) {
	type User struct {
		Name string
		Age  int
	}

	c := NewDefault()
	defer c.Close()

	user := User{Name: "Alice", Age: 30}
	c.Set("user", user)

	result, ok := GetAs[User](c, "user")
	assert.True(t, ok)
	assert.Equal(t, user, *result)
}

func TestGetAs_StructPointerType(t *testing.T) {
	type User struct {
		Name string
		Age  int
	}

	c := NewDefault()
	defer c.Close()

	user := &User{Name: "Bob", Age: 25}
	c.Set("user", user)

	result, ok := GetAs[User](c, "user")
	assert.True(t, ok)
	assert.Equal(t, *user, *result)
}

func TestGetAs_JsonNumber(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("num", json.Number("42"))

	result, ok := GetAs[int](c, "num")
	assert.True(t, ok)
	assert.Equal(t, 42, *result)
}

func TestGetAs_Float64ToInt(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("num", float64(42))

	result, ok := GetAs[int](c, "num")
	assert.True(t, ok)
	assert.Equal(t, 42, *result)
}

func TestGetAs_KeyNotFound(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	result, ok := GetAs[string](c, "nonexistent")
	assert.False(t, ok)
	assert.Nil(t, result)
}

func TestGetAs_TypeMismatch(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", "hello")

	result, ok := GetAs[int](c, "key")
	assert.False(t, ok)
	assert.Nil(t, result)
}

// ==================== HGetAs ====================

func TestHGetAs_DirectType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", "value")
	result, ok := HGetAs[string](c, "hash", "field")
	assert.True(t, ok)
	assert.Equal(t, "value", *result)
}

func TestHGetAs_PointerType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	val := "hello"
	c.HSet("hash", "field", &val)

	result, ok := HGetAs[string](c, "hash", "field")
	assert.True(t, ok)
	assert.Equal(t, "hello", *result)
}

func TestHGetAs_JsonNumber(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", json.Number("99"))

	result, ok := HGetAs[int](c, "hash", "field")
	assert.True(t, ok)
	assert.Equal(t, 99, *result)
}

func TestHGetAs_FieldNotFound(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	result, ok := HGetAs[string](c, "hash", "nonexistent")
	assert.False(t, ok)
	assert.Nil(t, result)
}

func TestHGetAs_TypeMismatch(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", "not_a_number")

	result, ok := HGetAs[int](c, "hash", "field")
	assert.False(t, ok)
	assert.Nil(t, result)
}
