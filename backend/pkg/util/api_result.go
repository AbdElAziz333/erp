package util

type ApiResult[T any] struct {
	Success bool `json:"success"`
	Message string `json:"message,omitempty"`
	Data T `json:"data,omitempty"`
}

func Success[T any](message string, data T) ApiResult[T] {
	return ApiResult[T]{
		Success: true,
		Message: message,
		Data: data,
	}
}

func Error(message string) ApiResult[any] {
	return ApiResult[any]{
		Success: false,
		Message: message,
		Data: nil,
	}
}