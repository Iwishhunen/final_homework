import { useState, useEffect, useCallback } from 'react'
import { Link } from 'react-router-dom'
import api from '../api/client'

const STATUS_MAP = { 1: '待处理', 2: '已通过', 3: '已拒绝' }
const STATUS_COLOR = { 1: '#d46b08', 2: '#16a34a', 3: '#f53f3f' }
const STATUS_BG = { 1: '#fff7e6', 2: '#f0fdf4', 3: '#fff1f0' }

export default function MyApplicationsPage() {
  const [apps, setApps] = useState([])
  const [loaded, setLoaded] = useState(false)
  const [cancelling, setCancelling] = useState(null)

  const loadApps = useCallback(() => {
    api.get('/candidate/applications').then(res => {
      setApps(res.data.data.list || [])
    }).catch(() => {}).finally(() => setLoaded(true))
  }, [])

  useEffect(() => { loadApps() }, [loadApps])

  const cancelApp = async (id) => {
    setCancelling(id)
    try {
      await api.delete(`/candidate/application/${id}`)
      loadApps()
    } catch (err) {
      alert(err.response?.data?.msg || '取消失败')
    } finally {
      setCancelling(null)
    }
  }

  if (!loaded) return <div className="container"><p style={{ textAlign: 'center', padding: 60, color: '#86909c' }}>加载中...</p></div>

  return (
    <div style={{ maxWidth: 800 }}>
      <div className="page-header">
        <h2>我的投递</h2>
        <p className="subtitle">查看所有岗位投递的处理进度</p>
      </div>

      {apps.length === 0 ? (
        <div className="empty-state">
          <span className="empty-icon">📋</span>
          <p>暂无投递记录</p>
          <Link to="/jobs" className="btn btn-primary" style={{ marginTop: 16 }}>去岗位大厅看看</Link>
        </div>
      ) : (
        <div className="job-list">
          {apps.map(app => (
            <div key={app.id} className="job-card" style={{ cursor: 'default' }}>
              <div className="job-card-left" style={{ background: STATUS_COLOR[app.status] }}>
                {app.job_title ? app.job_title[0] : '#'}
              </div>
              <div className="job-card-body">
                <h3>
                  {app.job_title || `岗位 #${app.job_id}`}
                  <span style={{
                    display: 'inline-block', padding: '2px 10px', borderRadius: 3, fontSize: 12,
                    background: STATUS_BG[app.status], color: STATUS_COLOR[app.status], fontWeight: 500,
                    marginLeft: 10
                  }}>
                    {STATUS_MAP[app.status]}
                  </span>
                </h3>
                {app.company && <div className="company">{app.company}{app.location && ` · ${app.location}`}</div>}
                <div className="tags">
                  {app.salary && <span className="tag" style={{ color: '#f53f3f', fontWeight: 500 }}>{app.salary}</span>}
                  <span className="tag">投递于 {app.created_at?.slice(0, 10)}</span>
                </div>
              </div>
              {app.status === 1 && (
                <div className="job-card-right">
                  <button
                    className="btn btn-sm btn-danger"
                    onClick={() => cancelApp(app.id)}
                    disabled={cancelling === app.id}
                  >
                    {cancelling === app.id ? '取消中...' : '取消投递'}
                  </button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
