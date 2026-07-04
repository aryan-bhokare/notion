import { useEffect, useRef } from 'react'
import type { BlockType } from '../../types'

interface MenuItem {
  label: string
  description: string
  type: BlockType
}

// The slash menu lets users type "/" to pick a block type.
// We only expose the types the backend supports.
const MENU_ITEMS: MenuItem[] = [
  { label: 'Text',        description: 'Plain paragraph',        type: 'paragraph' },
  { label: 'Heading 1',   description: 'Large section heading',  type: 'heading_1' },
  { label: 'Heading 2',   description: 'Medium heading',         type: 'heading_2' },
  { label: 'Heading 3',   description: 'Small heading',          type: 'heading_3' },
  { label: 'Bulleted list', description: '• List item',          type: 'bulleted_list' },
  { label: 'Numbered list', description: '1. List item',         type: 'numbered_list' },
  { label: 'To-do',       description: 'Checkbox task',          type: 'todo' },
  { label: 'Quote',       description: 'Blockquote',             type: 'quote' },
  { label: 'Code',        description: 'Code block',             type: 'code' },
  { label: 'Divider',     description: 'Horizontal rule',        type: 'divider' },
]

interface Props {
  query: string          // text typed after /
  position: { top: number; left: number }
  onSelect: (type: BlockType) => void
  onClose: () => void
}

export default function SlashMenu({ query, position, onSelect, onClose }: Props) {
  const ref = useRef<HTMLDivElement>(null)

  // Filter items by the query (case-insensitive)
  const filtered = MENU_ITEMS.filter(item =>
    item.label.toLowerCase().includes(query.toLowerCase()) ||
    item.type.toLowerCase().includes(query.toLowerCase())
  )

  // Close on outside click
  useEffect(() => {
    function handleClick(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) onClose()
    }
    document.addEventListener('mousedown', handleClick)
    return () => document.removeEventListener('mousedown', handleClick)
  }, [onClose])

  if (filtered.length === 0) return null

  return (
    <div ref={ref} style={{ ...styles.menu, top: position.top, left: position.left }}>
      {filtered.map(item => (
        <button
          key={item.type}
          style={styles.item}
          onMouseDown={e => { e.preventDefault(); onSelect(item.type) }}
          // mousedown + preventDefault keeps focus on the editor contenteditable
        >
          <span style={styles.label}>{item.label}</span>
          <span style={styles.desc}>{item.description}</span>
        </button>
      ))}
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  menu:  { position: 'fixed', zIndex: 100, background: '#fff', border: '1px solid #e0e0e0', borderRadius: 6, boxShadow: '0 4px 16px rgba(0,0,0,.12)', padding: '0.4rem 0', minWidth: 220, maxHeight: 300, overflowY: 'auto' },
  item:  { display: 'flex', flexDirection: 'column', alignItems: 'flex-start', width: '100%', padding: '0.45rem 0.9rem', background: 'none', border: 'none', cursor: 'pointer', textAlign: 'left', gap: 1 },
  label: { fontSize: 14, fontWeight: 500 },
  desc:  { fontSize: 12, color: '#999' },
}
