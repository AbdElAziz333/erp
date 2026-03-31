package com.aziz.sales_service.controller;

import com.aziz.sales_service.request.RegisterCustomerRequest;
import com.aziz.sales_service.request.UpdateCustomerRequest;
import com.aziz.sales_service.service.CustomerService;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.*;

import java.util.UUID;

@Validated
@RestController
@RequestMapping("/api/customers")
@RequiredArgsConstructor
public class CustomerController {
    private final CustomerService service;

    @GetMapping("/{id}")
    public ResponseEntity<String> getCustomer(@PathVariable UUID id) {
        return ResponseEntity.ok("");
    }

    @PostMapping
    public ResponseEntity<String> addCustomer(RegisterCustomerRequest request) {
        return ResponseEntity.ok("");
    }

    @PutMapping("/{id}")
    public ResponseEntity<String> updateCustomer(@PathVariable UUID id, UpdateCustomerRequest request) {
        return ResponseEntity.ok("");
    }
}
