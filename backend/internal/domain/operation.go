package domain

import (
	"time"

	"github.com/google/uuid"
)

// Operation type constants — the only four mutations a client can make.
// Every edit to a page, whether from a human or an AI, must be one of these.
// This is what prevents the "read whole doc, overwrite whole doc" corruption pattern.
const (
	OpInsertBlock         = "insert_block"
	OpUpdateBlockProperty = "update_block_property"
	OpMoveBlock           = "move_block"
	OpDeleteBlock         = "delete_block"
)

// BlockOperation is one record in the append-only operation log.
// Seq is monotonically increasing per page — the server assigns it.
// Phase 4 will use this log to catch up reconnecting clients.
type BlockOperation struct {
	ID        uuid.UUID
	PageID    uuid.UUID
	Seq       int64
	OpType    string
	Payload   map[string]any
	ActorID   uuid.UUID
	CreatedAt time.Time
}
