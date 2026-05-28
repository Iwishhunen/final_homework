import { useState, useEffect, useRef, useCallback } from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import api from '../api/client'

const SUGGESTIONS = [
  { icon: '📊', text: '分析各岗位投递人数' },
  { icon: '🔍', text: '筛选本科以上候选人' },
  { icon: '📈', text: '本周岗位热度排名' },
  { icon: '💡', text: '给我一些招聘建议' },
  { icon: '👥', text: '查看待处理简历数量' },
  { icon: '🏷️', text: '统计候选人技能分布' },
]

function Markdown({ children }) {
  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm]}
      components={{
        pre: ({ children }) => <pre className="md-pre">{children}</pre>,
        code: ({ className, children, ...props }) => {
          const isBlock = className
          return isBlock
            ? <code className={className} {...props}>{children}</code>
            : <code className="md-code-inline" {...props}>{children}</code>
        },
        table: ({ children }) => <div className="md-table-wrap"><table className="md-table">{children}</table></div>,
        th: ({ children }) => <th className="md-th">{children}</th>,
        td: ({ children }) => <td className="md-td">{children}</td>,
        ul: ({ children }) => <ul className="md-ul">{children}</ul>,
        ol: ({ children }) => <ol className="md-ol">{children}</ol>,
        blockquote: ({ children }) => <blockquote className="md-blockquote">{children}</blockquote>,
        a: ({ href, children }) => <a href={href} target="_blank" rel="noopener noreferrer" className="md-link">{children}</a>,
      }}
    >
      {children}
    </ReactMarkdown>
  )
}

export default function AIChatPage() {
  const [messages, setMessages] = useState([])
  const [loading, setLoading] = useState(false)
  const scrollRef = useRef(null)
  const bottomRef = useRef(null)
  const textareaRef = useRef(null)

  useEffect(() => {
    api.get('/hr/ai/history').then(res => {
      const history = res.data.data?.list || []
      setMessages(history.flatMap(h => [
        { role: 'user', content: h.query, time: h.created_at },
        { role: 'ai', content: h.answer, time: h.created_at },
      ]))
    }).catch(() => {})
  }, [])

  useEffect(() => { bottomRef.current?.scrollIntoView({ behavior: 'smooth' }) }, [messages])

  const autoResize = useCallback(() => {
    const el = textareaRef.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = Math.min(el.scrollHeight, 160) + 'px'
  }, [])

  const send = async (text) => {
    const q = (typeof text === 'string' ? text : textareaRef.current?.value?.trim())
    if (!q || loading) return
    if (textareaRef.current) { textareaRef.current.value = ''; autoResize() }
    setMessages(prev => [...prev, { role: 'user', content: q }])
    setLoading(true)
    try {
      const res = await api.post('/hr/ai/chat', { query: q })
      setMessages(prev => [...prev, { role: 'ai', content: res.data.data.answer }])
    } catch (err) {
      setMessages(prev => [...prev, { role: 'ai', content: '抱歉，AI 服务暂不可用：' + (err.response?.data?.msg || err.message) }])
    } finally { setLoading(false) }
  }

  const handleKeyDown = (e) => {
    if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); send() }
  }

  const AISvg = () => (
    <svg viewBox="0 0 24 24" fill="none" stroke="#fff" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <path d="M12 2l2.4 7.2h7.6l-6 4.8 2.4 7.2-6.4-4.8-6.4 4.8 2.4-7.2-6-4.8h7.6z"/>
    </svg>
  )

  return (
    <div className="chat-page-full">
      <div className="chat-scroll" ref={scrollRef}>
        {messages.length === 0 ? (
          <div className="chat-welcome">
            <div className="chat-welcome-logo">
              <svg width="30" height="30" viewBox="0 0 32 32" fill="none">
                <defs>
                  <linearGradient id="aiGrad" x1="2" y1="2" x2="30" y2="30">
                    <stop offset="0%" stopColor="#764ba2"/>
                    <stop offset="100%" stopColor="#667eea"/>
                  </linearGradient>
                </defs>
                <circle cx="16" cy="16" r="14" fill="url(#aiGrad)"/>
                <path d="M16 6l2.8 8.4h8.8l-7 5.6 2.8 8.4-7.4-5.6-7.4 5.6 2.8-8.4-7-5.6h8.8z" fill="#fff"/>
              </svg>
            </div>
            <h3>有什么可以帮你的？</h3>
            <div className="chat-suggestions">
              {SUGGESTIONS.map((s, i) => (
                <button key={i} className="chat-chip" onClick={() => send(s.text)}>
                  <span className="chip-icon">{s.icon}</span>
                  {s.text}
                </button>
              ))}
            </div>
          </div>
        ) : (
          messages.map((m, i) => (
            <div key={i} className={`chat-msg ${m.role}`}>
              <div className={`chat-msg-avatar ${m.role === 'user' ? 'user-avatar' : 'ai-avatar'}`}>
                {m.role === 'user' ? 'H' : <AISvg />}
              </div>
              <div className="chat-msg-body">
                {m.role === 'ai'
                  ? <div className="chat-text chat-md"><Markdown>{m.content}</Markdown></div>
                  : <div className="chat-text">{m.content}</div>
                }
                {m.time && <div className="chat-time">{m.time}</div>}
              </div>
            </div>
          ))
        )}
        {loading && (
          <div className="chat-msg ai">
            <div className="chat-msg-avatar ai-avatar"><AISvg /></div>
            <div className="chat-msg-body">
              <div className="chat-typing"><span /><span /><span /></div>
            </div>
          </div>
        )}
        <div ref={bottomRef} />
      </div>

      <div className="chat-input-area">
        <div className="chat-input-inner">
          <textarea ref={textareaRef} rows={1} placeholder="输入消息..." onKeyDown={handleKeyDown} onInput={autoResize} disabled={loading} />
          <button className="chat-send-btn" onClick={() => send()} disabled={loading} title="发送">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="currentColor"><path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z"/></svg>
          </button>
        </div>
        <div className="chat-disclaimer">AI 生成内容仅供参考，请核对关键信息。</div>
      </div>
    </div>
  )
}
