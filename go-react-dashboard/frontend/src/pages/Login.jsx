import React, { useState } from 'react'
import { useAuth } from '../context/AuthContext'
import './login.css'

export default function Login() {
  const { login } = useAuth()
  const [role, setRole] = useState('admin')
  const [userId, setUserId] = useState('')
  const [name, setName] = useState('')

  const onSubmit = (e) => {
    e.preventDefault()
    if (!userId || !name) return alert('Enter user ID and name')
    login(role, parseInt(userId), name)
  }

  return (
    <div className="login-container">
      <div className="login-card">
        <h2>Login</h2>
        <form onSubmit={onSubmit}>
          <div className="form-row">
            <label>Role:</label>
            <select value={role} onChange={(e) => setRole(e.target.value)}>
              <option value="admin">Admin</option>
              <option value="physician">Physician</option>
              <option value="patient">Patient</option>
            </select>
          </div>

          <div className="form-row">
            <label>User ID:</label>
            <input
              type="number"
              value={userId}
              onChange={(e) => setUserId(e.target.value)}
            />
          </div>

          <div className="form-row">
            <label>Name:</label>
            <input value={name} onChange={(e) => setName(e.target.value)} />
          </div>

          <button type="submit">Login</button>
        </form>
      </div>
    </div>
  )
}
