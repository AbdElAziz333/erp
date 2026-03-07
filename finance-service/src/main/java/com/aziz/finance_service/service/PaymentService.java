package com.aziz.finance_service.service;

import com.aziz.finance_service.model.Payment;
import com.aziz.finance_service.repository.PaymentRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class PaymentService {
    private final PaymentRepository paymentRepository;

    public List<Payment> getAllPayments() {
        return paymentRepository.findAll();
    }

    public Payment processPayment(Payment payment) {
        if (payment.getTimestamp() == null) {
            payment.setTimestamp(LocalDateTime.now());
        }
        if (payment.getStatus() == null) {
            payment.setStatus("COMPLETED");
        }
        return paymentRepository.save(payment);
    }
}
