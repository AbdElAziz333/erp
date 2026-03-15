package com.aziz.finance_service.controller;

import com.aziz.finance_service.service.InvoiceService;
import com.aziz.finance_service.util.ApiResult;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@Validated
@RestController
@RequestMapping("/invoices")
@RequiredArgsConstructor
public class InvoiceController {
    private final InvoiceService service;

    @GetMapping("/{id}")
    public ResponseEntity<ApiResult<String>> getInvoice() {
        return "";
    }

    @PostMapping("/")
    public ResponseEntity<ApiResult<String>> createInvoice() {
        return "";
    }
}
