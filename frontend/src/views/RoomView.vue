<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '../store/user'
import { apiPost, wsUrl } from '../api'
import { toast } from '../components/Toast.vue'

const route = useRoute()
const router = useRouter()
const store = useUserStore()

const roomId = route.params.roomId
const myUid = store.state.user.uid

// 房间状态
const room = ref(null)
const ws = ref(null)
const wsState = ref('未连接')
const wsOnline = ref(false)
const selected = ref({}) // 选中的手牌 index -> true
const claimInput = ref('')
const logs = ref([])

const statusText = computed(
  () => ({ waiting: '等待准备', playing: '对局中', over: '游戏结束' }[room.value?.status] || room.value?.status || '-')
)
const turnPlayer = computed(() =>
  room.value?.players?.find((p) => p.uid === room.value.turnUid) || null
)
const me = computed(() => room.value?.players?.find((p) => p.uid === myUid) || null)
const sortedPlayers = computed(() =>
  [...(room.value?.players || [])].sort((a, b) => a.seat - b.seat)
)
const canAct = computed(
  () => wsOnline.value && room.value?.status === 'playing' && room.value.turnUid === myUid && me.value?.isAlive
)
const selectedCount = computed(() => Object.values(selected.value).filter(Boolean).length)

// ---------- 初始进入：join 拉取房间状态 ----------
onMounted(async () => {
  try {
    const d = await apiPost('/room/join', { roomId, nickname: store.state.user.nickname })
    if (d.room) room.value = d.room
  } catch (e) {
    toast(e.message, true)
    router.push('/lobby')
    return
  }
  connectWs()
})

onUnmounted(() => closeWs())

// ---------- WebSocket ----------
function connectWs() {
  closeWs()
  wsState.value = '连接中…'
  wsOnline.value = false
  const sock = new WebSocket(wsUrl(roomId))
  ws.value = sock

  sock.onopen = () => {
    wsOnline.value = true
    wsState.value = '已连接'
  }
  sock.onmessage = (ev) => {
    let d
    try {
      d = JSON.parse(ev.data)
    } catch (e) {
      return
    }
    handleBroadcast(d)
  }
  sock.onclose = () => {
    wsOnline.value = false
    wsState.value = '已断开'
  }
  sock.onerror = () => {
    wsOnline.value = false
    wsState.value = '连接异常'
  }
}

function closeWs() {
  wsOnline.value = false
  if (ws.value) {
    ws.value.onclose = null
    try {
      ws.value.close()
    } catch (e) {
      /* ignore */
    }
    ws.value = null
  }
}

function wsSend(obj) {
  if (!ws.value || ws.value.readyState !== WebSocket.OPEN) {
    toast('连接未就绪', true)
    return
  }
  ws.value.send(JSON.stringify({ roomId, ...obj }))
}

function handleBroadcast(d) {
  if (d?.msg) {
    appendLog(d.msg, true)
  }
  if (d?.room) {
    room.value = d.room
    selected.value = {}
  }
}

function appendLog(msg, hl) {
  const t = new Date()
  const time = [t.getHours(), t.getMinutes()].map((n) => String(n).padStart(2, '0')).join(':')
  logs.value.push({ text: msg, time, hl: !!hl })
  if (logs.value.length > 50) logs.value.shift()
}

// ---------- 对局操作 ----------
function toggleSelect(index) {
  if (!canAct.value) return
  selected.value = { ...selected.value, [index]: !selected.value[index] }
}

function playCards() {
  if (!me.value) return
  const cards = Object.entries(selected.value)
    .filter(([, v]) => v)
    .map(([i]) => me.value.handCards[Number(i)])
  const claim = parseInt(claimInput.value, 10)
  if (!cards.length) {
    toast('请先选牌', true)
    return
  }
  if (!claim || claim < 1) {
    toast('请填写宣称值', true)
    return
  }
  wsSend({ action: 'play', realCards: cards, claim })
  selected.value = {}
  claimInput.value = ''
}

function findNick(uid) {
  return room.value?.players?.find((p) => p.uid === uid)?.nickname || uid
}

async function exitRoom() {
  try {
    await apiPost('/room/exit', { roomId })
  } catch (e) {
    toast(e.message, true)
    return
  }
  closeWs()
  router.push('/lobby')
}
</script>

