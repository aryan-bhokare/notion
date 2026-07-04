import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { listWorkspaces, createWorkspace, listPages, createPage, deletePage } from '../api/pages'
import { clearAuth, getUser } from '../store/auth'
import { getTheme, toggleTheme, Theme } from '../theme'
import type { Workspace, Page } from '../types'

// Remember which workspace is open across navigations/reloads.
const ACTIVE_WS_KEY = 'notion_active_ws'

interface Props {
  // The page currently open in the editor (highlighted in the list).
  currentPageId?: string
}

// The persistent left sidebar — workspaces, pages, new-page, theme, logout.
// Self-contained: fetches its own data so any screen can mount it.
export default function Sidebar({ currentPageId }: Props) {
  const navigate = useNavigate()
  const [workspaces, setWorkspaces] = useState<Workspace[]>([])
  const [activeWs, setActiveWs]     = useState<Workspace | null>(null)
  const [pages, setPages]           = useState<Page[]>([])
  const [newWsName, setNewWsName]   = useState('')
  const [showWsInput, setShowWsInput] = useState(false)
  const [theme, setTheme]           = useState<Theme>(getTheme())
  const [error, setError]           = useState('')

  useEffect(() => {
    listWorkspaces()
      .then(ws => {
        setWorkspaces(ws)
        // Restore the last-open workspace, else default to the first one
        const remembered = ws.find(w => w.id === localStorage.getItem(ACTIVE_WS_KEY))
        if (remembered || ws.length > 0) selectWorkspace(remembered ?? ws[0])
      })
      .catch(() => setError('Failed to load workspaces'))
  }, [])

  async function selectWorkspace(ws: Workspace) {
    setActiveWs(ws)
    localStorage.setItem(ACTIVE_WS_KEY, ws.id)
    try {
      setPages(await listPages(ws.id))
    } catch {
      setError('Failed to load pages')
    }
  }

  async function handleCreateWorkspace() {
    if (!newWsName.trim()) return
    try {
      const ws = await createWorkspace(newWsName.trim())
      setWorkspaces(prev => [...prev, ws])
      setNewWsName('')
      setShowWsInput(false)
      selectWorkspace(ws)
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to create workspace')
    }
  }

  async function handleCreatePage() {
    if (!activeWs) return
    try {
      // Create untitled and jump straight in — naming comes later, like Notion
      const page = await createPage(activeWs.id, 'Untitled')
      setPages(prev => [...prev, page])
      navigate(`/pages/${page.id}`)
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to create page')
    }
  }

  async function handleDeletePage(pageId: string) {
    await deletePage(pageId)
    setPages(prev => prev.filter(p => p.id !== pageId))
    // Deleting the page you're looking at → back to the workspace home
    if (pageId === currentPageId) navigate('/workspaces')
  }

  function handleLogout() {
    clearAuth()
    navigate('/login')
  }

  const user = getUser()

  return (
    <aside style={styles.sidebar}>
      {/* Header: user + actions */}
      <div style={styles.header}>
        <span style={styles.userName}>{user?.name ?? 'Notion'}</span>
        <div style={{ display: 'flex', gap: 2 }}>
          <button className="side-item" style={styles.iconBtn} title="Toggle dark mode"
            onClick={() => setTheme(toggleTheme())}>
            {theme === 'dark' ? '☀️' : '🌙'}
          </button>
          <button className="side-item" style={styles.iconBtn} title="Log out" onClick={handleLogout}>
            ⏻
          </button>
        </div>
      </div>

      {/* Workspace switcher */}
      <div style={styles.section}>
        <div style={styles.sectionHead}>
          <span style={styles.sectionLabel}>Workspaces</span>
          <button className="side-item" style={styles.iconBtn} title="New workspace"
            onClick={() => setShowWsInput(v => !v)}>+</button>
        </div>
        {workspaces.map(ws => (
          <button
            key={ws.id}
            className="side-item"
            style={{ ...styles.item, ...(activeWs?.id === ws.id ? styles.itemActive : {}) }}
            onClick={() => selectWorkspace(ws)}
          >
            <span style={styles.itemIcon}>🗂</span> {ws.name}
          </button>
        ))}
        {showWsInput && (
          <input
            style={styles.input} autoFocus placeholder="Workspace name…" value={newWsName}
            onChange={e => setNewWsName(e.target.value)}
            onKeyDown={e => e.key === 'Enter' && handleCreateWorkspace()}
            onBlur={() => setShowWsInput(false)}
          />
        )}
      </div>

      {/* Pages of the active workspace */}
      {activeWs && (
        <div style={{ ...styles.section, flex: 1, overflowY: 'auto' }}>
          <div style={styles.sectionHead}>
            <span style={styles.sectionLabel}>Pages</span>
            <button className="side-item" style={styles.iconBtn} title="New page"
              onClick={handleCreatePage}>+</button>
          </div>
          {pages.map(p => (
            <div key={p.id} className="page-row" style={styles.pageRow}>
              <button
                className="side-item"
                style={{ ...styles.item, ...(p.id === currentPageId ? styles.itemActive : {}) }}
                onClick={() => navigate(`/pages/${p.id}`)}
              >
                <span style={styles.itemIcon}>📄</span>
                <span style={styles.itemText}>{p.title}</span>
              </button>
              <button className="side-item row-action" style={styles.rowAction} title="Delete page"
                onClick={() => handleDeletePage(p.id)}>×</button>
            </div>
          ))}
          {pages.length === 0 && <p style={styles.hint}>No pages yet</p>}
        </div>
      )}

      {error && <p style={styles.error}>{error}</p>}
    </aside>
  )
}

