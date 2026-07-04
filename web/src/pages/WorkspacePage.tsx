import Sidebar from '../components/Sidebar'

// Workspace home: just the sidebar + an empty state.
// All workspace/page management lives in the Sidebar (shared with EditorPage).
export default function WorkspacePage() {
  return (
    <div style={styles.layout}>
      <Sidebar />
      <main style={styles.main}>
        <div style={styles.empty}>
          <p style={styles.emptyTitle}>No page open</p>
          <p style={styles.emptyHint}>Select a page in the sidebar, or create one with +</p>
        </div>
      </main>
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  layout:     { display: 'flex', height: '100vh', overflow: 'hidden' },
  main:       { flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center' },
  empty:      { textAlign: 'center' },
  emptyTitle: { fontSize: 18, fontWeight: 600, color: 'var(--text-secondary)', margin: 0 },
  emptyHint:  { fontSize: 14, color: 'var(--text-faint)', marginTop: 6 },
}
