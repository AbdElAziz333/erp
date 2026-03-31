package com.aziz.finance_service.controller;

import com.aziz.finance_service.request.CreateInvoiceRequest;
import com.aziz.finance_service.request.UpdateInvoiceRequest;
import com.aziz.finance_service.service.InvoiceService;
import com.aziz.finance_service.util.ApiResult;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.UUID;

@Validated
@RestController
@RequestMapping("/api/invoices")
@RequiredArgsConstructor
public class InvoiceController {
    private final InvoiceService service;

    @GetMapping("/{id}")
    public ResponseEntity<ApiResult<String>> getInvoice(UUID id) {
        return ResponseEntity.ok(null);
    }

    @PostMapping
    public ResponseEntity<ApiResult<String>> createInvoice(CreateInvoiceRequest request) {
        service.createInvoice(request);
        return ResponseEntity.ok(null);
    }

    @PatchMapping("/{id}/cancel")
    public ResponseEntity<ApiResult<String>> updateInvoice(UpdateInvoiceRequest request) {
        return ResponseEntity.ok(null);
    }
}
