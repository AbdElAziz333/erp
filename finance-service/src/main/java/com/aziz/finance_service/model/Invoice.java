package com.aziz.finance_service.model;

import jakarta.persistence.*;
import lombok.*;
import org.springframework.data.annotation.CreatedDate;
import org.springframework.data.annotation.LastModifiedDate;
import org.springframework.data.jpa.domain.support.AuditingEntityListener;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.OffsetDateTime;
import java.util.UUID;

@Getter
@Setter
@Builder
@NoArgsConstructor
@AllArgsConstructor
@Entity
@Table(name = "invoice")
@EntityListeners(AuditingEntityListener.class)
public class Invoice {
    @Id
    private UUID id;

    @OneToOne(fetch = FetchType.LAZY)
    @JoinColumn(name = "journal_header_id")
    private JournalEntryHeader journalHeader;

    @Column(name = "invoice_number", unique = true, nullable = false)
    private String invoiceNumber;

    @Column(name = "customer_id", nullable = false)
    private UUID customerId;

    @Column(name = "total_amount", nullable = false, precision = 19, scale = 4)
    private BigDecimal totalAmount;

    @Column(name = "tax_amount", nullable = false, precision = 19, scale = 4)
    private BigDecimal taxAmount;

    @Column(name = "due_date", nullable = false)
    private LocalDate dueDate;

    private String status;

    @Column(name = "created_at", nullable = false, updatable = false)
    private OffsetDateTime createdAt = OffsetDateTime.now();

    @Column(name = "updated_at", nullable = false)
    private OffsetDateTime updatedAt = OffsetDateTime.now();

//    @Column(nullable = false, updatable = false)
//    private UUID journalHeaderId;
//
//    @Column(unique = true, nullable = false)
//    private String invoiceNumber;
//
//    @Column(nullable = false, updatable = false)
//    private UUID customerId;
//
//    @Column(nullable = false, updatable = false)
//    private BigDecimal totalAmount;
//
//    @Column(nullable = false, updatable = false)
//    private BigDecimal taxAmount;
//
//    @Column(nullable = false, updatable = false)
//    private LocalDateTime dueDate;
//
//    @Column(nullable = false, updatable = false)
//    private String status;
//
//    @CreatedDate
//    @Column(nullable = false, updatable = false)
//    private LocalDateTime createdAt;
//
//    @LastModifiedDate
//    @Column(nullable = false)
//    private LocalDateTime updatedAt;
}

