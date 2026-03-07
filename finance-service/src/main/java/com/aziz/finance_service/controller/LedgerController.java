package com.aziz.finance_service.controller;

import com.aziz.finance_service.model.LedgerEntry;
import com.aziz.finance_service.service.LedgerService;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/ledger")
@RequiredArgsConstructor
public class LedgerController {
    private final LedgerService ledgerService;

    @GetMapping
    public List<LedgerEntry> getAllEntries() {
        return ledgerService.getAllEntries();
    }

    @PostMapping
    public LedgerEntry createEntry(@RequestBody LedgerEntry entry) {
        return ledgerService.createEntry(entry);
    }
}
