package com.aziz.sales_service.controller;

import lombok.RequiredArgsConstructor;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@Validated
@RestController
@RequestMapping("/invoice")
@RequiredArgsConstructor
public class InvoiceController {
    @GetMapping
    public String getInvoice() {
        return "Invoice";
    }
}