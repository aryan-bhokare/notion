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

  // --- helpers ---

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

    // Focus the new block after React re-renders
    setTimeout(() => {
      const el = document.querySelector(`[data-block-id="${newId}"]`) as HTMLElement
      el?.focus()
    }, 0)
  }, [blocks, pageId])

  const handleDelete = useCallback((blockId: string) => {
    if (blocks.length <= 1) return  // always keep at least one block
    setBlocks(prev => prev.filter(b => b.id !== blockId))
    sendOp('delete_block', { block_id: blockId })
  }, [blocks, pageId])

  const handleSlash = useCallback((blockId: string, rect: DOMRect) => {
    setSlash({ blockId, position: { top: rect.bottom + 4, left: rect.left }, query: '' })
  }, [])

  const handleToggleTodo = useCallback((blockId: string, checked: boolean) => {
    setBlocks(prev => prev.map(b => b.id === blockId ? { ...b, properties: { ...b.properties, checked } } : b))
    sendOp('update_block_property', { block_id: blockId, property: 'checked', value: checked })
  }, [pageId])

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
    // Re-focus the block
    setTimeout(() => {
      const el = document.querySelector(`[data-block-id="${blockId}"]`) as HTMLElement
      el?.focus()
    }, 0)
  }

  return (
    <div style={styles.editor}>
      {blocks.map((block, i) => (
        <div key={block.id} data-block-id={block.id} style={styles.blockWrapper}>
          <BlockComponent
            block={block}
            index={i}
            onContentChange={handleContentChange}
            onEnter={handleEnter}
            onDelete={handleDelete}
            onSlash={handleSlash}
            onToggleTodo={handleToggleTodo}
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
  editor:       { maxWidth: 720, margin: '0 auto', padding: '3rem 2rem', minHeight: '100%' },
  blockWrapper: { position: 'relative' },
}
