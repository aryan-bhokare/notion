import { useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { getPage } from '../api/pages'
import { applyOperation } from '../api/operations'
import Editor from '../components/editor/Editor'
import type { Block, Page } from '../types'
import { v4 as uuidv4 } from 'uuid'

export default function EditorPage() {
  const { pageId }    = useParams<{ pageId: string }>()
  const navigate      = useNavigate()
  const [page, setPage]   = useState<Page | null>(null)
  const [blocks, setBlocks] = useState<Block[]>([])
  const [error, setError]   = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!pageId) return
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

  if (loading) return <div style={styles.loading}>Loading…</div>
  if (error)   return <div style={styles.error}>{error}</div>
  if (!page || !pageId) return null

  return (
    <div style={styles.layout}>
      <header style={styles.header}>
        <button style={styles.back} onClick={() => navigate('/workspaces')}>← Back</button>
        <h2 style={styles.title}>{page.title}</h2>
      </header>
      <main style={styles.main}>
        <Editor pageId={pageId} initialBlocks={blocks} />
      </main>
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  layout:  { display: 'flex', flexDirection: 'column', height: '100vh', fontFamily: 'system-ui, sans-serif' },
  header:  { display: 'flex', alignItems: 'center', gap: '1rem', padding: '0.75rem 2rem', borderBottom: '1px solid #e0e0e0', background: '#fff' },
  back:    { background: 'none', border: 'none', cursor: 'pointer', fontSize: 14, color: '#666' },
  title:   { margin: 0, fontSize: 18, fontWeight: 600 },
  main:    { flex: 1, overflowY: 'auto', background: '#fff' },
  loading: { padding: '4rem', textAlign: 'center', color: '#999' },
  error:   { padding: '4rem', textAlign: 'center', color: '#e03e3e' },
}
