package com.aziz.finance_service.request;

import jakarta.persistence.Column;
import lombok.Getter;
import lombok.Setter;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.UUID;

@Getter
@Setter
public class CreateInvoiceRequest {
    private UUID orderId;

    private UUID customerId;

    private BigDecimal totalAmount;

    private BigDecimal taxAmount;

    private BigDecimal paidAmount;

    private LocalDateTime dueDate;

    private String status;
}
