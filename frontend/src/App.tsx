import { useEffect, useState } from 'react'
import './App.css'

function App() {
  const [status, setStatus] = useState('Loading...')

  useEffect(() => {
    fetch('http://localhost:8080/health')
      .then(response => response.json())
      .then(data => setStatus(data.message))
      .catch(err => setStatus('Error connecting to server'))
  }, [])

  return (
    <div className="App">
      <h1>Mesrop</h1>
      <p>Server status: {status}</p>
    </div>
  )
}

export default App
