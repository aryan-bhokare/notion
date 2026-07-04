import { useRef, useMemo, useState, useEffect, KeyboardEvent } from 'react'
import { uploadFile } from '../../api/uploads'
import type { Block } from '../../types'

interface Props {
  block: Block
  index: number
  // Called when user finishes editing — sends update_block_property op
  onContentChange: (blockId: string, text: string) => void
  // Called when user presses Enter at end of block — inserts new paragraph after
  onEnter: (afterBlockId: string) => void
  // Called when user presses Backspace on empty block
  onDelete: (blockId: string) => void
  // Called on every keystroke with the block's current text — the Editor uses
  // it to open ("/"), filter ("/head"), and close (slash deleted) the slash menu
  onSlash: (blockId: string, text: string, rect: DOMRect) => void
  // Called for non-text property edits (todo checked, image url, …) —
  // becomes an update_block_property op like everything else
  onSetProperty: (blockId: string, property: string, value: unknown) => void
}

// How long after the user stops typing before we sync text to the server.
// Blur and Enter still flush immediately — this only covers long typing sessions.
const TYPING_IDLE_MS = 600

export default function BlockComponent({
  block, onContentChange, onEnter, onDelete, onSlash, onSetProperty
}: Props) {
  const ref = useRef<HTMLElement>(null)
  // Toggle blocks fold/unfold locally — collapsed state is per-user UI, not document data.
  const [open, setOpen] = useState(true)
  // Debounce timer for idle-sync while typing.
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  // Image block: hidden file input + upload-in-flight flag
  const fileInput = useRef<HTMLInputElement>(null)
  const [uploading, setUploading] = useState(false)

  // The contentEditable is UNCONTROLLED while focused: the DOM owns the text and
  // we only read from it. We freeze the initial HTML so re-renders (e.g. after a
  // debounced sync updates parent state) never rewrite innerHTML under the cursor.
  // Recompute only on type change — that remounts the element anyway (new tag).
  const initialHtml = useMemo(() => String(block.properties.text ?? ''), [block.type])

  // Clear any pending debounce on unmount so we don't call into a dead ref.
  useEffect(() => () => { if (timer.current) clearTimeout(timer.current) }, [])

  function flush() {
    if (timer.current) { clearTimeout(timer.current); timer.current = null }
    onContentChange(block.id, ref.current?.textContent ?? '')
  }

  function handleKeyDown(e: KeyboardEvent<HTMLElement>) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      flush() // persist current text before creating the next block
      onEnter(block.id)
    }
    if (e.key === 'Backspace') {
      const text = ref.current?.textContent ?? ''
      if (text === '') {
        e.preventDefault()
        if (timer.current) { clearTimeout(timer.current); timer.current = null }
        onDelete(block.id)
      }
    }
  }

  function handleInput() {
    const text = ref.current?.textContent ?? ''
    onSlash(block.id, text, ref.current!.getBoundingClientRect())
    // Idle-debounced sync: without this, text typed for minutes without
    // blurring would never reach the server.
    if (timer.current) clearTimeout(timer.current)
    timer.current = setTimeout(flush, TYPING_IDLE_MS)
  }

  function handleBlur() {
    flush()
  }

  // Shared editable-element props — every text-bearing block uses these.
  const editable = {
    contentEditable: true,
    suppressContentEditableWarning: true,
    onKeyDown: handleKeyDown,
    onInput: handleInput,
    onBlur: handleBlur,
    dangerouslySetInnerHTML: { __html: initialHtml },
  }

  // Render the block as the appropriate HTML element based on its type.
  switch (block.type) {
    case 'heading_1':
      return <h1 ref={ref as React.RefObject<HTMLHeadingElement>} style={styles.h1} {...editable} />

    case 'heading_2':
      return <h2 ref={ref as React.RefObject<HTMLHeadingElement>} style={styles.h2} {...editable} />

    case 'heading_3':
      return <h3 ref={ref as React.RefObject<HTMLHeadingElement>} style={styles.h3} {...editable} />

    case 'bulleted_list':
      return (
        <div style={styles.listItem}>
          <span style={styles.bullet}>•</span>
          <span ref={ref as React.RefObject<HTMLSpanElement>} style={styles.listText} {...editable} />
        </div>
      )

    case 'numbered_list':
      return (
        <div style={styles.listItem}>
          <span style={styles.bullet}>{String(block.properties.number ?? 1)}.</span>
          <span ref={ref as React.RefObject<HTMLSpanElement>} style={styles.listText} {...editable} />
        </div>
      )

    case 'todo':
      return (
        <div style={styles.listItem}>
          <input type="checkbox" checked={!!block.properties.checked}
            onChange={e => onSetProperty(block.id, 'checked', e.target.checked)} style={{ marginTop: 3 }} />
          <span ref={ref as React.RefObject<HTMLSpanElement>}
            style={{ ...styles.listText, textDecoration: block.properties.checked ? 'line-through' : 'none', color: block.properties.checked ? 'var(--text-faint)' : 'inherit' }}
            {...editable} />
        </div>
      )

    case 'quote':
      return <blockquote ref={ref as React.RefObject<HTMLQuoteElement>} style={styles.quote} {...editable} />

    case 'code':
      return <pre style={styles.codePre}>
        <code ref={ref as React.RefObject<HTMLElement>} style={styles.codeText} {...editable} />
      </pre>

    case 'callout':
      return (
        <div style={styles.callout}>
          <span style={styles.calloutIcon}>💡</span>
          <span ref={ref as React.RefObject<HTMLSpanElement>} style={styles.listText} {...editable} />
        </div>
      )

    case 'toggle':
      return (
        <div style={styles.listItem}>
          {/* Fold arrow — children render once nesting lands; the state is ready. */}
          <button onClick={() => setOpen(o => !o)} style={styles.toggleArrow}>
            {open ? '▾' : '▸'}
          </button>
          <span ref={ref as React.RefObject<HTMLSpanElement>} style={styles.listText} {...editable} />
        </div>
      )

    case 'image': {
      const url = block.properties.url as string | undefined
      return (
        <div style={styles.imageWrap}>
          {url ? (
            <>
              <img src={url} style={styles.image} alt="" />
              {/* × appears on row hover (same CSS pattern as the drag handle) */}
              <button className="img-delete" style={styles.imageDelete} title="Remove image"
                onClick={() => onDelete(block.id)}>×</button>
            </>
          ) : (
            <button style={styles.imagePlaceholder} disabled={uploading}
              onClick={() => fileInput.current?.click()}>
              {uploading ? 'Uploading…' : '🖼  Add an image'}
            </button>
          )}
          <input ref={fileInput} type="file" accept="image/*" style={{ display: 'none' }}
            onChange={async e => {
              const file = e.target.files?.[0]
              if (!file) return
              setUploading(true)
              try {
                // Presigned flow: the file goes browser → MinIO, then we store
                // only the URL in the block via a normal property op.
                const fileURL = await uploadFile(file)
                onSetProperty(block.id, 'url', fileURL)
              } catch (err) {
                console.error('upload failed', err)
              } finally {
                setUploading(false)
              }
            }} />
        </div>
      )
    }

    case 'divider':
      return <hr style={styles.divider} />

    default: // paragraph
      return <p ref={ref as React.RefObject<HTMLParagraphElement>} style={styles.paragraph}
        data-placeholder="Type '/' for commands…" {...editable} />
  }
}

