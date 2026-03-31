package com.aziz.finance_service.repository;

import com.aziz.finance_service.model.JournalEntryHeader;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.UUID;

@Repository
public interface JournalEntryHeaderRepository extends JpaRepository<JournalEntryHeader, UUID> {
}
