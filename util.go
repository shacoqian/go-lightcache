package lightcache

import (
	"encoding/json"
	"fmt"
	"go-lightcache/cache"
	error2 "go-lightcache/common"
	"reflect"
)

// convertNumber 尝试将 json.Number 或 float64 转换为目标类型 T
func convertNumber[T any](value interface{}) (T, bool) {
	var zero T
	targetType := reflect.TypeOf(zero)

	var f64 float64
	var hasFloat bool

	switch v := value.(type) {
	case json.Number:
		// 尝试按目标类型解析
		switch targetType.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n, err := v.Int64(); err == nil {
				return reflect.ValueOf(n).Convert(targetType).Interface().(T), true
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if n, err := v.Int64(); err == nil && n >= 0 {
				return reflect.ValueOf(uint64(n)).Convert(targetType).Interface().(T), true
			}
		case reflect.Float32, reflect.Float64:
			if n, err := v.Float64(); err == nil {
				return reflect.ValueOf(n).Convert(targetType).Interface().(T), true
			}
		}
		return zero, false
	case float64:
		f64 = v
		hasFloat = true
	default:
		return zero, false
	}

	if !hasFloat {
		return zero, false
	}

	switch targetType.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return reflect.ValueOf(int64(f64)).Convert(targetType).Interface().(T), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if f64 >= 0 {
			return reflect.ValueOf(uint64(f64)).Convert(targetType).Interface().(T), true
		}
	case reflect.Float32, reflect.Float64:
		return reflect.ValueOf(f64).Convert(targetType).Interface().(T), true
	}

	return zero, false
}

// GetAs 获取值并转换为指定类型
//
// 使用示例:
//
//	user, err := lightcache.GetAs[User](cache, "user:123")
//	if err != nil {
//	    // 处理错误
//	}
func GetAs[T any](c cache.ICache, key string) (T, error) {
	var zero T

	value, err := c.Get(key)
	if err != nil {
		return zero, err
	}

	// 尝试类型断言 - 指针类型
	if typed, ok := value.(*T); ok && typed != nil {
		return *typed, nil
	}

	// 尝试类型断言 - 值类型
	if typed, ok := value.(T); ok {
		return typed, nil
	}

	// 尝试数字类型转换（处理 json.Number / float64）
	if converted, ok := convertNumber[T](value); ok {
		return converted, nil
	}

	return zero, fmt.Errorf("%w: expected %T, got %T", error2.ErrTypeAssertion, zero, value)
}

// HGetAs 获取 Hash 字段并转换为指定类型
//
// 使用示例:
//
//	tx, err := lightcache.HGetAs[Transaction](cache, "transactions", "tx123")
//	if err != nil {
//	    // 处理错误
//	}
func HGetAs[T any](c cache.ICache, key, field string) (T, error) {
	var zero T

	value, err := c.HGet(key, field)
	if err != nil {
		return zero, err
	}

	// 尝试类型断言 - 指针类型
	if typed, ok := value.(*T); ok && typed != nil {
		return *typed, nil
	}

	// 尝试类型断言 - 值类型
	if typed, ok := value.(T); ok {
		return typed, nil
	}

	// 尝试数字类型转换（处理 json.Number / float64）
	if converted, ok := convertNumber[T](value); ok {
		return converted, nil
	}

	return zero, fmt.Errorf("%w: expected %T, got %T", error2.ErrTypeAssertion, zero, value)
}

// GetString 获取字符串值（便捷函数）
func GetString(c cache.ICache, key string) (string, error) {
	return GetAs[string](c, key)
}

// GetInt 获取整数值（便捷函数）
func GetInt(c cache.ICache, key string) (int, error) {
	return GetAs[int](c, key)
}

// GetInt64 获取 int64 值（便捷函数）
func GetInt64(c cache.ICache, key string) (int64, error) {
	return GetAs[int64](c, key)
}

// GetFloat64 获取 float64 值（便捷函数）
func GetFloat64(c cache.ICache, key string) (float64, error) {
	return GetAs[float64](c, key)
}

// GetBool 获取布尔值（便捷函数）
func GetBool(c cache.ICache, key string) (bool, error) {
	return GetAs[bool](c, key)
}

// HGetString 获取 Hash 字符串字段（便捷函数）
func HGetString(c cache.ICache, key, field string) (string, error) {
	return HGetAs[string](c, key, field)
}

// HGetInt 获取 Hash 整数字段（便捷函数）
func HGetInt(c cache.ICache, key, field string) (int, error) {
	return HGetAs[int](c, key, field)
}

// HGetInt64 获取 Hash int64 字段（便捷函数）
func HGetInt64(c cache.ICache, key, field string) (int64, error) {
	return HGetAs[int64](c, key, field)
}

// HGetFloat64 获取 Hash float64 字段（便捷函数）
func HGetFloat64(c cache.ICache, key, field string) (float64, error) {
	return HGetAs[float64](c, key, field)
}

// HGetBool 获取 Hash 布尔字段（便捷函数）
func HGetBool(c cache.ICache, key, field string) (bool, error) {
	return HGetAs[bool](c, key, field)
}
