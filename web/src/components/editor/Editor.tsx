import { useState, useCallback } from 'react'
import { v4 as uuidv4 } from 'uuid'
import { applyOperation } from '../../api/operations'
import BlockComponent from './BlockComponent'
import SlashMenu from './SlashMenu'
import type { Block, BlockType } from '../../types'

interface Props {
  pageId: string
  initialBlocks: Block[]
}

// The slash-menu anchor — which block triggered it and where to draw it
interface SlashState {
  blockId: string
  position: { top: number; left: number }
  query: string
}

export default function Editor({ pageId, initialBlocks }: Props) {
  const [blocks, setBlocks]     = useState<Block[]>(initialBlocks)
  const [slash, setSlash]       = useState<SlashState | null>(null)
  // Drag state: which block is being dragged, and which gap (0..blocks.length)
  // it would drop into. Gap model avoids above/below ambiguity per block.
  const [dragId, setDragId]     = useState<string | null>(null)
  const [dropGap, setDropGap]   = useState<number | null>(null)

  // --- helpers ---

  // Put the cursor inside a block's contentEditable. The data-block-id lives on
  // the wrapper div (not focusable) — we must focus the editable element inside.
  // clearText also wipes the DOM text: the editable is uncontrolled, so React
  // won't reliably clear it for us (e.g. picking "Text" doesn't change the type,
  // and list↔todo↔callout reuse the same DOM node — the "/" would survive).
  function focusBlock(blockId: string, clearText = false) {
    setTimeout(() => {
      const wrapper = document.querySelector(`[data-block-id="${blockId}"]`)
      const el = wrapper?.querySelector('[contenteditable]') as HTMLElement | null
      if (!el) return
      if (clearText) el.textContent = ''
      el.focus()
    }, 0) // after React has re-rendered the block
  }

  // Optimistic local update: mutate state immediately, then POST the op.
  // If the op fails we log the error but don't roll back (good enough for v1).
  async function sendOp(opType: string, payload: Record<string, unknown>) {
    try {
      await applyOperation(pageId, opType, payload)
    } catch (e) {
      console.error('op failed', opType, e)
    }
  }

  // --- handlers passed down to BlockComponent ---

  const handleContentChange = useCallback((blockId: string, text: string) => {
    // Local update is already reflected by contentEditable; just sync to server
    setBlocks(prev => prev.map(b => b.id === blockId ? { ...b, properties: { ...b.properties, text } } : b))
    sendOp('update_block_property', { block_id: blockId, property: 'text', value: text })
  }, [pageId])

  const handleEnter = useCallback((afterBlockId: string) => {
    const newId = uuidv4()
    // Position: find the afterBlock and insert just above the next block
    const idx = blocks.findIndex(b => b.id === afterBlockId)
    const afterPos  = blocks[idx]?.position ?? 0
    const beforePos = blocks[idx + 1]?.position ?? afterPos + 2000
    const newPos    = (afterPos + beforePos) / 2   // fractional indexing

    const newBlock: Block = {
      id: newId,
      page_id: pageId,
      type: 'paragraph',
      position: newPos,
      properties: { text: '' },
      parent_id: null,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    }

    // Insert into local state immediately (optimistic)
    setBlocks(prev => {
      const next = [...prev]
      next.splice(idx + 1, 0, newBlock)
      return next
    })

    sendOp('insert_block', {
      block_id: newId,
      type: 'paragraph',
      position: newPos,
      properties: { text: '' },
      parent_id: null,
    })

    focusBlock(newId)
  }, [blocks, pageId])

  const handleDelete = useCallback((blockId: string) => {
    if (blocks.length <= 1) return  // always keep at least one block
    setBlocks(prev => prev.filter(b => b.id !== blockId))
    sendOp('delete_block', { block_id: blockId })
  }, [blocks, pageId])

  // Slash-menu controller, fed every keystroke: "/" opens it, further typing
  // becomes the filter query, deleting back past the "/" closes it.
  const handleSlash = useCallback((blockId: string, text: string, rect: DOMRect) => {
    setSlash(prev => {
      if (prev?.blockId === blockId) {
        return text.startsWith('/') ? { ...prev, query: text.slice(1) } : null
      }
      if (text === '/') {
        return { blockId, position: { top: rect.bottom + 4, left: rect.left }, query: '' }
      }
      return prev
    })
  }, [])

  // Non-text property edits (todo checked, image url, …) — one generic path
  const handleSetProperty = useCallback((blockId: string, property: string, value: unknown) => {
    setBlocks(prev => prev.map(b => b.id === blockId ? { ...b, properties: { ...b.properties, [property]: value } } : b))
    sendOp('update_block_property', { block_id: blockId, property, value })
  }, [pageId])

  // --- drag and drop ---

  // Drop the dragged block into the hovered gap: compute a fractional position
  // between its new neighbors, update local order, emit ONE move_block op.
  function handleDrop() {
    if (dragId === null || dropGap === null) return
    const fromIdx = blocks.findIndex(b => b.id === dragId)
    if (fromIdx === -1) return
    // Dropping into the gap just before or just after itself = no move
    if (dropGap === fromIdx || dropGap === fromIdx + 1) return

    const dragged = blocks[fromIdx]
    const others  = blocks.filter(b => b.id !== dragId)
    // Gap index was measured against the full list — shift it left if the
    // dragged block sat before the gap (it's no longer in the array).
    const insertAt = dropGap > fromIdx ? dropGap - 1 : dropGap

    const prev = others[insertAt - 1]
    const next = others[insertAt]
    // Fractional indexing: midpoint between neighbors; only the moved block changes.
    const newPos =
      prev && next ? (prev.position + next.position) / 2
      : prev       ? prev.position + 1000
      : next       ? next.position - 1000
      : 1000

    const moved = { ...dragged, position: newPos }
    setBlocks([...others.slice(0, insertAt), moved, ...others.slice(insertAt)])

    sendOp('move_block', {
      block_id: dragId,
      new_parent_id: dragged.parent_id, // same parent — nesting comes later
      new_position: newPos,
    })
  }

  // When user picks a type from the slash menu, change the current block's type
  function handleSlashSelect(type: BlockType) {
    if (!slash) return
    const { blockId } = slash
    // Clear the "/" text and change the type
    setBlocks(prev => prev.map(b => b.id === blockId
      ? { ...b, type, properties: { ...b.properties, text: '' } }
      : b
    ))
    sendOp('update_block_property', { block_id: blockId, property: 'type', value: type })
    sendOp('update_block_property', { block_id: blockId, property: 'text', value: '' })
    setSlash(null)
    // Wipe the "/" from the DOM and put the cursor back in the block
    focusBlock(blockId, true)
  }

  return (
    <div style={styles.editor}>
      {blocks.map((block, i) => (
        <div
          key={block.id}
          data-block-id={block.id}
          className="block-row"
          style={{
            ...styles.blockWrapper,
            // Drop indicator: a 2px line drawn in the hovered gap.
            // boxShadow instead of border so the layout doesn't shift.
            boxShadow:
              dropGap === i                                ? 'inset 0 2px 0 #4a9eff'
              : dropGap === i + 1 && i === blocks.length - 1 ? 'inset 0 -2px 0 #4a9eff'
              : undefined,
          }}
          onDragOver={e => {
            if (!dragId) return
            e.preventDefault() // required — without it the browser forbids dropping
            const rect = e.currentTarget.getBoundingClientRect()
            // Above the block's midpoint = gap before it; below = gap after it.
            setDropGap(e.clientY < rect.top + rect.height / 2 ? i : i + 1)
          }}
          onDrop={e => { e.preventDefault(); handleDrop(); setDragId(null); setDropGap(null) }}
        >
          <span
            className="drag-handle"
            style={styles.dragHandle}
            draggable
            onDragStart={e => {
              e.dataTransfer.effectAllowed = 'move'
              setDragId(block.id)
            }}
            onDragEnd={() => { setDragId(null); setDropGap(null) }}
            title="Drag to move"
          >⠿</span>
          <BlockComponent
            block={block}
            index={i}
            onContentChange={handleContentChange}
            onEnter={handleEnter}
            onDelete={handleDelete}
            onSlash={handleSlash}
            onSetProperty={handleSetProperty}
          />
        </div>
      ))}

      {slash && (
        <SlashMenu
          query={slash.query}
          position={slash.position}
          onSelect={handleSlashSelect}
          onClose={() => setSlash(null)}
        />
      )}
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  // Width/padding come from the page's doc container (EditorPage) — the editor
  // itself is just the block list.
  editor:       { minHeight: 200 },
  blockWrapper: { position: 'relative' },
  dragHandle:   { position: 'absolute', left: -24, top: 4, cursor: 'grab', color: 'var(--text-faint)', fontSize: 14, userSelect: 'none', padding: '0 2px' },
}
