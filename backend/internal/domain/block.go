package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// BlockType identifies what kind of content a block holds.
type BlockType string

const (
	BlockTypeParagraph   BlockType = "paragraph"
	BlockTypeHeading1    BlockType = "heading_1"
	BlockTypeHeading2    BlockType = "heading_2"
	BlockTypeHeading3    BlockType = "heading_3"
	BlockTypeBulletList  BlockType = "bulleted_list"
	BlockTypeNumberList  BlockType = "numbered_list"
	BlockTypeTodo        BlockType = "todo"
	BlockTypeCode        BlockType = "code"
	BlockTypeImage       BlockType = "image"
	BlockTypeTable       BlockType = "table"
	BlockTypeDivider     BlockType = "divider"
	BlockTypeQuote       BlockType = "quote"
	BlockTypeCallout     BlockType = "callout"
	BlockTypeToggle      BlockType = "toggle"
)

// Block is the fundamental unit of content. Everything on a page is a block.
// Notion's data model: a page is just a tree of parent_id pointers over blocks.
//
// Properties is JSONB — flexible per block type.
// A paragraph has {"title": "some text"}.
// A to-do has {"title": "buy milk", "checked": true}.
// An image has {"url": "https://...", "caption": ""}.
// We keep the structural fields (parent, position) as real columns so the DB
// can query the tree. Only per-type data goes in Properties.
type Block struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	PageID      uuid.UUID
	ParentID    *uuid.UUID        // nil = top-level block on the page
	Type        BlockType
	Properties  map[string]any
	// Position is a float used for ordering siblings under the same parent.
	// Inserting between two items = midpoint of their positions.
	// No renumbering needed — only the moved block changes.
	Position    float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// BlockRepository is the port for block mutations and reads.
// Each write method atomically mutates the blocks table AND appends to
// block_operations — the two always happen together in one DB transaction.
type BlockRepository interface {
	// Write operations — each returns the assigned sequence number for the page.
	Insert(ctx context.Context, block *Block, actorID uuid.UUID) (seq int64, err error)
	UpdateProperties(ctx context.Context, blockID uuid.UUID, props map[string]any, actorID uuid.UUID) (seq int64, err error)
	// UpdateType changes the block's type column. Type is a real column (not a
	// properties key) so the DB and renderers can rely on it — but on the wire it
	// still travels as update_block_property{property:"type"} to keep the op
	// vocabulary at exactly four ops.
	UpdateType(ctx context.Context, blockID uuid.UUID, newType BlockType, actorID uuid.UUID) (seq int64, err error)
	Move(ctx context.Context, blockID uuid.UUID, newParentID *uuid.UUID, newPosition float64, actorID uuid.UUID) (seq int64, err error)
	Delete(ctx context.Context, blockID uuid.UUID, actorID uuid.UUID) (seq int64, err error)

	// Read operations
	ListByPage(ctx context.Context, pageID uuid.UUID) ([]*Block, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Block, error)
	// MaxPositionInParent returns the highest position under a given parent (or page root).
	// Used to append a new block at the end without knowing existing positions.
	MaxPositionInParent(ctx context.Context, pageID uuid.UUID, parentID *uuid.UUID) (float64, error)
}
