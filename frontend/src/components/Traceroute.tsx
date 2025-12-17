import { useState } from 'react'

interface TracerouteRequest {
  target: string
}

interface Hop {
  hop: number
  ip: string
  time_ms: number
}

interface TracerouteResponse {
  hops: Hop[]
  raw: string
}

function Traceroute() {
  const [target, setTarget] = useState('8.8.8.8')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<TracerouteResponse | null>(null)
  const [error, setError] = useState<string | null>(null)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setError(null)
    setResult(null)

    try {
      const response = await fetch('/api/traceroute', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          target,
        } as TracerouteRequest),
      })

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const data: TracerouteResponse = await response.json()
      // Ensure hops is always an array
      setResult({
        hops: data.hops || [],
        raw: data.raw || '',
      })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'An error occurred')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="card">
      <h2>Traceroute Test</h2>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label htmlFor="traceroute-target">Target IP/Hostname</label>
          <input
            id="traceroute-target"
            type="text"
            value={target}
            onChange={(e) => setTarget(e.target.value)}
            placeholder="8.8.8.8"
            required
          />
        </div>
        <button type="submit" className="button" disabled={loading}>
          {loading ? 'Tracing...' : 'Execute Traceroute'}
        </button>
      </form>

      {error && <div className="error">Error: {error}</div>}

      {loading && <div className="loading">Running traceroute...</div>}

      {result && (
        <div className="results">
          <h3>Results</h3>
          {result.hops && result.hops.length > 0 ? (
            <ul className="hops-list">
              {result.hops.map((hop) => (
                <li key={hop.hop} className="hop-item">
                  <span className="hop-number">{hop.hop}</span>
                  <span className="hop-ip">{hop.ip}</span>
                  <span className="hop-time">{hop.time_ms.toFixed(2)} ms</span>
                </li>
              ))}
            </ul>
          ) : (
            <div style={{ color: '#a1a1aa', padding: '1rem', textAlign: 'center', fontStyle: 'italic' }}>
              No hops found. Check raw output for details.
            </div>
          )}
          <details>
            <summary style={{ cursor: 'pointer', marginTop: '1rem', color: '#a1a1aa', fontSize: '0.875rem', fontWeight: '500' }}>
              Raw Output
            </summary>
            <div className="raw-output">{result.raw || 'No output available'}</div>
          </details>
        </div>
      )}
    </div>
  )
}

export default Traceroute

