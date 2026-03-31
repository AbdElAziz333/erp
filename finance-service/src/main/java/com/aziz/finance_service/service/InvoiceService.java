package com.aziz.finance_service.service;

import com.aziz.finance_service.dto.InvoiceDto;
import com.aziz.finance_service.mapper.InvoiceMapper;
import com.aziz.finance_service.model.Invoice;
import com.aziz.finance_service.repository.InvoiceRepository;
import com.aziz.finance_service.request.CreateInvoiceRequest;
import com.aziz.finance_service.request.UpdateInvoiceRequest;
import com.aziz.finance_service.util.exceptions.NotFoundException;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.util.UUID;

@Service
@RequiredArgsConstructor
public class InvoiceService {
    private final InvoiceRepository repository;
    private final InvoiceMapper mapper;

    public InvoiceDto getInvoice(UUID id) {
        Invoice invoice = repository.findById(id).orElseThrow(() ->
                new NotFoundException("invoice not found")
        );

        InvoiceDto dto = mapper.invoiceToDto(invoice);
        return dto;
    }

    public void createInvoice(CreateInvoiceRequest request) {
        Invoice invoice = mapper.createRequestToInvoice(request);
        repository.save(invoice);
    }

    public void updateInvoice(UpdateInvoiceRequest request) {

    }

}
