<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '../store/user'
import { apiPost } from '../api'
import { toast } from '../components/Toast.vue'

const router = useRouter()
const store = useUserStore()

const creating = ref(false)
const joinRoomId = ref('')

async function createRoom() {
  creating.value = true
  try {
    const d = await apiPost('/room/create', { nickname: store.state.user.nickname })
    router.push({ path: `/room/${d.roomId}` })
  } catch (e) {
    toast(e.message, true)
  } finally {
    creating.value = false
  }
}

async function joinRoom() {
  const rid = joinRoomId.value.trim()
  if (!rid) {
    toast('请输入房间号', true)
    return
  }
  try {
    const d = await apiPost('/room/join', { roomId: rid, nickname: store.state.user.nickname })
    router.push({ path: `/room/${rid}` })
  } catch (e) {
    toast(e.message, true)
  }
}
</script>

<template>
  <section class="view">
    <div class="lobby">
      <div class="lobby-hero">
        <h2>欢迎光临，{{ store.state.user.nickname }}</h2>
        <p class="muted">喝一杯还是来一局？今晚的桌子已经摆好。</p>
      </div>
      <div class="lobby-cols">
        <div class="lobby-card create">
          <div class="lobby-card-icon">🪑</div>
          <h3>开一桌</h3>
          <p class="muted">创建新房间，邀请朋友入座</p>
          <button class="btn primary block" :disabled="creating" @click="createRoom">创建房间</button>
        </div>
        <div class="lobby-card join">
          <div class="lobby-card-icon">🚪</div>
          <h3>加入牌局</h3>
          <p class="muted">输入好友的房间号</p>
          <div class="join-row">
            <input v-model="joinRoomId" type="text" placeholder="房间号" maxlength="12" @keydown.enter="joinRoom">
            <button class="btn primary" @click="joinRoom">加入</button>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
