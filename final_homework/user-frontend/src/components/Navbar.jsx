import { useState } from 'react'
import { Link, useNavigate, useLocation } from 'react-router-dom'
import api from '../api/client'

export default function Navbar() {
  const token = localStorage.getItem('user_token')
  const role = localStorage.getItem('user_role')
  const username = localStorage.getItem('user_username')
  const navigate = useNavigate()
  const location = useLocation()

  const [showSettings, setShowSettings] = useState(false)
  const [form, setForm] = useState({ username: username || '', phone: '', password: '', old_password: '' })
  const [saving, setSaving] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const logout = () => {
    localStorage.removeItem('user_token')
    localStorage.removeItem('user_role')
    localStorage.removeItem('user_user_id')
    localStorage.removeItem('user_username')
    navigate('/jobs')
  }

  const openSettings = () => {
    setForm({ username: username || '', phone: '', password: '', old_password: '' })
    setShowSettings(true)
  }

  const saveAccount = async () => {
    setSaving(true)
    try {
      await api.put('/user/account', form)
      if (form.username) localStorage.setItem('user_username', form.username)
      alert('保存成功')
      setShowSettings(false)
      window.location.reload()
    } catch (err) {
      alert(err.response?.data?.msg || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const deleteAccount = async () => {
    if (!window.confirm('确认注销账户？此操作不可撤销。')) return
    setDeleting(true)
    try {
      await api.delete('/user/account')
      logout()
    } catch (err) {
      alert(err.response?.data?.msg || '注销失败')
    } finally {
      setDeleting(false)
    }
  }

  const isActive = (path) => location.pathname === path ? 'active' : ''

  return (
    <>
      <nav className="navbar">
        <div className="navbar-brand">
          智能招聘 <span>求职版</span>
        </div>
        <div className="navbar-links">
          <Link to="/jobs" className={isActive('/jobs')}>岗位大厅</Link>
          {token && role === 'candidate' && (
            <>
              <Link to="/profile" className={isActive('/profile')}>个人档案</Link>
              <Link to="/my-applications" className={isActive('/my-applications')}>我的投递</Link>
            </>
          )}
        </div>
        <div className="navbar-auth">
          {token && role === 'candidate' ? (
            <>
              <span className="user-name" onClick={openSettings} style={{ cursor: 'pointer' }}>
                {username || '求职者'} ▾
              </span>
              <button className="btn btn-sm" onClick={logout}>退出登录</button>
              <button className="btn btn-sm btn-danger" onClick={deleteAccount} disabled={deleting}>
                {deleting ? '注销中...' : '注销'}
              </button>
            </>
          ) : (
            <>
              <Link to="/login" className="btn btn-sm">登录</Link>
              <Link to="/register" className="btn btn-sm btn-primary">注册</Link>
            </>
          )}
        </div>
      </nav>

      {showSettings && (
        <div className="modal-mask" onClick={() => setShowSettings(false)}>
          <div className="modal-box" style={{ width: 420 }} onClick={e => e.stopPropagation()}>
            <div className="modal-header">
              <h3>账号设置</h3>
              <button className="close-btn" onClick={() => setShowSettings(false)}>✕</button>
            </div>
            <div className="modal-body">
              <div style={{ marginBottom: 14 }}>
                <label style={{ display: 'block', fontSize: 13, fontWeight: 500, marginBottom: 4 }}>用户名</label>
                <input value={form.username} onChange={e => setForm({ ...form, username: e.target.value })}
                  style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13 }} />
              </div>
              <div style={{ marginBottom: 14 }}>
                <label style={{ display: 'block', fontSize: 13, fontWeight: 500, marginBottom: 4 }}>手机号</label>
                <input value={form.phone} onChange={e => setForm({ ...form, phone: e.target.value })}
                  style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13 }} />
              </div>
              <div style={{ marginBottom: 14 }}>
                <label style={{ display: 'block', fontSize: 13, fontWeight: 500, marginBottom: 4 }}>新密码（不修改则留空）</label>
                <input type="password" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })}
                  style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13 }} />
              </div>
              {form.password && (
                <div style={{ marginBottom: 14 }}>
                  <label style={{ display: 'block', fontSize: 13, fontWeight: 500, marginBottom: 4 }}>旧密码</label>
                  <input type="password" value={form.old_password} onChange={e => setForm({ ...form, old_password: e.target.value })}
                    style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13 }} />
                </div>
              )}
            </div>
            <div className="modal-footer">
              <button className="btn" onClick={() => setShowSettings(false)}>取消</button>
              <button className="btn btn-primary" onClick={saveAccount} disabled={saving}>
                {saving ? '保存中...' : '保存'}
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  )
}
