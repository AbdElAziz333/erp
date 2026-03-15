package com.aziz.finance_service.service;

import com.aziz.finance_service.mapper.JournalEntryMapper;
import com.aziz.finance_service.mapper.TransactionMapper;
import com.aziz.finance_service.repository.JournalEntryRepository;
import com.aziz.finance_service.repository.TransactionRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class JournalEntryService {
    private final JournalEntryRepository repository;
    private final JournalEntryMapper mapper;
}
