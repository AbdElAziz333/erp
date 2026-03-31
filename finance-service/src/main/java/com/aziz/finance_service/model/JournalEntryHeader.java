package com.aziz.finance_service.model;

import jakarta.persistence.*;
import lombok.*;
import org.springframework.data.jpa.domain.support.AuditingEntityListener;

import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.OffsetDateTime;
import java.util.List;
import java.util.UUID;

@Getter
@Setter
@Builder
@NoArgsConstructor
@AllArgsConstructor
@Entity
@Table(name = "journal_entry_header")
@EntityListeners(AuditingEntityListener.class)
public class JournalEntryHeader {
    @Id
    private UUID id;

    @Column(name = "source_type")
    private String sourceType;

    @Column(name = "source_id")
    private UUID sourceId;

    @Column(name = "company_id", nullable = false)
    private String companyId;

    @Column(columnDefinition = "TEXT")
    private String description;

    @Column(name = "entry_date", nullable = false)
    private LocalDate entryDate;

    private String status = "posted";

    @OneToMany(mappedBy = "header", cascade = CascadeType.ALL)
    private List<JournalEntryLine> lines;

    @Column(name = "created_at", nullable = false, updatable = false)
    private OffsetDateTime createdAt = OffsetDateTime.now();

//    @Column
//    private String status;
//
//    @Column
//    private LocalDateTime createdAt;
}
