package com.aziz.finance_service.controller;

import com.aziz.finance_service.service.AccountService;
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
@RestController("/accounts")
@RequiredArgsConstructor
public class AccountController {
    private final AccountService service;

    //Purpose: List the Chart of Accounts (Cash, Revenue, Tax Payable, etc.) and their current balances.
    @GetMapping
    public ResponseEntity<ApiResult<String>> getAccount() {
        return "";
    }

    //Purpose: Manual adjustments or complex multi-account movements.
    //Constraint: Must validate that Total Debits = Total Credits.
    @PostMapping("/journal-entry")
    public ResponseEntity<ApiResult<String>> addJournalEntry() {

    }

    //Purpose: Shows the "Double-Entry" view of a specific event (e.g., seeing which two accounts were affected by a single sale).
    @GetMapping("/transactions/{id}/details")
    public ResponseEntity<ApiResult<String>> getTransactions() {
        return "";
    }

}

