import { useRef, KeyboardEvent, useState } from 'react'
import type { Block, BlockType } from '../../types'

interface Props {
  block: Block
  index: number
  // Called when user finishes editing — sends update_block_property op
  onContentChange: (blockId: string, text: string) => void
  // Called when user presses Enter at end of block — inserts new paragraph after
  onEnter: (afterBlockId: string) => void
  // Called when user presses Backspace on empty block
  onDelete: (blockId: string) => void
  // Called when user types "/" at start — triggers slash menu
  onSlash: (blockId: string, rect: DOMRect) => void
  // Called when todo checkbox is toggled
  onToggleTodo: (blockId: string, checked: boolean) => void
}

export default function BlockComponent({
  block, onContentChange, onEnter, onDelete, onSlash, onToggleTodo
}: Props) {
  // Track slash-typing state locally — we don't need this in global state
  const ref = useRef<HTMLElement>(null)
  const [localText, setLocalText] = useState(block.properties.text ?? '')

  function handleKeyDown(e: KeyboardEvent<HTMLElement>) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      // Flush current text before creating the next block
      onContentChange(block.id, ref.current?.textContent ?? '')
      onEnter(block.id)
    }
    if (e.key === 'Backspace') {
      const text = ref.current?.textContent ?? ''
      if (text === '') {
        e.preventDefault()
        onDelete(block.id)
      }
    }
  }

  function handleInput() {
    const text = ref.current?.textContent ?? ''
    setLocalText(text)
    // Detect "/" as the first character → show slash menu
    if (text === '/') {
      const rect = ref.current!.getBoundingClientRect()
      onSlash(block.id, rect)
    }
  }

  function handleBlur() {
    onContentChange(block.id, ref.current?.textContent ?? '')
  }

  // Render the block as the appropriate HTML element based on its type.
  // All editable blocks use contentEditable for inline editing.
  switch (block.type) {
    case 'heading_1':
      return <h1 ref={ref as React.RefObject<HTMLHeadingElement>} contentEditable suppressContentEditableWarning
        style={styles.h1} onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
        dangerouslySetInnerHTML={{ __html: localText }} />

    case 'heading_2':
      return <h2 ref={ref as React.RefObject<HTMLHeadingElement>} contentEditable suppressContentEditableWarning
        style={styles.h2} onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
        dangerouslySetInnerHTML={{ __html: localText }} />

    case 'heading_3':
      return <h3 ref={ref as React.RefObject<HTMLHeadingElement>} contentEditable suppressContentEditableWarning
        style={styles.h3} onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
        dangerouslySetInnerHTML={{ __html: localText }} />

    case 'bulleted_list':
      return (
        <div style={styles.listItem}>
          <span style={styles.bullet}>•</span>
          <span ref={ref as React.RefObject<HTMLSpanElement>} contentEditable suppressContentEditableWarning
            style={styles.listText} onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
            dangerouslySetInnerHTML={{ __html: localText }} />
        </div>
      )

    case 'numbered_list':
      return (
        <div style={styles.listItem}>
          <span style={styles.bullet}>{block.properties.number ?? 1}.</span>
          <span ref={ref as React.RefObject<HTMLSpanElement>} contentEditable suppressContentEditableWarning
            style={styles.listText} onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
            dangerouslySetInnerHTML={{ __html: localText }} />
        </div>
      )

    case 'todo':
      return (
        <div style={styles.listItem}>
          <input type="checkbox" checked={!!block.properties.checked}
            onChange={e => onToggleTodo(block.id, e.target.checked)} style={{ marginTop: 3 }} />
          <span ref={ref as React.RefObject<HTMLSpanElement>} contentEditable suppressContentEditableWarning
            style={{ ...styles.listText, textDecoration: block.properties.checked ? 'line-through' : 'none', color: block.properties.checked ? '#aaa' : 'inherit' }}
            onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
            dangerouslySetInnerHTML={{ __html: localText }} />
        </div>
      )

    case 'quote':
      return <blockquote ref={ref as React.RefObject<HTMLQuoteElement>} contentEditable suppressContentEditableWarning
        style={styles.quote} onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
        dangerouslySetInnerHTML={{ __html: localText }} />

    case 'code':
      return <pre style={styles.codePre}>
        <code ref={ref as React.RefObject<HTMLElement>} contentEditable suppressContentEditableWarning
          style={styles.codeText} onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
          dangerouslySetInnerHTML={{ __html: localText }} />
      </pre>

    case 'divider':
      return <hr style={styles.divider} />

    default: // paragraph
      return <p ref={ref as React.RefObject<HTMLParagraphElement>} contentEditable suppressContentEditableWarning
        style={styles.paragraph} onKeyDown={handleKeyDown} onInput={handleInput} onBlur={handleBlur}
        dangerouslySetInnerHTML={{ __html: localText }}
        data-placeholder="Type '/' for commands…" />
  }
}

const styles: Record<string, React.CSSProperties> = {
  h1:        { fontSize: 32, fontWeight: 700, margin: '0.5rem 0', outline: 'none', minHeight: '1.3em' },
  h2:        { fontSize: 24, fontWeight: 600, margin: '0.4rem 0', outline: 'none', minHeight: '1.3em' },
  h3:        { fontSize: 18, fontWeight: 600, margin: '0.3rem 0', outline: 'none', minHeight: '1.3em' },
  paragraph: { fontSize: 16, margin: '0.15rem 0', outline: 'none', minHeight: '1.5em', lineHeight: 1.6 },
  listItem:  { display: 'flex', gap: '0.5rem', alignItems: 'flex-start', margin: '0.15rem 0' },
  bullet:    { minWidth: 20, fontSize: 16, lineHeight: 1.6, userSelect: 'none' },
  listText:  { flex: 1, fontSize: 16, outline: 'none', minHeight: '1.5em', lineHeight: 1.6 },
  quote:     { borderLeft: '3px solid #aaa', paddingLeft: '1rem', margin: '0.3rem 0', color: '#555', outline: 'none', minHeight: '1.5em', fontStyle: 'italic' },
  codePre:   { background: '#f5f5f5', borderRadius: 4, padding: '0.75rem 1rem', margin: '0.3rem 0', overflowX: 'auto' },
  codeText:  { fontFamily: 'monospace', fontSize: 14, outline: 'none', display: 'block', minHeight: '1.2em' },
  divider:   { border: 'none', borderTop: '1px solid #e0e0e0', margin: '0.75rem 0' },
}