const styles: Record<string, React.CSSProperties> = {
  sidebar:      { width: 244, minWidth: 244, height: '100vh', background: 'var(--bg-sidebar)', borderRight: '1px solid var(--border)', display: 'flex', flexDirection: 'column', padding: '0.5rem', boxSizing: 'border-box', fontSize: 14 },
  header:       { display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0.35rem 0.5rem', marginBottom: '0.5rem' },
  userName:     { fontWeight: 600, fontSize: 14, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' },
  iconBtn:      { border: 'none', background: 'none', cursor: 'pointer', fontSize: 13, borderRadius: 4, padding: '2px 6px', color: 'var(--text-secondary)', lineHeight: 1.4 },
  section:      { marginTop: '0.5rem' },
  sectionHead:  { display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0 0.5rem', marginBottom: 2 },
  sectionLabel: { fontSize: 11, fontWeight: 600, color: 'var(--text-faint)', letterSpacing: '0.03em', textTransform: 'uppercase' },
  item:         { display: 'flex', alignItems: 'center', gap: 6, width: '100%', textAlign: 'left', padding: '0.3rem 0.5rem', borderRadius: 4, border: 'none', background: 'none', cursor: 'pointer', fontSize: 14, color: 'var(--text)', minWidth: 0 },
  itemActive:   { background: 'var(--bg-active)', fontWeight: 600 },
  itemIcon:     { fontSize: 14, flexShrink: 0 },
  itemText:     { overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' },
  pageRow:      { display: 'flex', alignItems: 'center', gap: 2 },
  rowAction:    { border: 'none', background: 'none', cursor: 'pointer', color: 'var(--text-faint)', fontSize: 16, lineHeight: 1, borderRadius: 4, padding: '2px 6px', flexShrink: 0 },
  input:        { margin: '0.25rem 0.5rem', padding: '0.35rem 0.5rem', fontSize: 13, border: '1px solid var(--border)', borderRadius: 4, outline: 'none', background: 'var(--bg)', color: 'var(--text)', width: 'calc(100% - 1rem)', boxSizing: 'border-box' },
  hint:         { fontSize: 13, color: 'var(--text-faint)', padding: '0.25rem 0.5rem', margin: 0 },
  error:        { color: 'var(--danger)', fontSize: 12, padding: '0.5rem' },
}
