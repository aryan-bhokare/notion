package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
)

// BlockService is the sequencer — every edit to a page flows through here.
// It validates the operation, routes it to the right repo method, and returns
// the assigned sequence number. This is the core of the operation pipeline.
type BlockService struct {
	blocks domain.BlockRepository
	pages  domain.PageRepository
}

func NewBlockService(blocks domain.BlockRepository, pages domain.PageRepository) *BlockService {
	return &BlockService{blocks: blocks, pages: pages}
}

// OperationInput is what the HTTP handler passes after parsing the request.
type OperationInput struct {
	PageID  uuid.UUID
	OpType  string
	Payload json.RawMessage // raw JSON decoded per op type below
	ActorID uuid.UUID
}

// OperationResult is returned to the caller — the assigned seq and what changed.
type OperationResult struct {
	Seq int64
}

// ApplyOperation validates the op, routes it to the right repo method, and returns
// the seq. The repo method writes to blocks + block_operations in one transaction.
func (s *BlockService) ApplyOperation(ctx context.Context, in OperationInput) (*OperationResult, error) {
	// Verify the page exists before applying any op to it.
	if _, err := s.pages.GetByID(ctx, in.PageID); err != nil {
		return nil, fmt.Errorf("page: %w", err)
	}

	switch in.OpType {
	case domain.OpInsertBlock:
		return s.applyInsert(ctx, in)
	case domain.OpUpdateBlockProperty:
		return s.applyUpdateProperty(ctx, in)
	case domain.OpMoveBlock:
		return s.applyMove(ctx, in)
	case domain.OpDeleteBlock:
		return s.applyDelete(ctx, in)
	default:
		return nil, fmt.Errorf("unknown op type %q", in.OpType)
	}
}

// LoadPage returns all blocks for a page, sorted by position.
// Load = one SELECT; no log replay. The blocks table is always current.
func (s *BlockService) LoadPage(ctx context.Context, pageID uuid.UUID) ([]*domain.Block, error) {
	blocks, err := s.blocks.ListByPage(ctx, pageID)
	if err != nil {
		return nil, fmt.Errorf("load page blocks: %w", err)
	}
	return blocks, nil
}

// --- per-op handlers ---

// insertPayload is the expected JSON shape for insert_block.
type insertPayload struct {
	BlockID    string         `json:"block_id"`    // client generates UUID
	Type       string         `json:"type"`
	ParentID   *string        `json:"parent_id"`   // null = top-level
	Position   *float64       `json:"position"`    // null = append to end
	Properties map[string]any `json:"properties"`
}

func (s *BlockService) applyInsert(ctx context.Context, in OperationInput) (*OperationResult, error) {
	var p insertPayload
	if err := json.Unmarshal(in.Payload, &p); err != nil {
		return nil, fmt.Errorf("decode insert_block payload: %w", err)
	}
	if p.BlockID == "" || p.Type == "" {
		return nil, fmt.Errorf("insert_block requires block_id and type")
	}

	blockID, err := uuid.Parse(p.BlockID)
	if err != nil {
		return nil, fmt.Errorf("invalid block_id: %w", err)
	}

	var parentID *uuid.UUID
	if p.ParentID != nil {
		pid, err := uuid.Parse(*p.ParentID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent_id: %w", err)
		}
		parentID = &pid
	}

	// If no position given, append after the last sibling.
	position := 1000.0
	if p.Position != nil {
		position = *p.Position
	} else {
		max, err := s.blocks.MaxPositionInParent(ctx, in.PageID, parentID)
		if err != nil {
			return nil, fmt.Errorf("get max position: %w", err)
		}
		position = max + 1000.0
	}

	if p.Properties == nil {
		p.Properties = map[string]any{}
	}

	block := &domain.Block{
		ID:          blockID,
		WorkspaceID: uuid.Nil, // filled by repo from page's workspace_id
		PageID:      in.PageID,
		ParentID:    parentID,
		Type:        domain.BlockType(p.Type),
		Properties:  p.Properties,
		Position:    position,
	}

	seq, err := s.blocks.Insert(ctx, block, in.ActorID)
	if err != nil {
		return nil, fmt.Errorf("insert block: %w", err)
	}
	return &OperationResult{Seq: seq}, nil
}

