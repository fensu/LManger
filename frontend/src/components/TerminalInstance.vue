<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import { api } from '../api'

const props = defineProps<{
  sessionId: string
  fontSize?: number
}>()

const emit = defineEmits<{
  (e: 'exited', sessionId: string): void
}>()

const containerRef = ref<HTMLDivElement | null>(null)
let term: Terminal | null = null
let fitAddon: FitAddon | null = null
let resizeObserver: ResizeObserver | null = null

function syncSize() {
  if (!fitAddon || !term) return
  try {
    fitAddon.fit()
    api.terminalResize(props.sessionId, term.cols, term.rows)
  } catch {
    // ignore hidden container fit errors
  }
}

async function copySelection(): Promise<boolean> {
  if (!term || !term.hasSelection()) return false
  const text = term.getSelection()
  if (!text) return false
  try {
    await api.copyText(text)
  } catch {
    await navigator.clipboard?.writeText(text)
  }
  term.clearSelection()
  return true
}

async function pasteClipboard() {
  try {
    const text = await navigator.clipboard.readText()
    if (text) {
      api.terminalWrite(props.sessionId, text)
    }
  } catch {
    // clipboard permission denied
  }
}

function onRightClick() {
  if (term?.hasSelection()) {
    copySelection()
  } else {
    pasteClipboard()
  }
}

onMounted(() => {
  if (!containerRef.value) return
  term = new Terminal({
    cursorBlink: true,
    fontSize: props.fontSize || 15,
    lineHeight: 1.25,
    rightClickSelectsWord: false,
    fontFamily: '"Cascadia Code", "JetBrains Mono", Consolas, monospace',
    theme: {
      background: '#141414',
      foreground: '#cccccc',
      cursor: '#ffffff',
      selectionBackground: '#264f78',
      black: '#1e1e1e',
      red: '#f48771',
      green: '#4ec9b0',
      yellow: '#dcdcaa',
      blue: '#569cd6',
      magenta: '#c586c0',
      cyan: '#4fc1ff',
      white: '#d4d4d4',
    },
    scrollback: 5000,
  })
  fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  term.open(containerRef.value)
  setTimeout(syncSize, 30)

  // Support Ctrl+C copy when text is selected, Ctrl+Shift+C copy, and Ctrl+V / Ctrl+Shift+V paste
  term.attachCustomKeyEventHandler((ev: KeyboardEvent) => {
    if (ev.type !== 'keydown') return true
    if (ev.ctrlKey && (ev.key === 'c' || ev.key === 'C')) {
      if (term?.hasSelection() || ev.shiftKey) {
        copySelection()
        return false
      }
      return true // send normal SIGINT when nothing selected
    }
    if (ev.ctrlKey && (ev.key === 'v' || ev.key === 'V')) {
      pasteClipboard()
      return false
    }
    return true
  })

  term.onData((data) => {
    api.terminalWrite(props.sessionId, data)
  })

  api.onEvent(`term:data:${props.sessionId}`, (chunk: string) => {
    term?.write(chunk)
  })
  api.onEvent(`term:exit:${props.sessionId}`, (reason: string) => {
    term?.writeln(`\r\n\x1b[90m[会话已结束${reason ? ': ' + reason : ''}]\x1b[0m`)
    emit('exited', props.sessionId)
  })

  resizeObserver = new ResizeObserver(() => {
    syncSize()
  })
  resizeObserver.observe(containerRef.value)
})

watch(
  () => props.fontSize,
  (sz) => {
    if (term && sz) {
      term.options.fontSize = sz
      syncSize()
    }
  }
)

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  api.offEvent(`term:data:${props.sessionId}`)
  api.offEvent(`term:exit:${props.sessionId}`)
  term?.dispose()
})
</script>

<template>
  <div
    ref="containerRef"
    class="w-full h-full bg-[#141414] px-1.5 py-1 overflow-hidden select-text"
    title="选中文本后按 Ctrl+C 或右键复制；未选中时右键或 Ctrl+V 粘贴"
    @contextmenu.prevent="onRightClick"
  />
</template>
