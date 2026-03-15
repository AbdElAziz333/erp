package com.aziz.finance_service.service;

import com.aziz.finance_service.mapper.InvoiceMapper;
import com.aziz.finance_service.repository.InvoiceRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class InvoiceService {
    private final InvoiceRepository repository;
    private final InvoiceMapper mapper;

}
