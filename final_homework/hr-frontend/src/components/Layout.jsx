import { useState } from 'react'
import { NavLink, useNavigate } from 'react-router-dom'
import api from '../api/client'

const NAV_ITEMS = [
  { to: '/jobs', icon: '💼', label: '岗位管理' },
  { to: '/applications', icon: '📋', label: '简历审批' },
  { to: '/ai-chat', icon: '🤖', label: 'AI 助手' },
]

export default function Layout({ children }) {
  const navigate = useNavigate()
  const hrUsername = localStorage.getItem('hr_username') || 'HR'

  const [showSettings, setShowSettings] = useState(false)
  const [form, setForm] = useState({ username: hrUsername, phone: '', password: '', old_password: '' })
  const [saving, setSaving] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const logout = () => {
    localStorage.removeItem('hr_token')
    localStorage.removeItem('hr_role')
    localStorage.removeItem('hr_user_id')
    localStorage.removeItem('hr_username')
    navigate('/login')
  }

  const openSettings = () => {
    setForm({ username: hrUsername, phone: '', password: '', old_password: '' })
    setShowSettings(true)
  }

  const saveAccount = async () => {
    setSaving(true)
    try {
      await api.put('/user/account', form)
      if (form.username) localStorage.setItem('hr_username', form.username)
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

  return (
    <>
      <header className="layout-header">
        <div className="header-logo">
          智能招聘 <span>HR 管理端</span>
        </div>
        <div className="header-user">
          <span onClick={openSettings} style={{ cursor: 'pointer' }}>
            {hrUsername} ▾
          </span>
          <div className="avatar">H</div>
          <button className="btn btn-ghost btn-sm" onClick={logout}>退出</button>
          <button className="btn btn-sm btn-danger" onClick={deleteAccount} disabled={deleting}>
            {deleting ? '注销中...' : '注销'}
          </button>
        </div>
      </header>
      <div className="layout-body">
        <nav className="layout-sidebar">
          <ul className="sidebar-menu">
            {NAV_ITEMS.map(item => (
              <li key={item.to}>
                <NavLink to={item.to} className={({ isActive }) => isActive ? 'active' : ''}>
                  <span className="sidebar-icon">{item.icon}</span>
                  {item.label}
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>
        <main className="layout-main">
          {children}
        </main>
      </div>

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
