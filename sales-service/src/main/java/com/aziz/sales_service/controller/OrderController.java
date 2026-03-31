package com.aziz.sales_service.controller;

import com.aziz.sales_service.service.OrderService;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.UUID;

@Validated
@RestController
@RequestMapping("/api/orders")
@RequiredArgsConstructor
public class OrderController {
    private final OrderService service;

    @GetMapping("/{id}")
    public ResponseEntity<String> getOrder(UUID id) {
        return ResponseEntity.ok("");
    }

    @GetMapping("/customer/{id}")
    public ResponseEntity<String> getOrderByCustomerId(UUID id) {
        return ResponseEntity.ok("");
    }
    
    @PostMapping
    public ResponseEntity<String> addOrders(List<UUID> productIds) {
        return ResponseEntity.ok("");
    }

    @PatchMapping("/{id}/status")
    public ResponseEntity<String> updateOrder(UUID id) {
        return ResponseEntity.ok("");
    }

    @DeleteMapping("/{id}")
    public ResponseEntity<String> deleteOrder(UUID id) {
        return ResponseEntity.ok("");
    }
}
