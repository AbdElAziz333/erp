package com.aziz.finance_service.controller;

import com.aziz.finance_service.service.JournalEntryService;
import com.aziz.finance_service.service.TransactionService;
import lombok.RequiredArgsConstructor;
import org.springframework.validation.annotation.Validated;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@Validated
@RestController
@RequestMapping("/journal-entries")
@RequiredArgsConstructor
public class JournalEntryController {
    private final JournalEntryService service;
}
