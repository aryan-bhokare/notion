import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { listWorkspaces, createWorkspace, listPages, createPage, deletePage } from '../api/pages'
import { clearAuth } from '../store/auth'
import type { Workspace, Page } from '../types'

export default function WorkspacePage() {
  const navigate = useNavigate()
  const [workspaces, setWorkspaces] = useState<Workspace[]>([])
  const [activeWs, setActiveWs]     = useState<Workspace | null>(null)
  const [pages, setPages]           = useState<Page[]>([])
  const [newWsName, setNewWsName]   = useState('')
  const [newPageTitle, setNewPageTitle] = useState('')
  const [error, setError] = useState('')

  // Load workspaces on mount
  useEffect(() => {
    listWorkspaces()
      .then(ws => {
        setWorkspaces(ws)
        if (ws.length > 0) selectWorkspace(ws[0])
      })
      .catch(() => setError('Failed to load workspaces'))
  }, [])

  async function selectWorkspace(ws: Workspace) {
    setActiveWs(ws)
    const ps = await listPages(ws.id)
    setPages(ps)
  }

  async function handleCreateWorkspace() {
    if (!newWsName.trim()) return
    try {
      const ws = await createWorkspace(newWsName.trim())
      setWorkspaces(prev => [...prev, ws])
      setNewWsName('')
      selectWorkspace(ws)
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to create workspace')
    }
  }

  async function handleCreatePage() {
    if (!activeWs || !newPageTitle.trim()) return
    try {
      const page = await createPage(activeWs.id, newPageTitle.trim())
      setPages(prev => [...prev, page])
      setNewPageTitle('')
      navigate(`/pages/${page.id}`)
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to create page')
    }
  }

  async function handleDeletePage(pageId: string) {
    await deletePage(pageId)
    setPages(prev => prev.filter(p => p.id !== pageId))
  }

  function handleLogout() {
    clearAuth()
    navigate('/login')
  }

  return (
    <div style={styles.layout}>
      {/* Left sidebar */}
      <aside style={styles.sidebar}>
        <div style={styles.sidebarHeader}>
          <span style={styles.logo}>Notion</span>
          <button style={styles.logoutBtn} onClick={handleLogout}>Logout</button>
        </div>

        <div style={styles.section}>
          <p style={styles.sectionLabel}>WORKSPACES</p>
          {workspaces.map(ws => (
            <button
              key={ws.id}
              style={{ ...styles.wsBtn, ...(activeWs?.id === ws.id ? styles.wsBtnActive : {}) }}
              onClick={() => selectWorkspace(ws)}
            >
              {ws.name}
            </button>
          ))}
          <div style={styles.inlineCreate}>
            <input style={styles.smallInput} placeholder="New workspace…" value={newWsName}
              onChange={e => setNewWsName(e.target.value)}
              onKeyDown={e => e.key === 'Enter' && handleCreateWorkspace()} />
            <button style={styles.addBtn} onClick={handleCreateWorkspace}>+</button>
          </div>
        </div>

        {activeWs && (
          <div style={styles.section}>
            <p style={styles.sectionLabel}>PAGES</p>
            {pages.map(p => (
              <div key={p.id} style={styles.pageRow}>
                <button style={styles.pageBtn} onClick={() => navigate(`/pages/${p.id}`)}>
                  📄 {p.title}
                </button>
                <button style={styles.deleteBtn} onClick={() => handleDeletePage(p.id)}>×</button>
              </div>
            ))}
            <div style={styles.inlineCreate}>
              <input style={styles.smallInput} placeholder="New page…" value={newPageTitle}
                onChange={e => setNewPageTitle(e.target.value)}
                onKeyDown={e => e.key === 'Enter' && handleCreatePage()} />
              <button style={styles.addBtn} onClick={handleCreatePage}>+</button>
            </div>
          </div>
        )}

        {error && <p style={styles.error}>{error}</p>}
      </aside>

      {/* Main area */}
      <main style={styles.main}>
        <div style={styles.emptyState}>
          {activeWs
            ? pages.length === 0
              ? <p>No pages yet — create one in the sidebar</p>
              : <p>Select a page from the sidebar</p>
            : <p>Create a workspace to get started</p>
          }
        </div>
      </main>
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  layout:        { display: 'flex', height: '100vh', fontFamily: 'system-ui, sans-serif' },
  sidebar:       { width: 240, background: '#f7f7f5', borderRight: '1px solid #e0e0e0', display: 'flex', flexDirection: 'column', padding: '1rem 0.75rem', gap: '0.25rem', overflow: 'auto' },
  sidebarHeader: { display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '1rem' },
  logo:          { fontWeight: 700, fontSize: 18 },
  logoutBtn:     { fontSize: 12, color: '#666', background: 'none', border: 'none', cursor: 'pointer' },
  section:       { marginTop: '1rem' },
  sectionLabel:  { fontSize: 11, fontWeight: 600, color: '#999', letterSpacing: '0.05em', margin: '0 0 0.5rem' },
  wsBtn:         { display: 'block', width: '100%', textAlign: 'left', padding: '0.4rem 0.5rem', borderRadius: 4, border: 'none', background: 'none', cursor: 'pointer', fontSize: 14 },
  wsBtnActive:   { background: '#e9e9e7', fontWeight: 600 },
  pageRow:       { display: 'flex', alignItems: 'center', gap: 2 },
  pageBtn:       { flex: 1, textAlign: 'left', padding: '0.35rem 0.5rem', borderRadius: 4, border: 'none', background: 'none', cursor: 'pointer', fontSize: 13, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' },
  deleteBtn:     { border: 'none', background: 'none', cursor: 'pointer', color: '#bbb', fontSize: 16, lineHeight: 1 },
  inlineCreate:  { display: 'flex', gap: 4, marginTop: '0.4rem' },
  smallInput:    { flex: 1, fontSize: 13, padding: '0.3rem 0.5rem', border: '1px solid #e0e0e0', borderRadius: 4, outline: 'none' },
  addBtn:        { padding: '0.3rem 0.6rem', background: '#000', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer', fontSize: 16 },
  error:         { color: '#e03e3e', fontSize: 12, marginTop: '0.5rem' },
  main:          { flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#999' },
  emptyState:    { textAlign: 'center' },
}
