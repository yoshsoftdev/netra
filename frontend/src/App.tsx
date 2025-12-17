import Ping from './components/Ping'
import Traceroute from './components/Traceroute'
import './App.css'

function App() {
  return (
    <div className="app">
      <div className="container">
        <div className="header">
          <h1>Network Diagnostics</h1>
          <p>Analyze network connectivity and trace packet routes in real-time</p>
        </div>
        <div className="content">
          <Ping />
          <Traceroute />
        </div>
      </div>
    </div>
  )
}

export default App

