package com.aziz.finance_service.dto;

import jakarta.persistence.Column;
import lombok.AllArgsConstructor;

import java.math.BigDecimal;
import java.util.UUID;

@AllArgsConstructor
public class PaymentDto {
    private UUID id;
    private BigDecimal amount;
    private String status;
    private String method;
}
