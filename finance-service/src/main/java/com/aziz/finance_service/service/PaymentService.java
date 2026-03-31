package com.aziz.finance_service.service;

import com.aziz.finance_service.dto.PaymentDto;
import com.aziz.finance_service.mapper.PaymentMapper;
import com.aziz.finance_service.model.Payment;
import com.aziz.finance_service.repository.PaymentRepository;
import com.aziz.finance_service.util.exceptions.NotFoundException;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class PaymentService {
    private final PaymentRepository repository;
    private final PaymentMapper mapper;

    public List<PaymentDto> getAllPayments() {
        List<PaymentDto> paymentDtos = repository.findAll().stream()
                .map(mapper::paymentToDto).toList();
        return paymentDtos;
    }

    public PaymentDto getPaymentById(UUID id) {
        Optional<Payment> paymentOpt = repository.findById(id);

        if (paymentOpt.isEmpty()) {
            throw new NotFoundException(String.format("payment %s not found", id));
        }

        return mapper.paymentToDto(paymentOpt.get());
    }

//    public PaymentDto processPayment(Payment payment) {
//        if (payment.getTimestamp() == null) {
//            payment.setTimestamp(LocalDateTime.now());
//        }
//        if (payment.getStatus() == null) {
//            payment.setStatus("COMPLETED");
//        }

//        return repository.save(payment);
//        return null;
//    }
}
