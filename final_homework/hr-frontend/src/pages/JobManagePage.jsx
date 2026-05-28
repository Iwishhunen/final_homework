import { useState, useEffect } from 'react'
import api from '../api/client'

const EMPTY = { title: '', description: '', company: '', salary: '', location: '', requirements: '' }

export default function JobManagePage() {
  const [jobs, setJobs] = useState([])
  const [showModal, setShowModal] = useState(false)
  const [editing, setEditing] = useState(null)
  const [form, setForm] = useState(EMPTY)
  const [msg, setMsg] = useState('')
  const [stats, setStats] = useState({ total: 0, active: 0, offline: 0 })

  const loadJobs = async () => {
    try {
      const res = await api.get('/hr/jobs')
      const list = res.data.data.list || []
      setJobs(list)
      setStats({
        total: list.length,
        active: list.filter(j => j.status === 1).length,
        offline: list.filter(j => j.status === 0).length,
      })
    } catch { /* ignore */ }
  }

  useEffect(() => { loadJobs() }, [])

  const openCreate = () => { setEditing(null); setForm(EMPTY); setShowModal(true) }
  const openEdit = (job) => { setEditing(job); setForm({ title: job.title, description: job.description || '', company: job.company || '', salary: job.salary || '', location: job.location || '', requirements: job.requirements || '' }); setShowModal(true) }

  const submit = async (e) => {
    e.preventDefault()
    setMsg('')
    try {
      if (editing) {
        await api.put(`/hr/job/${editing.id}`, form)
      } else {
        await api.post('/hr/job', form)
      }
      setShowModal(false)
      loadJobs()
    } catch (err) {
      setMsg(err.response?.data?.msg || '操作失败')
    }
  }

  const [offlineTarget, setOfflineTarget] = useState(null)

  const offlineJob = (id) => setOfflineTarget(id)

  const doOffline = async () => {
    const id = offlineTarget
    setOfflineTarget(null)
    try { await api.delete(`/hr/job/${id}`); loadJobs(); setMsg('岗位已下线') }
    catch (err) { setMsg(err.response?.data?.msg || '操作失败') }
  }

  return (
    <div>
      <div className="page-header">
        <h2>岗位管理</h2>
        <p className="subtitle">管理你发布的所有招聘岗位</p>
      </div>

      {/* 数据概览 */}
      <div className="stats-row">
        <div className="stat-card">
          <span className="stat-num">{stats.total}</span>
          <span className="stat-label">全部岗位</span>
        </div>
        <div className="stat-card">
          <span className="stat-num">{stats.active}</span>
          <span className="stat-label">在招中</span>
        </div>
        <div className="stat-card">
          <span className="stat-num">{stats.offline}</span>
          <span className="stat-label">已下线</span>
        </div>
      </div>

      {msg && <div className={`alert ${msg.includes('成功') ? 'alert-success' : 'alert-error'}`}>{msg}</div>}

      <div className="page-toolbar">
        <span className="text-muted">共 {stats.total} 个岗位</span>
        <button className="btn btn-primary" onClick={openCreate}>+ 发布新岗位</button>
      </div>

      {/* 岗位列表 */}
      <div className="job-list">
        {jobs.length === 0 && <div className="empty-state"><span className="empty-icon">📭</span><p>暂无岗位，点击上方按钮发布</p></div>}
        {jobs.map(job => (
          <div key={job.id} className={`job-item ${job.status === 0 ? 'offline' : ''}`}>
            <div className="job-info">
              <h3>
                {job.title}
                {job.status === 0 ? <span className="badge badge-offline">已下线</span> : <span className="badge badge-active">在招</span>}
              </h3>
              <p className="desc">{job.description || '暂无描述'}</p>
              <div className="job-meta">
                {job.company && <span style={{ color: '#4e5969', fontWeight: 500 }}>{job.company}</span>}
                {job.salary && <span className="salary">{job.salary}</span>}
                <span>{job.location || '地点未填'}</span>
                <span>发布于 {job.created_at}</span>
              </div>
            </div>
            {job.status === 1 && (
              <div className="job-actions">
                <button className="btn btn-sm" onClick={() => openEdit(job)}>编辑</button>
                <button className="btn btn-sm btn-danger" onClick={() => offlineJob(job.id)}>下线</button>
              </div>
            )}
          </div>
        ))}
      </div>

      {/* 弹窗表单 */}
      {showModal && (
        <div className="modal-mask" onClick={() => setShowModal(false)}>
          <div className="modal-box" onClick={e => e.stopPropagation()}>
            <div className="modal-header">
              {editing ? '编辑岗位' : '发布新岗位'}
              <button className="btn btn-ghost btn-sm" onClick={() => setShowModal(false)}>✕</button>
            </div>
            <form onSubmit={submit}>
              <div className="modal-body">
                <label style={{ display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }}>岗位名称 <span className="required" style={{ color: '#f53f3f' }}>*</span></label>
                <input value={form.title} onChange={e => setForm({ ...form, title: e.target.value })}
                  style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13, marginBottom: 14 }} required />

                <label style={{ display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }}>公司名称</label>
                <input value={form.company} onChange={e => setForm({ ...form, company: e.target.value })} placeholder="如 字节跳动"
                  style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13, marginBottom: 14 }} />

                <label style={{ display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }}>岗位描述 <span style={{ color: '#f53f3f' }}>*</span></label>
                <textarea value={form.description} onChange={e => setForm({ ...form, description: e.target.value })} rows={3}
                  style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13, marginBottom: 14, fontFamily: 'inherit', resize: 'vertical' }} required />

                <label style={{ display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }}>岗位要求</label>
                <textarea value={form.requirements} onChange={e => setForm({ ...form, requirements: e.target.value })} rows={3}
                  style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13, marginBottom: 14, fontFamily: 'inherit', resize: 'vertical' }}
                  placeholder="对求职者的技能、经验等要求" />

                <div style={{ display: 'flex', gap: 16 }}>
                  <div style={{ flex: 1 }}>
                    <label style={{ display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }}>薪资范围</label>
                    <input value={form.salary} onChange={e => setForm({ ...form, salary: e.target.value })} placeholder="如 15k-25k"
                      style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13 }} />
                  </div>
                  <div style={{ flex: 1 }}>
                    <label style={{ display: 'block', fontSize: 13, fontWeight: 500, color: '#4e5969', marginBottom: 4 }}>工作地点</label>
                    <input value={form.location} onChange={e => setForm({ ...form, location: e.target.value })} placeholder="如 深圳"
                      style={{ width: '100%', padding: '8px 12px', border: '1px solid #e5e6eb', borderRadius: 4, fontSize: 13 }} />
                  </div>
                </div>
              </div>
              <div className="modal-footer">
                <button type="button" className="btn" onClick={() => setShowModal(false)}>取消</button>
                <button type="submit" className="btn btn-primary">{editing ? '保存' : '发布'}</button>
              </div>
            </form>
          </div>
        </div>
      )}

      {offlineTarget && (
        <div className="modal-mask" onClick={() => setOfflineTarget(null)}>
          <div className="modal-box" style={{ width: 380 }} onClick={e => e.stopPropagation()}>
            <div className="modal-header">
              确认下线
              <button className="btn btn-ghost btn-sm" onClick={() => setOfflineTarget(null)}>✕</button>
            </div>
            <div className="modal-body" style={{ textAlign: 'center', padding: '28px 20px' }}>
              <p style={{ fontSize: 15, color: '#1f1f1f' }}>确认下线该岗位？</p>
              <p style={{ fontSize: 13, color: '#86909c', marginTop: 8 }}>下线后求职者将无法看到此岗位</p>
            </div>
            <div className="modal-footer" style={{ justifyContent: 'center' }}>
              <button className="btn" onClick={() => setOfflineTarget(null)}>取消</button>
              <button className="btn btn-danger" onClick={doOffline}>确认下线</button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
