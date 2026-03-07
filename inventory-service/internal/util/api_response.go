package util

type ApiResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data,omitempty"`
}

func Success[T any](message string, data T) ApiResponse[T] {
	return ApiResponse[T]{
		Success: true,
		Message: message,
		Data:    data,
	}
}

func Error(message string) ApiResponse[any] {
	return ApiResponse[any]{
		Success: false,
		Message: message,
		Data:    nil,
	}
}
