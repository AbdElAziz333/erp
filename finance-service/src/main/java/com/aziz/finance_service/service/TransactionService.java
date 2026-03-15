package com.aziz.finance_service.service;

import com.aziz.finance_service.mapper.TransactionMapper;
import com.aziz.finance_service.repository.TransactionRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class TransactionService {
    private final TransactionRepository repository;
    private final TransactionMapper mapper;
}
