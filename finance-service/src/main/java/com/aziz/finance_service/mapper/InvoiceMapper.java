package com.aziz.finance_service.mapper;

import com.aziz.finance_service.dto.InvoiceDto;
import com.aziz.finance_service.model.Invoice;
import com.aziz.finance_service.request.CreateInvoiceRequest;
import org.springframework.stereotype.Component;

@Component
public class InvoiceMapper {
    public InvoiceDto invoiceToDto(Invoice invoice) {
        return new InvoiceDto();
    }

    public Invoice createRequestToInvoice(CreateInvoiceRequest request) {
        return new Invoice();
    }
}
