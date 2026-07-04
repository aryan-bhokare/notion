import { useState, FormEvent } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import { register } from '../api/auth'

export default function RegisterPage() {
  const navigate = useNavigate()
  const [name, setName]         = useState('')
  const [email, setEmail]       = useState('')
  const [password, setPassword] = useState('')
  const [error, setError]       = useState('')
  const [loading, setLoading]   = useState(false)

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await register(email, password, name)
      navigate('/workspaces')
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Registration failed')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={styles.container}>
      <div style={styles.card}>
        <h1 style={styles.title}>Create account</h1>
        <form onSubmit={handleSubmit} style={styles.form}>
          <input style={styles.input} type="text" placeholder="Your name" value={name}
            onChange={e => setName(e.target.value)} required />
          <input style={styles.input} type="email" placeholder="Email" value={email}
            onChange={e => setEmail(e.target.value)} required />
          <input style={styles.input} type="password" placeholder="Password" value={password}
            onChange={e => setPassword(e.target.value)} required minLength={6} />
          {error && <p style={styles.error}>{error}</p>}
          <button style={styles.button} type="submit" disabled={loading}>
            {loading ? 'Creating…' : 'Create account'}
          </button>
        </form>
        <p style={styles.footer}>
          Already have an account? <Link to="/login">Sign in</Link>
        </p>
      </div>
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  container: { display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100vh', background: '#f7f7f5' },
  card:      { background: '#fff', borderRadius: 8, padding: '2rem', width: 340, boxShadow: '0 1px 6px rgba(0,0,0,.1)' },
  title:     { margin: '0 0 1.5rem', fontSize: 24, fontWeight: 700 },
  form:      { display: 'flex', flexDirection: 'column', gap: '0.75rem' },
  input:     { padding: '0.6rem 0.8rem', border: '1px solid #e0e0e0', borderRadius: 4, fontSize: 14, outline: 'none' },
  error:     { color: '#e03e3e', fontSize: 13, margin: 0 },
  button:    { padding: '0.7rem', background: '#000', color: '#fff', border: 'none', borderRadius: 4, fontSize: 14, cursor: 'pointer', fontWeight: 600 },
  footer:    { textAlign: 'center', fontSize: 13, marginTop: '1rem', color: '#666' },
}
