package com.aziz.finance_service.service;

import com.aziz.finance_service.model.LedgerEntry;
import com.aziz.finance_service.repository.LedgerRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class LedgerService {
    private final LedgerRepository ledgerRepository;

    public List<LedgerEntry> getAllEntries() {
        return ledgerRepository.findAll();
    }

    public LedgerEntry createEntry(LedgerEntry entry) {
        if (entry.getTimestamp() == null) {
            entry.setTimestamp(LocalDateTime.now());
        }
        return ledgerRepository.save(entry);
    }
}
