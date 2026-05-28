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
      await api.post('/public/register', { ...form, role: 'hr' })
      setSuccess('注册成功，正在跳转...')
      setTimeout(() => navigate('/login'), 1500)
    } catch (err) {
      setError(err.response?.data?.msg || '注册失败')
    }
  }

  const style = { width: '100%', padding: '9px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 14, outline: 'none' }
  const labelStyle = { display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }

  return (
    <div className="auth-page">
      <form onSubmit={submit} className="auth-card">
        <h2>HR 注册</h2>
        <p className="auth-sub">创建你的招聘管理账号</p>
        {error && <div className="alert alert-error">{error}</div>}
        {success && <div className="alert alert-success">{success}</div>}

        <div style={{ marginBottom: 16 }}>
          <label style={labelStyle}>用户名</label>
          <input value={form.username} onChange={e => setForm({ ...form, username: e.target.value })}
            placeholder="你的名字或昵称" required style={style} />
        </div>
        <div style={{ marginBottom: 16 }}>
          <label style={labelStyle}>手机号</label>
          <input value={form.phone} onChange={e => setForm({ ...form, phone: e.target.value })}
            placeholder="用于登录和接收通知" required style={style} />
        </div>
        <div style={{ marginBottom: 20 }}>
          <label style={labelStyle}>密码</label>
          <input type="password" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })}
            placeholder="建议使用字母+数字组合" required style={style} />
        </div>

        <button type="submit" className="btn btn-primary btn-lg" style={{ width: '100%' }}>注 册</button>
        <p className="auth-links">已有账号？<Link to="/login">去登录</Link></p>
      </form>
    </div>
  )
}
