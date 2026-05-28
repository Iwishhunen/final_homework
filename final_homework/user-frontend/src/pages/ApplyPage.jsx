import { useState, useEffect } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import api from '../api/client'

function formatSize(bytes) {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

export default function ApplyPage() {
  const { jobId } = useParams()
  const navigate = useNavigate()
  const [job, setJob] = useState(null)
  const [file, setFile] = useState(null)
  const [uploading, setUploading] = useState(false)
  const [uploadedKey, setUploadedKey] = useState('')
  const [msg, setMsg] = useState({ text: '', type: '' })
  const [submitting, setSubmitting] = useState(false)
  const [showSuccess, setShowSuccess] = useState(false)
  const [alreadyApplied, setAlreadyApplied] = useState(false)

  useEffect(() => {
    api.get('/public/jobs', { params: { page: 1, page_size: 100 } }).then(res => {
      const found = (res.data.data.list || []).find(j => j.id === Number(jobId))
      setJob(found || null)
    }).catch(() => {})

    // 检查是否已投递过
    const applied = JSON.parse(localStorage.getItem(`applied_jobs_${localStorage.getItem('user_user_id')}`) || '[]')
    if (applied.includes(Number(jobId))) setAlreadyApplied(true)
  }, [jobId])

  const showMsg = (text, type) => {
    setMsg({ text, type })
    if (type === 'success') setTimeout(() => setMsg({ text: '', type: '' }), 4000)
  }

  const onFileChange = async (e) => {
    const f = e.target.files[0]
    if (!f) return

    const ext = '.' + f.name.split('.').pop().toLowerCase()
    if (!['.pdf', '.doc', '.docx'].includes(ext)) {
      showMsg('仅支持 PDF、DOC、DOCX 格式', 'error')
      return
    }

    setFile(f)
    setUploadedKey('')
    setMsg({ text: '', type: '' })

    // 选中文件后自动上传
    setUploading(true)
    try {
      const res = await api.get('/candidate/resume/upload-url', { params: { ext } })
      const { upload_url, file_key } = res.data.data
      const uploadRes = await fetch(upload_url, { method: 'PUT', body: f, headers: { 'Content-Type': 'application/octet-stream' } })
      if (!uploadRes.ok) throw new Error(`云端上传失败 (${uploadRes.status})`)
      setUploadedKey(file_key)
    } catch (err) {
      showMsg('上传失败：' + (err.response?.data?.msg || err.message), 'error')
      setFile(null)
    } finally {
      setUploading(false)
    }
  }

  const removeFile = () => {
    setFile(null)
    setUploadedKey('')
    setMsg({ text: '', type: '' })
  }

  const handleApply = async () => {
    if (!uploadedKey) { showMsg('请先上传简历', 'error'); return }
    if (alreadyApplied) { showMsg('您已经投递过该岗位', 'error'); return }
    setSubmitting(true)
    try {
      await api.post(`/candidate/job/${jobId}/apply`, { resume: uploadedKey })
      // 记录已投递
      const applied = JSON.parse(localStorage.getItem(`applied_jobs_${localStorage.getItem('user_user_id')}`) || '[]')
      applied.push(Number(jobId))
      localStorage.setItem(`applied_jobs_${localStorage.getItem('user_user_id')}`, JSON.stringify(applied))
      setShowSuccess(true)
    } catch (err) {
      const errMsg = err.response?.data?.msg || '投递失败'
      if (errMsg.includes('已经投递') || errMsg.includes('重复')) {
        const applied = JSON.parse(localStorage.getItem(`applied_jobs_${localStorage.getItem('user_user_id')}`) || '[]')
        if (!applied.includes(Number(jobId))) {
          applied.push(Number(jobId))
          localStorage.setItem(`applied_jobs_${localStorage.getItem('user_user_id')}`, JSON.stringify(applied))
        }
        setAlreadyApplied(true)
        showMsg('您已经投递过该岗位', 'error')
      } else {
        showMsg(errMsg, 'error')
      }
    } finally {
      setSubmitting(false)
    }
  }

  if (!job) return <div className="container"><p style={{ textAlign: 'center', padding: 60, color: '#86909c', fontSize: 15 }}>加载中...</p></div>

  if (alreadyApplied) {
    return (
      <div className="apply-page">
        <div className="page-header"><h2>投递岗位</h2></div>
        <div className="apply-job-card">
          <div className="apply-job-avatar">{(job.company || job.title)[0]}</div>
          <div>
            <div className="apply-job-title">{job.title}</div>
            <div className="apply-job-meta">
              {job.company && <span>{job.company}</span>}
              {job.salary && <span className="apply-salary">{job.salary}</span>}
            </div>
          </div>
        </div>
        <div className="empty-state">
          <span className="empty-icon">✅</span>
          <p>你已成功投递该岗位，请耐心等待 HR 审核</p>
          <button className="btn btn-primary" style={{ marginTop: 16 }} onClick={() => navigate('/jobs')}>返回岗位大厅</button>
        </div>
      </div>
    )
  }

  return (
    <div className="apply-page">
      <div className="page-header">
        <h2>投递岗位</h2>
        <p className="subtitle">{job.title} {job.company && `· ${job.company}`}</p>
      </div>

      {msg.text && <div className={`alert alert-${msg.type}`}>{msg.text}</div>}

      <div className="apply-job-card">
        <div className="apply-job-avatar">{(job.company || job.title)[0]}</div>
        <div>
          <div className="apply-job-title">{job.title}</div>
          <div className="apply-job-meta">
            {job.company && <span>{job.company}</span>}
            {job.salary && <span className="apply-salary">{job.salary}</span>}
            {job.location && <span>{job.location}</span>}
          </div>
        </div>
      </div>

      <div className="apply-section">
        <div className="apply-section-title">简历附件</div>
        <div className="apply-section-desc">选择文件后自动上传至私有云端，无需额外操作</div>

        {!file ? (
          <label className="apply-upload-zone">
            <input type="file" accept=".pdf,.doc,.docx" onChange={onFileChange} style={{ display: 'none' }} />
            <div className="apply-upload-icon">
              <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="#c0c4cc" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/>
              </svg>
            </div>
            <div className="apply-upload-text">点击选择简历文件</div>
            <div className="apply-upload-hint">PDF、DOC、DOCX，最大 10MB</div>
          </label>
        ) : (
          <div className="apply-file-card">
            <div className="apply-file-icon">
              {uploading ? (
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#1677ff" strokeWidth="2"><circle cx="12" cy="12" r="10" opacity=".2"/><path d="M12 2a10 10 0 1 0 0 20" strokeLinecap="round"/></svg>
              ) : uploadedKey ? (
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#16a34a" strokeWidth="2"><path d="M20 6L9 17l-5-5" strokeLinecap="round" strokeLinejoin="round"/></svg>
              ) : (
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#1677ff" strokeWidth="1.5"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
              )}
            </div>
            <div className="apply-file-info">
              <div className="apply-file-name">{file.name}</div>
              <div className="apply-file-meta">
                {uploading ? '上传中...' : uploadedKey ? <span className="apply-uploaded-tag">✓ 已上传至云端 · {formatSize(file.size)}</span> : formatSize(file.size)}
              </div>
            </div>
            <div className="apply-file-actions">
              {!uploading && <button className="btn btn-sm" onClick={removeFile}>移除</button>}
            </div>
          </div>
        )}
      </div>

      <button className="btn btn-primary btn-lg" onClick={handleApply} disabled={!uploadedKey || submitting || uploading}>
        {submitting ? '投递中...' : uploading ? '等待文件上传...' : '确认投递'}
      </button>

      {/* 投递成功弹窗 */}
      {showSuccess && (
        <div className="modal-mask">
          <div className="success-modal">
            <div className="success-icon">
              <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="#16a34a" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <circle cx="12" cy="12" r="10"/><path d="M8 12l2.5 2.5L16 9"/>
              </svg>
            </div>
            <h3>投递成功！</h3>
            <p>你的简历已成功投递，请耐心等待 HR 审核反馈</p>
            <div className="success-actions">
              <button className="btn" onClick={() => navigate('/jobs')}>返回岗位大厅</button>
              <button className="btn btn-primary" onClick={() => navigate('/profile')}>完善个人档案</button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
