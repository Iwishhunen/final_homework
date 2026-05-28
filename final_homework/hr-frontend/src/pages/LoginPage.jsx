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
      const res = await api.post('/public/login', { ...form, role: 'hr' })
      const { token, user_id, role, username } = res.data.data
      localStorage.setItem('hr_token', token)
      localStorage.setItem('hr_user_id', user_id)
      localStorage.setItem('hr_role', role)
      localStorage.setItem('hr_username', username || '')
      navigate('/jobs')
    } catch (err) {
      setError(err.response?.data?.msg || '登录失败')
    }
  }

  return (
    <div className="auth-page">
      <form onSubmit={submit} className="auth-card">
        <h2>HR 登录</h2>
        <p className="auth-sub">欢迎回到智能招聘管理平台</p>
        {error && <div className="alert alert-error">{error}</div>}

        <div style={{ marginBottom: 16 }}>
          <label style={{ display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }}>手机号</label>
          <input value={form.phone} onChange={e => setForm({ ...form, phone: e.target.value })}
            placeholder="请输入手机号" required
            style={{ width: '100%', padding: '9px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 14, outline: 'none' }}
          />
        </div>
        <div style={{ marginBottom: 20 }}>
          <label style={{ display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }}>密码</label>
          <input type="password" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })}
            placeholder="请输入密码" required
            style={{ width: '100%', padding: '9px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 14, outline: 'none' }}
          />
        </div>

        <button type="submit" className="btn btn-primary btn-lg" style={{ width: '100%' }}>登 录</button>
        <p className="auth-links">还没有账号？<Link to="/register">立即注册</Link></p>
      </form>
    </div>
  )
}
