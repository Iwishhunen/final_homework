import { useState, useEffect, useRef } from 'react'
import api from '../api/client'

const EMPTY = { full_name: '', phone: '', education: '', school: '', experience: '', skills: '' }

export default function ProfilePage() {
  const [form, setForm] = useState(EMPTY)
  const [loaded, setLoaded] = useState(false)
  const [msg, setMsg] = useState('')
  const [parsing, setParsing] = useState(false)
  const [showSaved, setShowSaved] = useState(false)
  const fileRef = useRef(null)

  useEffect(() => {
    api.get('/candidate/profile').then(res => {
      const d = res.data.data
      if (d && d.full_name) {
        setForm({ full_name: d.full_name, phone: d.phone, education: d.education, school: d.school, experience: d.experience, skills: d.skills })
      }
    }).catch(() => {}).finally(() => setLoaded(true))
  }, [])

  const submit = async (e) => {
    e.preventDefault()
    setMsg('')
    try {
      await api.post('/candidate/profile', form)
      setShowSaved(true)
    } catch (err) {
      setMsg(err.response?.data?.msg || '保存失败')
    }
  }

  const handleParse = async (e) => {
    const file = e.target.files[0]
    if (!file) return

    const ext = '.' + file.name.split('.').pop().toLowerCase()
    if (!['.pdf', '.doc', '.docx'].includes(ext)) {
      setMsg('仅支持 PDF、DOC、DOCX 格式')
      return
    }

    setParsing(true)
    setMsg('')

    try {
      // 1. 读取文件内容为 base64
      const base64 = await new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => {
          const result = reader.result
          const comma = result.indexOf(',')
          resolve(comma > -1 ? result.slice(comma + 1) : result)
        }
        reader.onerror = reject
        reader.readAsDataURL(file)
      })

      // 2. 直接发送 base64 内容到后端解析
      const parseRes = await api.post('/candidate/resume/parse', {
        file_content: base64,
        file_name: file.name,
      })
      const fields = parseRes.data.data

      // 3. 检查是否有解析到内容
      const hasContent = fields.full_name || fields.phone || fields.education || fields.school || fields.experience || fields.skills
      if (!hasContent) {
        setMsg('解析完成但未提取到有效信息，请检查简历文件内容或手动填写')
        setTimeout(() => setMsg(''), 5000)
        return
      }

      // 4. 自动填充表单（解析结果优先）
      setForm(prev => ({
        full_name: fields.full_name || prev.full_name,
        phone: fields.phone || prev.phone,
        education: fields.education || prev.education,
        school: fields.school || prev.school,
        experience: fields.experience || prev.experience,
        skills: fields.skills || prev.skills,
      }))
      setMsg('简历解析完成，已自动填充空字段，请核对后保存')
      setTimeout(() => setMsg(''), 6000)
    } catch (err) {
      setMsg('解析失败：' + (err.response?.data?.msg || err.message))
    } finally {
      setParsing(false)
      if (fileRef.current) fileRef.current.value = ''
    }
  }

  if (!loaded) return <div className="container"><p style={{ textAlign: 'center', padding: 60, color: '#86909c', fontSize: 15 }}>加载中...</p></div>

  return (
    <div className="profile-page">
      <div className="page-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
        <div>
          <h2>个人档案</h2>
          <p className="subtitle">完善档案信息后方可投递岗位</p>
        </div>
        <div style={{ textAlign: 'right' }}>
          <button
            className="btn btn-primary btn-sm"
            onClick={() => fileRef.current?.click()}
            disabled={parsing}
            style={{ whiteSpace: 'nowrap' }}
          >
            {parsing ? '解析中...' : '📄 从简历自动填充'}
          </button>
          <input type="file" ref={fileRef} accept=".pdf,.doc,.docx" onChange={handleParse} style={{ display: 'none' }} />
          <div style={{ fontSize: 11, color: '#86909c', marginTop: 4 }}>上传 DOCX/PDF 自动提取信息</div>
        </div>
      </div>

      {msg && <div className={`alert ${msg.includes('成功') || msg.includes('完成') ? 'alert-success' : 'alert-error'}`}>{msg}</div>}

      <form onSubmit={submit} className="form-card">
        <h3>基本信息</h3>
        <div className="form-row">
          <div className="form-group">
            <label><span className="required">*</span> 真实姓名</label>
            <input value={form.full_name} onChange={e => setForm({ ...form, full_name: e.target.value })} placeholder="请输入真实姓名" required />
          </div>
          <div className="form-group">
            <label><span className="required">*</span> 联系电话</label>
            <input value={form.phone} onChange={e => setForm({ ...form, phone: e.target.value })} placeholder="请输入联系电话" required />
          </div>
        </div>

        <h3 style={{ marginTop: 8 }}>教育背景</h3>
        <div className="form-row">
          <div className="form-group">
            <label><span className="required">*</span> 最高学历</label>
            <select value={form.education} onChange={e => setForm({ ...form, education: e.target.value })} required>
              <option value="">请选择</option>
              <option value="博士">博士</option>
              <option value="硕士">硕士</option>
              <option value="本科">本科</option>
              <option value="大专">大专</option>
              <option value="高中">高中</option>
            </select>
          </div>
          <div className="form-group">
            <label><span className="required">*</span> 毕业院校</label>
            <input value={form.school} onChange={e => setForm({ ...form, school: e.target.value })} placeholder="请输入毕业院校" required />
          </div>
        </div>

        <h3 style={{ marginTop: 8 }}>工作经历与技能</h3>
        <div className="form-group">
          <label><span className="required">*</span> 工作/项目经历</label>
          <textarea value={form.experience} onChange={e => setForm({ ...form, experience: e.target.value })} rows={4} placeholder="请描述你的工作或项目经历" required />
        </div>
        <div className="form-group">
          <label><span className="required">*</span> 核心技能标签（逗号分隔）</label>
          <input value={form.skills} onChange={e => setForm({ ...form, skills: e.target.value })} placeholder="如 Go, React, MySQL, Docker" required />
        </div>

        <button type="submit" className="btn btn-primary btn-lg">保存档案</button>
      </form>


      {showSaved && (
        <div className="modal-mask" onClick={() => setShowSaved(false)}>
          <div className="success-modal">
            <div className="success-icon">
              <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="#16a34a" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <circle cx="12" cy="12" r="10"/><path d="M8 12l2.5 2.5L16 9"/>
              </svg>
            </div>
            <h3>保存成功</h3>
            <p>个人档案已更新，现在可以投递岗位了</p>
            <div className="success-actions">
              <button className="btn btn-primary" onClick={() => setShowSaved(false)}>确定</button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
