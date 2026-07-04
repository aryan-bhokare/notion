import { useEffect, useMemo, useRef, useState } from 'react'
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
  { label: 'Image',       description: 'Upload a picture',       type: 'image' },
  { label: 'Callout',     description: '💡 Highlighted note',    type: 'callout' },
  { label: 'Toggle',      description: 'Collapsible block',      type: 'toggle' },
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
  // Which item ↑/↓ has highlighted (Enter picks it)
  const [selected, setSelected] = useState(0)

  // Filter items by the query (case-insensitive)
  const filtered = useMemo(() => MENU_ITEMS.filter(item =>
    item.label.toLowerCase().includes(query.toLowerCase()) ||
    item.type.toLowerCase().includes(query.toLowerCase())
  ), [query])

  // Typing changes the matches — jump the highlight back to the best (first) one
  useEffect(() => setSelected(0), [query])

  // Close on outside click
  useEffect(() => {
    function handleClick(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) onClose()
    }
    document.addEventListener('mousedown', handleClick)
    return () => document.removeEventListener('mousedown', handleClick)
  }, [onClose])

  // Keyboard: focus stays in the contentEditable while the menu is open, so we
  // listen on document in the CAPTURE phase — that runs before React's own
  // handlers, letting stopPropagation keep Enter from also inserting a block.
  useEffect(() => {
    function handleKey(e: KeyboardEvent) {
      if (filtered.length === 0) return // nothing to pick — let keys through
      switch (e.key) {
        case 'ArrowDown':
          e.preventDefault()
          setSelected(s => Math.min(s + 1, filtered.length - 1))
          break
        case 'ArrowUp':
          e.preventDefault()
          setSelected(s => Math.max(s - 1, 0))
          break
        case 'Enter':
          e.preventDefault()
          e.stopPropagation()
          onSelect(filtered[selected].type)
          break
        case 'Escape':
          e.preventDefault()
          onClose()
          break
      }
    }
    document.addEventListener('keydown', handleKey, true)
    return () => document.removeEventListener('keydown', handleKey, true)
  }, [filtered, selected, onSelect, onClose])

  if (filtered.length === 0) return null

  return (
    <div ref={ref} style={{ ...styles.menu, top: position.top, left: position.left }}>
      {filtered.map((item, i) => (
        <button
          key={item.type}
          className="slash-item"
          style={{ ...styles.item, ...(i === selected ? styles.itemSelected : {}) }}
          onMouseDown={e => { e.preventDefault(); onSelect(item.type) }}
          onMouseEnter={() => setSelected(i)}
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
  menu:  { position: 'fixed', zIndex: 100, background: 'var(--bg-menu)', borderRadius: 6, boxShadow: 'var(--shadow-menu)', padding: '0.4rem 0', minWidth: 220, maxHeight: 300, overflowY: 'auto' },
  item:  { display: 'flex', flexDirection: 'column', alignItems: 'flex-start', width: '100%', padding: '0.45rem 0.9rem', background: 'none', border: 'none', cursor: 'pointer', textAlign: 'left', gap: 1 },
  itemSelected: { background: 'var(--bg-hover)' },
  label: { fontSize: 14, fontWeight: 500, color: 'var(--text)' },
  desc:  { fontSize: 12, color: 'var(--text-faint)' },
}