type updatePropertyPayload struct {
	BlockID  string `json:"block_id"`
	Property string `json:"property"`
	Value    any    `json:"value"`
}

func (s *BlockService) applyUpdateProperty(ctx context.Context, in OperationInput) (*OperationResult, error) {
	var p updatePropertyPayload
	if err := json.Unmarshal(in.Payload, &p); err != nil {
		return nil, fmt.Errorf("decode update_block_property payload: %w", err)
	}
	if p.BlockID == "" || p.Property == "" {
		return nil, fmt.Errorf("%w: update_block_property requires block_id and property", domain.ErrBadRequest)
	}

	blockID, err := uuid.Parse(p.BlockID)
	if err != nil {
		return nil, fmt.Errorf("invalid block_id: %w", err)
	}

	// "type" is a real column on blocks, not a properties key — writing it into
	// the JSONB would render fine locally but silently not persist. Route it to
	// the column instead. Same op on the wire; different storage target.
	if p.Property == "type" {
		newType, ok := p.Value.(string)
		if !ok || newType == "" {
			return nil, fmt.Errorf("%w: type value must be a non-empty string", domain.ErrBadRequest)
		}
		seq, err := s.blocks.UpdateType(ctx, blockID, domain.BlockType(newType), in.ActorID)
		if err != nil {
			return nil, fmt.Errorf("update type: %w", err)
		}
		return &OperationResult{Seq: seq}, nil
	}

	// Fetch current properties and merge — we update only the one key.
	existing, err := s.blocks.GetByID(ctx, blockID)
	if err != nil {
		return nil, fmt.Errorf("get block: %w", err)
	}
	props := existing.Properties
	if props == nil {
		props = map[string]any{}
	}
	props[p.Property] = p.Value

	seq, err := s.blocks.UpdateProperties(ctx, blockID, props, in.ActorID)
	if err != nil {
		return nil, fmt.Errorf("update properties: %w", err)
	}
	return &OperationResult{Seq: seq}, nil
}

type movePayload struct {
	BlockID     string   `json:"block_id"`
	NewParentID *string  `json:"new_parent_id"`
	NewPosition float64  `json:"new_position"`
}

func (s *BlockService) applyMove(ctx context.Context, in OperationInput) (*OperationResult, error) {
	var p movePayload
	if err := json.Unmarshal(in.Payload, &p); err != nil {
		return nil, fmt.Errorf("decode move_block payload: %w", err)
	}
	if p.BlockID == "" {
		return nil, fmt.Errorf("move_block requires block_id")
	}

	blockID, err := uuid.Parse(p.BlockID)
	if err != nil {
		return nil, fmt.Errorf("invalid block_id: %w", err)
	}

	var newParentID *uuid.UUID
	if p.NewParentID != nil {
		pid, err := uuid.Parse(*p.NewParentID)
		if err != nil {
			return nil, fmt.Errorf("invalid new_parent_id: %w", err)
		}
		newParentID = &pid
	}

	seq, err := s.blocks.Move(ctx, blockID, newParentID, p.NewPosition, in.ActorID)
	if err != nil {
		return nil, fmt.Errorf("move block: %w", err)
	}
	return &OperationResult{Seq: seq}, nil
}

type deletePayload struct {
	BlockID string `json:"block_id"`
}

func (s *BlockService) applyDelete(ctx context.Context, in OperationInput) (*OperationResult, error) {
	var p deletePayload
	if err := json.Unmarshal(in.Payload, &p); err != nil {
		return nil, fmt.Errorf("decode delete_block payload: %w", err)
	}
	if p.BlockID == "" {
		return nil, fmt.Errorf("delete_block requires block_id")
	}

	blockID, err := uuid.Parse(p.BlockID)
	if err != nil {
		return nil, fmt.Errorf("invalid block_id: %w", err)
	}

	seq, err := s.blocks.Delete(ctx, blockID, in.ActorID)
	if err != nil {
		return nil, fmt.Errorf("delete block: %w", err)
	}
	return &OperationResult{Seq: seq}, nil
}
