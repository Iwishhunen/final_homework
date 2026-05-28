import { useState } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import api from '../api/client'

export default function LoginPage() {
  const [form, setForm] = useState({ phone: '', password: '' })
  const [error, setError] = useState('')
  const navigate = useNavigate()

  const submit = async (e) => {
    e.preventDefault()
    setError('')
    try {
      const res = await api.post('/public/login', { ...form, role: 'candidate' })
      const { token, user_id, role, username } = res.data.data
      localStorage.setItem('user_token', token)
      localStorage.setItem('user_user_id', user_id)
      localStorage.setItem('user_role', role)
      localStorage.setItem('user_username', username || '')
      navigate('/jobs')
    } catch (err) {
      setError(err.response?.data?.msg || '登录失败')
    }
  }

  return (
    <div className="auth-page">
      <form onSubmit={submit} className="auth-card">
        <h2>欢迎回来</h2>
        <p className="auth-sub">登录你的求职账号</p>
        {error && <div className="alert alert-error">{error}</div>}

        <div className="form-group">
          <label>手机号</label>
          <input value={form.phone} onChange={e => setForm({ ...form, phone: e.target.value })}
            placeholder="请输入手机号" required />
        </div>
        <div className="form-group">
          <label>密码</label>
          <input type="password" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })}
            placeholder="请输入密码" required />
        </div>

        <button type="submit" className="btn btn-primary btn-lg">登 录</button>
        <p className="auth-links">还没有账号？<Link to="/register">立即注册</Link></p>
      </form>
    </div>
  )
}
