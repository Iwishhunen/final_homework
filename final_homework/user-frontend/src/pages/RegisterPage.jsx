import { useState } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import api from '../api/client'

export default function RegisterPage() {
  const [form, setForm] = useState({ username: '', phone: '', password: '' })
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const navigate = useNavigate()

  const submit = async (e) => {
    e.preventDefault()
    setError('')
    try {
      await api.post('/public/register', { ...form, role: 'candidate' })
      setSuccess('注册成功，正在跳转登录...')
      setTimeout(() => navigate('/login'), 1500)
    } catch (err) {
      setError(err.response?.data?.msg || '注册失败')
    }
  }

  return (
    <div className="auth-page">
      <form onSubmit={submit} className="auth-card">
        <h2>创建账号</h2>
        <p className="auth-sub">注册后即可投递心仪岗位</p>
        {error && <div className="alert alert-error">{error}</div>}
        {success && <div className="alert alert-success">{success}</div>}

        <div className="form-group">
          <label>用户名</label>
          <input value={form.username} onChange={e => setForm({ ...form, username: e.target.value })}
            placeholder="你的名字或昵称" required />
        </div>
        <div className="form-group">
          <label>手机号</label>
          <input value={form.phone} onChange={e => setForm({ ...form, phone: e.target.value })}
            placeholder="用于登录和接收通知" required />
        </div>
        <div className="form-group">
          <label>密码</label>
          <input type="password" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })}
            placeholder="建议字母+数字组合" required />
        </div>

        <button type="submit" className="btn btn-primary btn-lg">注 册</button>
        <p className="auth-links">已有账号？<Link to="/login">去登录</Link></p>
      </form>
    </div>
  )
}
