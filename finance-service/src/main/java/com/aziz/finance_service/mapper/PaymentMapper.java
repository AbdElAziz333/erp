package com.aziz.finance_service.mapper;

import com.aziz.finance_service.dto.PaymentDto;
import com.aziz.finance_service.model.Payment;
import org.springframework.stereotype.Component;

@Component
public class PaymentMapper {
    public PaymentDto paymentToDto(Payment payment) {
        return new PaymentDto(
                payment.getId(),
                payment.getAmount(),
                payment.getStatus(),
                payment.getMethod()
        );
    }
}
