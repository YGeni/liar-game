// API 请求封装：自动携带 token，统一错误抛出
const API_BASE = '/api/v1'

function getToken() {
  return localStorage.getItem('liar_token') || ''
}

export async function apiPost(path, body = {}) {
  const headers = { 'Content-Type': 'application/json' }
  const token = getToken()
  if (token) headers['Authorization'] = 'Bearer ' + token

  const res = await fetch(API_BASE + path, {
    method: 'POST',
    headers,
    body: JSON.stringify(body)
  })

  let data = null
  try {
    data = await res.json()
  } catch (e) {
    /* ignore */
  }

  if (!res.ok || (data && data.code && data.code !== 0)) {
    throw new Error((data && data.msg) || 'HTTP ' + res.status)
  }
  return data
}

// WebSocket 地址：浏览器 WS 无法带自定义 header，改用 query 传 token
export function wsUrl(roomId) {
  const proto = location.protocol === 'https:' ? 'wss://' : 'ws://'
  const token = getToken()
  return (
    proto +
    location.host +
    API_BASE +
    '/ws?roomId=' +
    encodeURIComponent(roomId) +
    '&token=' +
    encodeURIComponent(token)
  )
}
