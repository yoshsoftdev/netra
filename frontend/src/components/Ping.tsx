import { useState } from 'react'

interface PingRequest {
  target: string
  count: number
  timeout: number
}

interface PingResponse {
  sent: number
  received: number
  loss: number
  min: number
  avg: number
  max: number
  raw: string
}

function Ping() {
  const [target, setTarget] = useState('8.8.8.8')
  const [count, setCount] = useState(4)
  const [timeout, setTimeout] = useState(10)
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<PingResponse | null>(null)
  const [error, setError] = useState<string | null>(null)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setError(null)
    setResult(null)

    try {
      const response = await fetch('/api/ping', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          target,
          count,
          timeout,
        } as PingRequest),
      })

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const data: PingResponse = await response.json()
      setResult(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'An error occurred')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="card">
      <h2>Ping Test</h2>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label htmlFor="ping-target">Target IP/Hostname</label>
          <input
            id="ping-target"
            type="text"
            value={target}
            onChange={(e) => setTarget(e.target.value)}
            placeholder="8.8.8.8"
            required
          />
        </div>
        <div className="form-group">
          <label htmlFor="ping-count">Count</label>
          <input
            id="ping-count"
            type="number"
            value={count}
            onChange={(e) => setCount(parseInt(e.target.value) || 4)}
            min="1"
            max="100"
            required
          />
        </div>
        <div className="form-group">
          <label htmlFor="ping-timeout">Timeout (seconds)</label>
          <input
            id="ping-timeout"
            type="number"
            value={timeout}
            onChange={(e) => setTimeout(parseInt(e.target.value) || 10)}
            min="1"
            max="60"
            required
          />
        </div>
        <button type="submit" className="button" disabled={loading}>
          {loading ? 'Testing...' : 'Execute Ping'}
        </button>
      </form>

      {error && <div className="error">Error: {error}</div>}

      {loading && <div className="loading">Running ping test...</div>}

      {result && (
        <div className="results">
          <h3>Results</h3>
          <div className="stats-grid">
            <div className="stat-item">
              <div className="stat-label">Sent</div>
              <div className="stat-value">{result.sent}</div>
            </div>
            <div className="stat-item">
              <div className="stat-label">Received</div>
              <div className="stat-value">{result.received}</div>
            </div>
            <div className="stat-item">
              <div className="stat-label">Loss</div>
              <div className="stat-value">{result.loss.toFixed(1)}%</div>
            </div>
            <div className="stat-item">
              <div className="stat-label">Min (ms)</div>
              <div className="stat-value">{result.min.toFixed(2)}</div>
            </div>
            <div className="stat-item">
              <div className="stat-label">Avg (ms)</div>
              <div className="stat-value">{result.avg.toFixed(2)}</div>
            </div>
            <div className="stat-item">
              <div className="stat-label">Max (ms)</div>
              <div className="stat-value">{result.max.toFixed(2)}</div>
            </div>
          </div>
          <details>
            <summary style={{ cursor: 'pointer', marginTop: '1rem', color: '#a1a1aa', fontSize: '0.875rem', fontWeight: '500' }}>
              Raw Output
            </summary>
            <div className="raw-output">{result.raw}</div>
          </details>
        </div>
      )}
    </div>
  )
}

export default Ping