<template>
  <section class="view">
    <div v-if="room" class="room">
      <!-- 房间顶栏 -->
      <div class="room-bar">
        <div class="room-info">
          <span class="room-id">房间号 <b>{{ roomId }}</b></span>
          <span class="room-status" :class="room.status">{{ statusText }}</span>
          <span class="ws-dot" :class="wsOnline ? 'on' : 'off'"></span>
          <span class="muted sm">{{ wsState }}</span>
        </div>
        <div class="room-actions">
          <button class="btn ghost sm" @click="exitRoom">退出房间</button>
        </div>
      </div>

      <div class="room-layout">
        <!-- 桌面区 -->
        <div class="table-area">
          <div class="table">
            <div v-if="room.status === 'playing' && turnPlayer" class="turn-banner">
              ▶ 轮到 {{ turnPlayer.nickname }} 出牌
            </div>
            <div class="claim-zone">
              <span class="claim-label">宣称值</span>
              <span class="claim-value">{{ room.claimValue > 0 ? room.claimValue : '-' }}</span>
            </div>
            <div v-if="room.deskCards && room.deskCards.length" class="desk-cards">
              <div
                v-for="(c, i) in room.deskCards"
                :key="i"
                class="desk-card"
                :class="{ facedown: c <= 0 }"
              >{{ c > 0 ? c : '?' }}</div>
            </div>
            <div v-else class="table-msg">桌面空空如也</div>
          </div>

          <!-- 自己的手牌 -->
          <div class="hand-area">
            <div class="hand-label">我的手牌（点击选牌，再次点击取消）</div>
            <div class="hand-cards">
              <div
                v-for="(c, i) in me ? me.handCards : []"
                :key="i"
                class="hand-card"
                :class="{ selected: selected[i] }"
                @click="toggleSelect(i)"
              >{{ c }}</div>
            </div>
          </div>

          <!-- 操作区 -->
          <div class="action-bar">
            <template v-if="room.status === 'waiting'">
              <button class="btn ready-btn" @click="wsSend({ action: 'ready' })">
                {{ me && me.isReady ? '取消准备' : '准备开始' }}
              </button>
            </template>

            <template v-else-if="room.status === 'playing' && me && me.isAlive">
              <div v-if="room.turnUid === myUid" class="play-panel">
                <span class="hint">已选 <b>{{ selectedCount }}</b> 张</span>
                <input v-model="claimInput" type="number" min="1" max="13" placeholder="宣称值">
                <button class="btn primary" @click="playCards">打出</button>
              </div>
              <button
                v-else-if="room.deskCards && room.deskCards.length"
                class="btn danger"
                :disabled="!wsOnline"
                @click="wsSend({ action: 'doubt' })"
              >质疑（他说谎！）</button>
              <button v-if="room.ownerUid === myUid" class="btn ghost" @click="wsSend({ action: 'next' })">下一轮</button>
            </template>

            <template v-else-if="room.status === 'over'">
              <div class="table-msg">
                🏆 本局胜者：<b style="color: var(--gold-hi)">{{ room.winnerUid === myUid ? '你' : findNick(room.winnerUid) }}</b>
              </div>
              <button v-if="room.ownerUid === myUid" class="btn primary" @click="wsSend({ action: 'reset' })">再来一局</button>
            </template>
          </div>
        </div>

        <!-- 玩家列表 -->
        <aside class="players-panel">
          <h3 class="panel-title">酒桌座位</h3>
          <div class="players-list">
            <div
              v-for="p in sortedPlayers"
              :key="p.uid"
              class="player-item"
              :class="{ me: p.uid === myUid, turn: p.uid === room.turnUid, dead: !p.isAlive }"
            >
              <span class="player-seat">{{ p.seat }}</span>
              <span class="player-name">{{ p.nickname }}{{ p.uid === myUid ? '（我）' : '' }}</span>
              <span class="player-meta">
                <span v-if="p.uid === room.ownerUid" class="tag owner">房主</span>
                <span v-if="!p.isAlive" class="tag dead">出局</span>
                <span v-else-if="p.isReady" class="tag ready">已准备</span>
                <span v-else class="tag waiting">未准备</span>
              </span>
            </div>
          </div>
        </aside>
      </div>

      <!-- 消息广播区 -->
      <div class="log-panel">
        <h3 class="panel-title">酒馆公告</h3>
        <div class="log-list">
          <div v-for="(l, i) in logs" :key="i" class="log-item" :class="{ hl: l.hl }">
            [{{ l.time }}] {{ l.text }}
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
