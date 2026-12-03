<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { EditorView, keymap } from '@codemirror/view'
import { EditorState } from '@codemirror/state'
import { basicSetup } from 'codemirror'
import { oneDark } from '@codemirror/theme-one-dark'
import { yaml } from '@codemirror/lang-yaml'
import { json } from '@codemirror/lang-json'
import { StreamLanguage } from '@codemirror/language'
import { nginx } from '@codemirror/legacy-modes/mode/nginx'
import { properties } from '@codemirror/legacy-modes/mode/properties'
import { shell } from '@codemirror/legacy-modes/mode/shell'
import { Save, RotateCcw, X, RotateCw, FileCode2 } from 'lucide-vue-next'
import type { EditorFileState } from '../types'

const props = defineProps<{
  file: EditorFileState
  saving: boolean
}>()

const emit = defineEmits<{
  (e: 'update:content', value: string): void
  (e: 'save', content: string): void
  (e: 'reload'): void
  (e: 'close'): void
  (e: 'restart-container'): void
}>()

const editorRoot = ref<HTMLDivElement | null>(null)
const showRestartPrompt = ref(false)
let view: EditorView | null = null

const isDirty = computed(() => props.file.content !== props.file.originalContent)

function detectLanguage(path: string) {
  const p = path.toLowerCase()
  if (p.endsWith('.yml') || p.endsWith('.yaml')) return yaml()
  if (p.endsWith('.json')) return json()
  if (p.includes('nginx') || p.endsWith('.conf')) return StreamLanguage.define(nginx)
  if (p.endsWith('.sh') || p.endsWith('.bash')) return StreamLanguage.define(shell)
  return StreamLanguage.define(properties)
}

const ideTheme = EditorView.theme({
  '&': {
    height: '100%',
    fontSize: 'var(--fs-sm)',
    backgroundColor: '#1e1e1e',
  },
  '.cm-scroller': {
    fontFamily: '"Cascadia Code", "JetBrains Mono", Consolas, monospace',
    overflow: 'auto',
  },
  '.cm-gutters': {
    backgroundColor: '#1e1e1e',
    borderRight: '1px solid #2b2b2b',
    color: '#6e7681',
  },
})

function handleSave() {
  if (!view || props.saving) return
  const text = view.state.doc.toString()
  emit('save', text)
  showRestartPrompt.value = true
}

function mountEditor() {
  if (!editorRoot.value) return
  if (view) {
    view.destroy()
    view = null
  }
  const state = EditorState.create({
    doc: props.file.content,
    extensions: [
      basicSetup,
      oneDark,
      ideTheme,
      detectLanguage(props.file.remotePath),
      keymap.of([
        {
          key: 'Mod-s',
          run: () => {
            handleSave()
            return true
          },
        },
      ]),
      EditorView.updateListener.of((update) => {
        if (update.docChanged) {
          emit('update:content', update.state.doc.toString())
        }
      }),
    ],
  })
  view = new EditorView({
    state,
    parent: editorRoot.value,
  })
}

onMounted(() => {
  mountEditor()
})

watch(
  () => `${props.file.serverId}:${props.file.remotePath}:${props.file.originalContent.length}`,
  () => {
    showRestartPrompt.value = false
    mountEditor()
  }
)

onBeforeUnmount(() => {
  if (view) {
    view.destroy()
    view = null
  }
})
</script>

<template>
  <section class="h-full bg-[#1e1e1e] border-l border-[#2b2b2b] flex flex-col overflow-hidden">
    <!-- Compact 36px Editor Header -->
    <header class="h-[36px] px-2.5 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between gap-2 shrink-0">
      <div class="flex items-center gap-1.5 min-w-0">
        <FileCode2 :size="13" class="text-[#dcdcaa] shrink-0" />
        <span class="text-[12px] font-medium text-[#e5e5e5] truncate">{{ file.title }}</span>
        <span v-if="isDirty" class="w-2 h-2 rounded-full bg-[#e5c07b] shrink-0" title="有未保存修改" />
        <span class="text-[10px] font-mono text-[#7a7a7a] truncate" :title="file.remotePath">
          {{ file.remotePath }}
        </span>
      </div>

      <div class="flex items-center gap-0.5 shrink-0">
        <button
          class="ide-icon-btn accent"
          :disabled="saving || !isDirty"
          title="保存并写回服务器 (Ctrl+S)"
          @click="handleSave"
        >
          <Save :size="13" />
        </button>
        <button
          class="ide-icon-btn"
          title="重新从服务器读取"
          @click="emit('reload')"
        >
          <RotateCcw :size="13" />
        </button>
        <button
          class="ide-icon-btn"
          title="关闭编辑器"
          @click="emit('close')"
        >
          <X :size="14" />
        </button>
      </div>
    </header>

    <!-- Non-intrusive inline restart prompt after saving -->
    <div
      v-if="showRestartPrompt && !saving && !isDirty"
      class="px-2.5 py-1.5 bg-[#04395e]/70 border-b border-[#0078d4]/60 flex items-center justify-between text-[11px] shrink-0"
    >
      <span class="text-[#d4d4d4]">
        已写回服务器，是否立即重启 <strong class="font-mono text-white">{{ file.containerName }}</strong>？
      </span>
      <div class="flex items-center gap-1">
        <button
          class="ide-icon-btn sm warn"
          title="立即重启容器"
          @click="emit('restart-container'); showRestartPrompt = false"
        >
          <RotateCw :size="12" />
        </button>
        <button
          class="ide-icon-btn sm"
          title="忽略"
          @click="showRestartPrompt = false"
        >
          <X :size="12" />
        </button>
      </div>
    </div>

    <!-- CodeMirror 6 Mount Container -->
    <div ref="editorRoot" class="flex-1 overflow-hidden select-text" />
  </section>
</template>
