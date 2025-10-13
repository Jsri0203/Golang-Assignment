import React, { useState } from 'react'
import { useAuth } from './context/AuthContext'
import Login from './pages/Login'
import TopDrugs from './pages/TopDrugs'

export default function App() {
  const { user } = useAuth()
  const [screen] = useState('topdrugs')

  if (!user) return <Login />

  return (
    <div className="app" style={{ fontFamily: 'sans-serif', padding: 20 }}>
      <header style={{ display: 'flex', justifyContent: 'space-between' }}>
        <h2>Healthcare Dashboard</h2>
        <div>
          <strong>{user.name}</strong> ({user.role})
        </div>
      </header>
      <hr />
      {screen === 'topdrugs' && <TopDrugs />}
    </div>
  )
}
