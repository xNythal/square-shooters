import { useState } from 'react'
import GameCanvas from './GameCanvas'

export default function App() {
  const [submitted, setSubmitted] = useState(false)
  const [password, setPassword] = useState('')
  const [username, setUsername] = useState('')

  if (!submitted) {
    return (
      <form onSubmit={() => setSubmitted(true)}>
        <input
          type='text'
          value={username}
          onChange={(e) => setUsername(e.target.value)}
          placeholder='Username'
        />
        <br />
        <input
          type='password'
          placeholder='Password'
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <br />
        <button type='submit'>Submit</button>
      </form>
    )
  }

  return <GameCanvas password={password} username={username} />
}
