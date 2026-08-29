import { reactive } from 'vue'

// 用户会话（登录/注册后返回 { uid, nickname, role, token }）
const state = reactive({
  user: null
})

function restore() {
  try {
    const raw = localStorage.getItem('liar_user')
    if (raw) state.user = JSON.parse(raw)
  } catch (e) {
    state.user = null
  }
}

function setUser(u) {
  state.user = u
  if (u) {
    localStorage.setItem('liar_user', JSON.stringify(u))
    localStorage.setItem('liar_token', u.token)
  }
}

function logout() {
  state.user = null
  localStorage.removeItem('liar_user')
  localStorage.removeItem('liar_token')
}

// 组件统一通过 store.state.user 访问当前用户
export function useUserStore() {
  return { state, restore, setUser, logout }
}
