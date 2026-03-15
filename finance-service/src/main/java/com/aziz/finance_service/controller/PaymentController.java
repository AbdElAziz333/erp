package com.aziz.finance_service.controller;

import com.aziz.finance_service.dto.PaymentDto;
import com.aziz.finance_service.model.Payment;
import com.aziz.finance_service.service.PaymentService;
import com.aziz.finance_service.util.ApiResult;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.UUID;

@Validated
@RestController
@RequestMapping("/payments")
@RequiredArgsConstructor
public class PaymentController {
    private final PaymentService service;

    @GetMapping
    public ResponseEntity<ApiResult<List<PaymentDto>>> getAllPayments() {
        return ResponseEntity.ok(ApiResult.success("", service.getAllPayments()));
    }

    //Idempotency-Key Header: For the POST /payments endpoint, require an X-Idempotency-Key. This prevents a network glitch from charging a customer twice.
    @GetMapping("/{id}")
    public ResponseEntity<ApiResult<PaymentDto>> getPaymentById(UUID id) {
        return ResponseEntity.ok(ApiResult.success("", service.getPaymentById(id)));
    }

    @PostMapping
    public ResponseEntity<ApiResult<PaymentDto>> processPayment(@RequestBody Payment payment) {
        return ResponseEntity.ok(ApiResult.success("", service.processPayment(payment)));
    }
}