const styles: Record<string, React.CSSProperties> = {
  h1:          { fontSize: 32, fontWeight: 700, margin: '0.5rem 0', outline: 'none', minHeight: '1.3em' },
  h2:          { fontSize: 24, fontWeight: 600, margin: '0.4rem 0', outline: 'none', minHeight: '1.3em' },
  h3:          { fontSize: 18, fontWeight: 600, margin: '0.3rem 0', outline: 'none', minHeight: '1.3em' },
  paragraph:   { fontSize: 16, margin: '0.15rem 0', outline: 'none', minHeight: '1.5em', lineHeight: 1.6 },
  listItem:    { display: 'flex', gap: '0.5rem', alignItems: 'flex-start', margin: '0.15rem 0' },
  bullet:      { minWidth: 20, fontSize: 16, lineHeight: 1.6, userSelect: 'none' },
  listText:    { flex: 1, fontSize: 16, outline: 'none', minHeight: '1.5em', lineHeight: 1.6 },
  // Notion's quote: thick ink-colored bar, same text color as body (no italics)
  quote:       { borderLeft: '3px solid var(--text)', paddingLeft: '1rem', margin: '0.3rem 0', outline: 'none', minHeight: '1.5em' },
  codePre:     { background: 'var(--bg-code)', borderRadius: 4, padding: '0.75rem 1rem', margin: '0.3rem 0', overflowX: 'auto', border: '1px solid var(--border)' },
  codeText:    { fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace', fontSize: 14, outline: 'none', display: 'block', minHeight: '1.2em' },
  divider:     { border: 'none', borderTop: '1px solid var(--border)', margin: '0.75rem 0' },
  callout:     { display: 'flex', gap: '0.6rem', alignItems: 'flex-start', background: 'var(--bg-code)', borderRadius: 4, padding: '0.75rem 1rem', margin: '0.3rem 0' },
  imageWrap:        { position: 'relative', margin: '0.3rem 0' },
  image:            { maxWidth: '100%', borderRadius: 4, display: 'block' },
  imageDelete:      { position: 'absolute', top: 8, right: 8, border: 'none', borderRadius: 4, background: 'rgba(0,0,0,0.55)', color: '#fff', cursor: 'pointer', fontSize: 16, lineHeight: 1, padding: '4px 8px' },
  imagePlaceholder: { width: '100%', padding: '0.9rem 1rem', textAlign: 'left', background: 'var(--bg-code)', border: 'none', borderRadius: 4, cursor: 'pointer', fontSize: 14, color: 'var(--text-secondary)' },
  calloutIcon: { fontSize: 16, lineHeight: 1.6, userSelect: 'none' },
  toggleArrow: { background: 'none', border: 'none', padding: '2px 4px', cursor: 'pointer', fontSize: 12, lineHeight: 1.6, color: 'var(--text-secondary)', userSelect: 'none' },
}
