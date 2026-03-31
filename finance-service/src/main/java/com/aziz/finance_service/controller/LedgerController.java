package com.aziz.finance_service.controller;

import com.aziz.finance_service.service.LedgerService;
import com.aziz.finance_service.util.ApiResult;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@Validated
@RequestMapping
@RestController("/api/ledger")
@RequiredArgsConstructor
public class LedgerController {
    private final LedgerService service;

    //Purpose: List the Chart of Accounts (Cash, Revenue, Tax Payable, etc.) and their current balances.
    @GetMapping("/accounts")
    public ResponseEntity<ApiResult<String>> getAccounts() {
        return ResponseEntity.ok(null);
    }

    //Constraint: Must validate that Total Debits = Total Credits.
    @PostMapping("/entries")
    public ResponseEntity<ApiResult<String>> addJournalEntry() {
        return ResponseEntity.ok(null);
    }

    //Purpose: Shows the "Double-Entry" view of a specific event (e.g., seeing which two accounts were affected by a single sale).
    @GetMapping("/entries/{headerId}")
    public ResponseEntity<ApiResult<String>> getTransactions() {
        return ResponseEntity.ok(null);
    }
}
