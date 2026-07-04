import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { getPage } from '../api/pages'
import { applyOperation } from '../api/operations'
import Sidebar from '../components/Sidebar'
import Editor from '../components/editor/Editor'
import type { Block, Page } from '../types'
import { v4 as uuidv4 } from 'uuid'

export default function EditorPage() {
  const { pageId }    = useParams<{ pageId: string }>()
  const [page, setPage]   = useState<Page | null>(null)
  const [blocks, setBlocks] = useState<Block[]>([])
  const [error, setError]   = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!pageId) return
    setLoading(true) // reset when navigating page→page via the sidebar
    getPage(pageId)
      .then(data => {
        setPage(data.page)
        // If the page has no blocks yet, seed a starter paragraph so the editor
        // isn't empty — the block is created on the server too.
        if (data.blocks.length === 0) {
          const seedId = uuidv4()
          const seedBlock: Block = {
            id: seedId,
            page_id: pageId,
            type: 'paragraph',
            position: 1000,
            properties: { text: '' },
            parent_id: null,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString(),
          }
          setBlocks([seedBlock])
          applyOperation(pageId, 'insert_block', {
            block_id: seedId, type: 'paragraph', position: 1000,
            properties: { text: '' }, parent_id: null,
          }).catch(console.error)
        } else {
          // Sort by position ascending so the order matches the doc order
          setBlocks([...data.blocks].sort((a, b) => a.position - b.position))
        }
      })
      .catch(() => setError('Failed to load page'))
      .finally(() => setLoading(false))
  }, [pageId])

  return (
    <div style={styles.layout}>
      <Sidebar currentPageId={pageId} />
      <main style={styles.main}>
        {loading && <div style={styles.loading}>Loading…</div>}
        {error   && <div style={styles.errorBox}>{error}</div>}
        {!loading && !error && page && pageId && (
          <div style={styles.doc}>
            {/* Notion-style: the title is part of the document, not a header bar */}
            <h1 style={styles.title}>{page.title}</h1>
            {/* key forces a fresh Editor when switching pages via the sidebar —
                otherwise its internal blocks state would carry over */}
            <Editor key={pageId} pageId={pageId} initialBlocks={blocks} />
          </div>
        )}
      </main>
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  layout:   { display: 'flex', height: '100vh', overflow: 'hidden' },
  main:     { flex: 1, overflowY: 'auto' },
  doc:      { maxWidth: 720, margin: '0 auto', padding: '5rem 2rem 30vh' },
  title:    { fontSize: 40, fontWeight: 700, margin: '0 0 0.5rem', lineHeight: 1.2 },
  loading:  { padding: '4rem', textAlign: 'center', color: 'var(--text-faint)' },
  errorBox: { padding: '4rem', textAlign: 'center', color: 'var(--danger)' },
}
