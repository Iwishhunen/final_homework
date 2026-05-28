import { useState, useEffect } from 'react'
import api from '../api/client'

const STATUS_MAP = { 1: '待处理', 2: '已通过', 3: '已拒绝' }

export default function ApplicationPage() {
  const [apps, setApps] = useState([])
  const [jobs, setJobs] = useState([])
  const [filterJobId, setFilterJobId] = useState('')
  const [msg, setMsg] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [confirm, setConfirm] = useState(null)
  const [expanded, setExpanded] = useState(null)
  const pageSize = 10

  const loadApps = async (p = page) => {
    try {
      const params = { page: p, page_size: pageSize }
      if (filterJobId) params.job_id = filterJobId
      const res = await api.get('/hr/applications', { params })
      setApps(res.data.data.list || [])
      setTotal(res.data.data.total || 0)
    } catch { /* ignore */ }
  }

  const loadJobs = async () => {
    try {
      const res = await api.get('/hr/jobs')
      setJobs(res.data.data.list || [])
    } catch { /* ignore */ }
  }

  useEffect(() => { loadJobs(); loadApps(1) }, [])
  useEffect(() => { setPage(1); loadApps(1) }, [filterJobId])

  const process = (id, status) => setConfirm({ id, status })

  const doConfirm = async () => {
    if (!confirm) return
    const { id, status } = confirm
    setConfirm(null)
    try { await api.put(`/hr/application/${id}/status`, { status }); loadApps() }
    catch (err) { setMsg(err.response?.data?.msg || '操作失败') }
  }

  const toggle = (id) => setExpanded(expanded === id ? null : id)

  const pendingCount = apps.filter(a => a.status === 1).length
  const totalPages = Math.ceil(total / pageSize)

  return (
    <div>
      <div className="page-header">
        <h2>简历审批</h2>
        <p className="subtitle">查看并处理候选人投递的简历</p>
      </div>

      {msg && <div className="alert alert-error">{msg}</div>}

      <div className="stats-row">
        <div className="stat-card">
          <span className="stat-num">{total}</span>
          <span className="stat-label">全部投递</span>
        </div>
        <div className="stat-card">
          <span className="stat-num">{pendingCount}</span>
          <span className="stat-label">待处理</span>
        </div>
      </div>

      <div className="page-toolbar">
        <select value={filterJobId} onChange={e => setFilterJobId(e.target.value)} className="select-filter">
          <option value="">全部岗位</option>
          {jobs.map(j => <option key={j.id} value={j.id}>{j.title}</option>)}
        </select>
        <span className="text-muted">共 {total} 条记录</span>
      </div>

      {apps.length === 0 ? (
        <div className="empty-state"><span className="empty-icon">📭</span><p>暂无投递记录</p></div>
      ) : (
        <div className="table-wrap">
          <table className="table">
            <thead>
              <tr>
                <th style={{ width: '10%' }}>状态</th>
                <th style={{ width: '14%' }}>姓名</th>
                <th style={{ width: '10%' }}>学历</th>
                <th style={{ width: '16%' }}>学校</th>
                <th style={{ width: '18%' }}>投递时间</th>
                <th style={{ width: '32%' }}>操作</th>
              </tr>
            </thead>
            <tbody>
              {apps.map(app => (
                <>
                  <tr key={app.id}>
                    <td><span className={`status-tag status-${app.status}`}>{STATUS_MAP[app.status]}</span></td>
                    <td style={{ fontWeight: 500 }}>{app.candidate_name || `候选人 #${app.candidate_id}`}</td>
                    <td>{app.candidate_education || '-'}</td>
                    <td>{app.candidate_school || '-'}</td>
                    <td className="text-muted">{app.created_at}</td>
                    <td className="table-actions">
                      <button className="btn btn-sm" onClick={() => toggle(app.id)}>
                        {expanded === app.id ? '收起详情' : '查看详情'}
                      </button>
                      {app.status === 1 && (
                        <>
                          <button className="btn btn-sm btn-success" onClick={() => process(app.id, 2)}>通过</button>
                          <button className="btn btn-sm btn-danger" onClick={() => process(app.id, 3)}>拒绝</button>
                        </>
                      )}
                    </td>
                  </tr>
                  {expanded === app.id && (
                    <tr>
                      <td colSpan={6} style={{ padding: '0 16px 16px', background: '#fafbfc' }}>
                        <div className="app-detail">
                          <div className="app-detail-grid">
                            <div><span className="app-label">姓名</span><span>{app.candidate_name || '-'}</span></div>
                            <div><span className="app-label">手机</span><span>{app.candidate_phone || '-'}</span></div>
                            <div><span className="app-label">学历</span><span>{app.candidate_education || '-'}</span></div>
                            <div><span className="app-label">院校</span><span>{app.candidate_school || '-'}</span></div>
                            <div style={{ gridColumn: 'span 2' }}><span className="app-label">技能</span><span>{app.candidate_skills || '-'}</span></div>
                          </div>
                          {app.candidate_experience && (
                            <div className="app-detail-exp">
                              <span className="app-label">工作经历</span>
                              <p>{app.candidate_experience}</p>
                            </div>
                          )}
                          <div className="app-detail-resume">
                            {app.resume && app.resume !== '无' ? (
                              <span style={{ color: '#1677ff', cursor: 'pointer' }} onClick={async () => {
                                try {
                                  const res = await api.get('/hr/resume/download', { params: { file_key: app.resume } })
                                  window.open(res.data.data.download_url, '_blank')
                                } catch { /* ignore */ }
                              }}>
                                📎 下载简历附件
                              </span>
                            ) : (
                              <span style={{ color: '#86909c' }}>📎 无简历附件</span>
                            )}
                          </div>
                        </div>
                      </td>
                    </tr>
                  )}
                </>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {totalPages > 1 && (
        <div className="pagination">
          <button disabled={page <= 1} onClick={() => { const p = page - 1; setPage(p); loadApps(p) }}>上一页</button>
          <span className="page-info">第 {page} / {totalPages} 页，共 {total} 条</span>
          <button disabled={page >= totalPages} onClick={() => { const p = page + 1; setPage(p); loadApps(p) }}>下一页</button>
        </div>
      )}

      {confirm && (
        <div className="modal-mask" onClick={() => setConfirm(null)}>
          <div className="modal-box" style={{ width: 380 }} onClick={e => e.stopPropagation()}>
            <div className="modal-header">
              确认操作
              <button className="btn btn-ghost btn-sm" onClick={() => setConfirm(null)}>✕</button>
            </div>
            <div className="modal-body" style={{ textAlign: 'center', padding: '28px 20px' }}>
              <p style={{ fontSize: 15, color: '#1f1f1f' }}>
                确认{confirm.status === 2 ? '通过' : '拒绝'}该候选人的投递？
              </p>
              {confirm.status === 3 && <p style={{ fontSize: 13, color: '#86909c', marginTop: 8 }}>拒绝后不可撤回</p>}
            </div>
            <div className="modal-footer" style={{ justifyContent: 'center' }}>
              <button className="btn" onClick={() => setConfirm(null)}>取消</button>
              <button className={`btn ${confirm.status === 2 ? 'btn-success' : 'btn-danger'}`} onClick={doConfirm}>
                确认{confirm.status === 2 ? '通过' : '拒绝'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
