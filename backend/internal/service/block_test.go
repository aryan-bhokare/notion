package service_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
	"github.com/aryan/notion/internal/service"
)

// --- fake BlockRepository ---

type fakeBlockRepo struct {
	mu     sync.Mutex
	blocks map[uuid.UUID]*domain.Block
	ops    []*domain.BlockOperation // op log
	seq    int64                    // next seq to assign
}

func newFakeBlockRepo() *fakeBlockRepo {
	return &fakeBlockRepo{blocks: make(map[uuid.UUID]*domain.Block)}
}

func (r *fakeBlockRepo) nextSeq() int64 {
	r.seq++
	return r.seq
}

func (r *fakeBlockRepo) Insert(_ context.Context, b *domain.Block, actorID uuid.UUID) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.blocks[b.ID] = b
	seq := r.nextSeq()
	r.ops = append(r.ops, &domain.BlockOperation{PageID: b.PageID, Seq: seq, OpType: domain.OpInsertBlock, ActorID: actorID})
	return seq, nil
}

func (r *fakeBlockRepo) UpdateProperties(_ context.Context, id uuid.UUID, props map[string]any, actorID uuid.UUID) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.blocks[id]
	if !ok {
		return 0, domain.ErrNotFound
	}
	b.Properties = props
	seq := r.nextSeq()
	r.ops = append(r.ops, &domain.BlockOperation{PageID: b.PageID, Seq: seq, OpType: domain.OpUpdateBlockProperty, ActorID: actorID})
	return seq, nil
}

func (r *fakeBlockRepo) UpdateType(_ context.Context, id uuid.UUID, newType domain.BlockType, actorID uuid.UUID) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.blocks[id]
	if !ok {
		return 0, domain.ErrNotFound
	}
	b.Type = newType
	seq := r.nextSeq()
	r.ops = append(r.ops, &domain.BlockOperation{PageID: b.PageID, Seq: seq, OpType: domain.OpUpdateBlockProperty, ActorID: actorID})
	return seq, nil
}

func (r *fakeBlockRepo) Move(_ context.Context, id uuid.UUID, parentID *uuid.UUID, pos float64, actorID uuid.UUID) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.blocks[id]
	if !ok {
		return 0, domain.ErrNotFound
	}
	b.ParentID = parentID
	b.Position = pos
	seq := r.nextSeq()
	r.ops = append(r.ops, &domain.BlockOperation{PageID: b.PageID, Seq: seq, OpType: domain.OpMoveBlock, ActorID: actorID})
	return seq, nil
}

func (r *fakeBlockRepo) Delete(_ context.Context, id uuid.UUID, actorID uuid.UUID) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.blocks[id]
	if !ok {
		return 0, domain.ErrNotFound
	}
	pageID := b.PageID
	delete(r.blocks, id)
	seq := r.nextSeq()
	r.ops = append(r.ops, &domain.BlockOperation{PageID: pageID, Seq: seq, OpType: domain.OpDeleteBlock, ActorID: actorID})
	return seq, nil
}

func (r *fakeBlockRepo) ListByPage(_ context.Context, pageID uuid.UUID) ([]*domain.Block, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []*domain.Block
	for _, b := range r.blocks {
		if b.PageID == pageID {
			result = append(result, b)
		}
	}
	return result, nil
}

