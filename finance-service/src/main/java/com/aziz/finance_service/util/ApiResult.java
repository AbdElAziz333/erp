package com.aziz.finance_service.util;

import lombok.Builder;
import lombok.Getter;
import lombok.Setter;

@Builder
public class ApiResult<T> {
    private T data;
    private String message;
    private boolean success;

    public static <T> ApiResult<T> success(String message, T data) {
        return ApiResult.<T>builder()
                .success(true)
                .message(message)
                .data(data)
                .build();
    }

    public static <T> ApiResult<T> error(String message) {
        return ApiResult.<T>builder()
                .success(false)
                .message(message)
                .data(null)
                .build();
    }
}
