package lightcache

import (
	"encoding/json"
	"go-lightcache/common"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	result, err := GetAs[string](c, "key")
	require.NoError(t, err)
	assert.Equal(t, "hello", result)
}

func TestGetAs_IntType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", 42)
	result, err := GetAs[int](c, "key")
	require.NoError(t, err)
	assert.Equal(t, 42, result)
}

func TestGetAs_PointerType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	val := "hello"
	c.Set("key", &val)

	result, err := GetAs[string](c, "key")
	require.NoError(t, err)
	assert.Equal(t, "hello", result)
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

	result, err := GetAs[User](c, "user")
	require.NoError(t, err)
	assert.Equal(t, user, result)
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

	result, err := GetAs[User](c, "user")
	require.NoError(t, err)
	assert.Equal(t, *user, result)
}

func TestGetAs_JsonNumber(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("num", json.Number("42"))

	result, err := GetAs[int](c, "num")
	require.NoError(t, err)
	assert.Equal(t, 42, result)
}

func TestGetAs_Float64ToInt(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("num", float64(42))

	result, err := GetAs[int](c, "num")
	require.NoError(t, err)
	assert.Equal(t, 42, result)
}

func TestGetAs_KeyNotFound(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	_, err := GetAs[string](c, "nonexistent")
	assert.ErrorIs(t, err, common.ErrKeyNotFound)
}

func TestGetAs_TypeMismatch(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", "hello")

	_, err := GetAs[int](c, "key")
	assert.ErrorIs(t, err, common.ErrTypeAssertion)
}

// ==================== HGetAs ====================

func TestHGetAs_DirectType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", "value")
	result, err := HGetAs[string](c, "hash", "field")
	require.NoError(t, err)
	assert.Equal(t, "value", result)
}

func TestHGetAs_PointerType(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	val := "hello"
	c.HSet("hash", "field", &val)

	result, err := HGetAs[string](c, "hash", "field")
	require.NoError(t, err)
	assert.Equal(t, "hello", result)
}

func TestHGetAs_JsonNumber(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", json.Number("99"))

	result, err := HGetAs[int](c, "hash", "field")
	require.NoError(t, err)
	assert.Equal(t, 99, result)
}

func TestHGetAs_FieldNotFound(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	_, err := HGetAs[string](c, "hash", "nonexistent")
	assert.ErrorIs(t, err, common.ErrFieldNotFound)
}

func TestHGetAs_TypeMismatch(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", "not_a_number")

	_, err := HGetAs[int](c, "hash", "field")
	assert.ErrorIs(t, err, common.ErrTypeAssertion)
}

// ==================== 便捷函数 ====================

func TestGetString(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", "hello")
	result, err := GetString(c, "key")
	require.NoError(t, err)
	assert.Equal(t, "hello", result)
}

func TestGetInt(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", 42)
	result, err := GetInt(c, "key")
	require.NoError(t, err)
	assert.Equal(t, 42, result)
}

func TestGetInt64(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", int64(123456789))
	result, err := GetInt64(c, "key")
	require.NoError(t, err)
	assert.Equal(t, int64(123456789), result)
}

func TestGetFloat64(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", 3.14)
	result, err := GetFloat64(c, "key")
	require.NoError(t, err)
	assert.InDelta(t, 3.14, result, 0.001)
}

func TestGetBool(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.Set("key", true)
	result, err := GetBool(c, "key")
	require.NoError(t, err)
	assert.True(t, result)
}

func TestHGetString(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", "world")
	result, err := HGetString(c, "hash", "field")
	require.NoError(t, err)
	assert.Equal(t, "world", result)
}

func TestHGetInt(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", 100)
	result, err := HGetInt(c, "hash", "field")
	require.NoError(t, err)
	assert.Equal(t, 100, result)
}

func TestHGetInt64(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", int64(999))
	result, err := HGetInt64(c, "hash", "field")
	require.NoError(t, err)
	assert.Equal(t, int64(999), result)
}

func TestHGetFloat64(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", 2.718)
	result, err := HGetFloat64(c, "hash", "field")
	require.NoError(t, err)
	assert.InDelta(t, 2.718, result, 0.001)
}

func TestHGetBool(t *testing.T) {
	c := NewDefault()
	defer c.Close()

	c.HSet("hash", "field", false)
	result, err := HGetBool(c, "hash", "field")
	require.NoError(t, err)
	assert.False(t, result)
}