func (r *fakeBlockRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Block, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.blocks[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return b, nil
}

func (r *fakeBlockRepo) MaxPositionInParent(_ context.Context, pageID uuid.UUID, parentID *uuid.UUID) (float64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var max float64
	for _, b := range r.blocks {
		if b.PageID == pageID {
			sameParent := (b.ParentID == nil && parentID == nil) || (b.ParentID != nil && parentID != nil && *b.ParentID == *parentID)
			if sameParent && b.Position > max {
				max = b.Position
			}
		}
	}
	return max, nil
}

// --- fake PageRepository (minimal — just needs GetByID for the service check) ---

type fakePageRepo2 struct {
	pages map[uuid.UUID]*domain.Page
}

func newFakePageRepo2(pageID uuid.UUID) *fakePageRepo2 {
	return &fakePageRepo2{pages: map[uuid.UUID]*domain.Page{
		pageID: {ID: pageID, WorkspaceID: uuid.New()},
	}}
}

func (r *fakePageRepo2) Create(_ context.Context, p *domain.Page) error {
	r.pages[p.ID] = p; return nil
}
func (r *fakePageRepo2) GetByID(_ context.Context, id uuid.UUID) (*domain.Page, error) {
	p, ok := r.pages[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return p, nil
}
func (r *fakePageRepo2) ListByWorkspace(_ context.Context, _ uuid.UUID) ([]*domain.Page, error) {
	return nil, nil
}
func (r *fakePageRepo2) Delete(_ context.Context, _ uuid.UUID) error { return nil }

// --- helpers ---

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func newBlockSvc() (*service.BlockService, *fakeBlockRepo, uuid.UUID) {
	pageID := uuid.New()
	repo := newFakeBlockRepo()
	svc := service.NewBlockService(repo, newFakePageRepo2(pageID))
	return svc, repo, pageID
}

// --- tests ---

func TestApplyOperation_InsertBlock(t *testing.T) {
	svc, repo, pageID := newBlockSvc()
	blockID := uuid.New()
	actorID := uuid.New()

	result, err := svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  pageID,
		OpType:  domain.OpInsertBlock,
		ActorID: actorID,
		Payload: mustJSON(map[string]any{
			"block_id":   blockID.String(),
			"type":       "paragraph",
			"properties": map[string]any{"title": "Hello"},
		}),
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Seq != 1 {
		t.Errorf("expected seq 1, got %d", result.Seq)
	}
	b, err := repo.GetByID(context.Background(), blockID)
	if err != nil {
		t.Fatalf("block not found after insert: %v", err)
	}
	if b.Properties["title"] != "Hello" {
		t.Errorf("expected title Hello, got %v", b.Properties["title"])
	}
}

func TestApplyOperation_SeqIsMonotonic(t *testing.T) {
	svc, _, pageID := newBlockSvc()
	actorID := uuid.New()

	var lastSeq int64
	for i := 0; i < 5; i++ {
		res, err := svc.ApplyOperation(context.Background(), service.OperationInput{
			PageID:  pageID,
			OpType:  domain.OpInsertBlock,
			ActorID: actorID,
			Payload: mustJSON(map[string]any{
				"block_id": uuid.New().String(),
				"type":     "paragraph",
			}),
		})
		if err != nil {
			t.Fatalf("op %d failed: %v", i, err)
		}
		if res.Seq <= lastSeq {
			t.Errorf("seq must increase: got %d after %d", res.Seq, lastSeq)
		}
		lastSeq = res.Seq
	}
}

func TestApplyOperation_UpdateProperty(t *testing.T) {
	svc, repo, pageID := newBlockSvc()
	blockID := uuid.New()
	actorID := uuid.New()

	// Insert first
	_, _ = svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  pageID,
		OpType:  domain.OpInsertBlock,
		ActorID: actorID,
		Payload: mustJSON(map[string]any{"block_id": blockID.String(), "type": "paragraph", "properties": map[string]any{"title": "old"}}),
	})

	// Update
	res, err := svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  pageID,
		OpType:  domain.OpUpdateBlockProperty,
		ActorID: actorID,
		Payload: mustJSON(map[string]any{"block_id": blockID.String(), "property": "title", "value": "new"}),
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if res.Seq != 2 {
		t.Errorf("expected seq 2, got %d", res.Seq)
	}

	b, _ := repo.GetByID(context.Background(), blockID)
	if b.Properties["title"] != "new" {
		t.Errorf("expected title 'new', got %v", b.Properties["title"])
	}
}

// Changing a block's type goes through update_block_property{property:"type"} but
// must land on the type column — not in properties JSONB (the bug this guards against).
func TestApplyOperation_UpdateType(t *testing.T) {
	svc, repo, pageID := newBlockSvc()
	blockID := uuid.New()
	actorID := uuid.New()

	_, _ = svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  pageID,
		OpType:  domain.OpInsertBlock,
		ActorID: actorID,
		Payload: mustJSON(map[string]any{"block_id": blockID.String(), "type": "paragraph"}),
	})

	res, err := svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  pageID,
		OpType:  domain.OpUpdateBlockProperty,
		ActorID: actorID,
		Payload: mustJSON(map[string]any{"block_id": blockID.String(), "property": "type", "value": "heading_1"}),
	})
	if err != nil {
		t.Fatalf("type change failed: %v", err)
	}
	if res.Seq != 2 {
		t.Errorf("expected seq 2, got %d", res.Seq)
	}

	b, _ := repo.GetByID(context.Background(), blockID)
	if b.Type != domain.BlockTypeHeading1 {
		t.Errorf("expected type heading_1, got %q", b.Type)
	}
	if _, leaked := b.Properties["type"]; leaked {
		t.Error("type must not leak into properties JSONB")
	}
}

func TestApplyOperation_DeleteBlock(t *testing.T) {
	svc, repo, pageID := newBlockSvc()
	blockID := uuid.New()
	actorID := uuid.New()

	_, _ = svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  pageID,
		OpType:  domain.OpInsertBlock,
		ActorID: actorID,
		Payload: mustJSON(map[string]any{"block_id": blockID.String(), "type": "paragraph"}),
	})

	_, err := svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  pageID,
		OpType:  domain.OpDeleteBlock,
		ActorID: actorID,
		Payload: mustJSON(map[string]any{"block_id": blockID.String()}),
	})
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	_, err = repo.GetByID(context.Background(), blockID)
	if err != domain.ErrNotFound {
		t.Errorf("expected block to be gone, got %v", err)
	}
}

func TestApplyOperation_UnknownOpType(t *testing.T) {
	svc, _, pageID := newBlockSvc()

	_, err := svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  pageID,
		OpType:  "explode_everything",
		ActorID: uuid.New(),
		Payload: mustJSON(map[string]any{}),
	})
	if err == nil {
		t.Error("expected error for unknown op type")
	}
}

func TestApplyOperation_PageNotFound(t *testing.T) {
	svc, _, _ := newBlockSvc()

	_, err := svc.ApplyOperation(context.Background(), service.OperationInput{
		PageID:  uuid.New(), // random page that doesn't exist
		OpType:  domain.OpInsertBlock,
		ActorID: uuid.New(),
		Payload: mustJSON(map[string]any{"block_id": uuid.New().String(), "type": "paragraph"}),
	})
	if err == nil {
		t.Error("expected error for non-existent page")
	}
}
