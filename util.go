package lightcache

import (
	"encoding/json"
	"reflect"

	"github.com/shacoqian/go-lightcache/cache"
)

// convertNumber 尝试将 json.Number 或 float64 转换为目标类型 T
func convertNumber[T any](value interface{}) (T, bool) {
	var zero T
	targetType := reflect.TypeOf(zero)

	var f64 float64
	var hasFloat bool

	switch v := value.(type) {
	case json.Number:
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
//	user, ok := lightcache.GetAs[User](cache, "user:123")
//	if !ok {
//	    // 键不存在或类型转换失败
//	}
func GetAs[T any](c cache.ICache, key string) (*T, bool) {
	value, ok := c.Get(key)
	if !ok {
		return nil, false
	}

	// 尝试类型断言 - 指针类型
	if typed, ok := value.(*T); ok && typed != nil {
		return typed, true
	}

	// 尝试类型断言 - 值类型
	if typed, ok := value.(T); ok {
		return &typed, true
	}

	// 尝试数字类型转换（处理 json.Number / float64）
	if converted, ok := convertNumber[T](value); ok {
		return &converted, true
	}

	return nil, false
}

// HGetAs 获取 Hash 字段并转换为指定类型
//
// 使用示例:
//
//	tx, ok := lightcache.HGetAs[Transaction](cache, "transactions", "tx123")
//	if !ok {
//	    // 字段不存在或类型转换失败
//	}
func HGetAs[T any](c cache.ICache, key, field string) (*T, bool) {
	value, ok := c.HGet(key, field)
	if !ok {
		return nil, false
	}

	// 尝试类型断言 - 指针类型
	if typed, ok := value.(*T); ok && typed != nil {
		return typed, true
	}

	// 尝试类型断言 - 值类型
	if typed, ok := value.(T); ok {
		return &typed, true
	}

	// 尝试数字类型转换（处理 json.Number / float64）
	if converted, ok := convertNumber[T](value); ok {
		return &converted, true
	}

	return nil, false
}
