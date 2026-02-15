package common

import "errors"

var (
	// ErrKeyNotFound 键不存在
	ErrKeyNotFound = errors.New("key not found")

	// ErrFieldNotFound Hash 字段不存在
	ErrFieldNotFound = errors.New("field not found")

	// ErrTypeAssertion 类型断言失败
	ErrTypeAssertion = errors.New("type assertion failed")
)
