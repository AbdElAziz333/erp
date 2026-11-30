package journal

import (
	"time"

	"github.com/google/uuid"
)

//Status
//    DRAFT,
//    POSTED,
//    VOIDED

type CreateRequest struct {
	EntryDate   time.Time `json:"entry_date"`
	Description string    `json:"description"`
	SourceType  string    `json:"source_type"`
	SourceID    uuid.UUID `json:"source_id"`
}

type UpdateRequest struct {
	ID          uuid.UUID `json:"id"`
	EntryDate   time.Time `json:"entry_date"`
	Description string    `json:"description"`
	SourceType  string    `json:"source_type"`
	SourceID    uuid.UUID `json:"source_id"`
}

type Response struct {
	ID          uuid.UUID `json:"id"`
	SourceType  string    `json:"source_type"`
	SourceID    uuid.UUID `json:"source_id"`
	Description string    `json:"description"`
	EntryDate   time.Time `json:"entry_date"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func ToResponse(entry Entry) Response {
	return Response{
		ID:          entry.ID,
		EntryDate:   entry.EntryDate,
		Description: entry.Description,
		SourceType:  entry.SourceType,
		SourceID:    entry.SourceID,
		Status:      entry.Status,
		CreatedAt:   entry.CreatedAt,
	}
}
