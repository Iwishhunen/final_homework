import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import api from '../api/client'

const COLORS = ['#1677ff', '#00b42a', '#f53f3f', '#ff7d00', '#722ed1', '#13c2c2', '#f5319d', '#7b61ff']

export default function JobHallPage() {
  const [jobs, setJobs] = useState([])
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [selected, setSelected] = useState(null)
  const pageSize = 10
  const navigate = useNavigate()
  const token = localStorage.getItem('user_token')
  const userId = localStorage.getItem('user_user_id')
  const appliedJobs = JSON.parse(localStorage.getItem(`applied_jobs_${userId}`) || '[]')

  const isApplied = (jobId) => appliedJobs.includes(jobId)

  const load = async (p) => {
    try {
      const res = await api.get('/public/jobs', { params: { page: p, page_size: pageSize } })
      setJobs(res.data.data.list || [])
      setTotal(res.data.data.total || 0)
    } catch { /* ignore */ }
  }

  useEffect(() => { load(page) }, [page])

  const totalPages = Math.ceil(total / pageSize)

  return (
    <div>
      <div className="page-header">
        <h2>岗位大厅</h2>
        <p className="subtitle">发现适合你的机会，直接投递</p>
      </div>

      {jobs.length === 0 ? (
        <div className="empty-state">
          <span className="empty-icon">📭</span>
          <p>暂无在招岗位，请稍后再来</p>
        </div>
      ) : (
        <div className="job-list">
          {jobs.map((job, i) => (
            <div key={job.id} className="job-card" onClick={() => setSelected(job)}>
              <div className="job-card-left" style={{ background: COLORS[i % COLORS.length] }}>
                {(job.company || job.title)[0]}
              </div>
              <div className="job-card-body">
                <h3>{job.title}</h3>
                {job.company && <div className="company">{job.company}</div>}
                <div className="tags">
                  {job.location && <span className="tag">{job.location}</span>}
                  <span className="tag">{job.created_at?.slice(0, 10)}</span>
                </div>
              </div>
              <div className="job-card-right">
                <div className="salary">{job.salary || '薪资面议'}</div>
                <div className="meta">发布于 {job.created_at?.slice(0, 10)}</div>
                {token && (
                  isApplied(job.id) ? (
                    <span className="applied-badge">已投递</span>
                  ) : (
                    <button className="btn btn-primary btn-sm" onClick={(e) => { e.stopPropagation(); navigate(`/apply/${job.id}`) }}>
                      立即投递
                    </button>
                  )
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      {totalPages > 1 && (
        <div className="pagination">
          <button disabled={page <= 1} onClick={() => setPage(page - 1)}>上一页</button>
          <span className="page-info">第 {page} / {totalPages} 页，共 {total} 个岗位</span>
          <button disabled={page >= totalPages} onClick={() => setPage(page + 1)}>下一页</button>
        </div>
      )}

      {/* 岗位详情弹窗 */}
      {selected && (
        <div className="modal-mask" onClick={() => setSelected(null)}>
          <div className="modal-box" onClick={e => e.stopPropagation()}>
            <div className="modal-header">
              <h3>{selected.title}</h3>
              <button className="close-btn" onClick={() => setSelected(null)}>✕</button>
            </div>
            <div className="modal-body">
              <div className="info-row">
                {selected.salary && <span className="info-tag salary-tag">{selected.salary}</span>}
                {selected.company && <span className="info-tag">{selected.company}</span>}
                {selected.location && <span className="info-tag">{selected.location}</span>}
                <span className="info-tag">发布于 {selected.created_at}</span>
              </div>

              {selected.description && (
                <div className="section">
                  <h4>岗位职责</h4>
                  <p>{selected.description}</p>
                </div>
              )}

              {selected.requirements && (
                <div className="section">
                  <h4>岗位要求</h4>
                  <p>{selected.requirements}</p>
                </div>
              )}
            </div>
            <div className="modal-footer">
              <button className="btn" onClick={() => setSelected(null)}>关闭</button>
              {token && !isApplied(selected.id) && (
                <button className="btn btn-primary" onClick={() => { setSelected(null); navigate(`/apply/${selected.id}`) }}>
                  立即投递
                </button>
              )}
              {token && isApplied(selected.id) && (
                <span className="applied-badge" style={{ padding: '7px 16px' }}>你已投递该岗位</span>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
