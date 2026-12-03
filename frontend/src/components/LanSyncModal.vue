<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal } from 'naive-ui'
import { GitMerge, X, Check, ShieldCheck, AlertCircle, Plus, ArrowRight } from 'lucide-vue-next'
import type {
  ApplySyncRequest,
  NoteDecision,
  ProjectDecision,
  SyncDiffResult,
} from '../types'
import { getRoleMeta } from '../types'

const show = defineModel<boolean>('show', { default: false })

const props = defineProps<{
  diff: SyncDiffResult | null
  applying: boolean
}>()

const emit = defineEmits<{
  (e: 'apply', req: ApplySyncRequest): void
}>()

const noteActions = ref<Record<string, 'take_remote' | 'keep_local'>>({})
const projActions = ref<Record<string, 'merge_keep_local' | 'merge_take_remote' | 'keep_local'>>({})

watch(
  () => props.diff,
  (d) => {
    noteActions.value = {}
    projActions.value = {}
    if (!d) return
    for (const n of d.noteDiffs || []) {
      if (n.status === 'new') {
        noteActions.value[n.key] = 'take_remote'
      } else {
        noteActions.value[n.key] = 'keep_local'
      }
    }
    for (const p of d.projectDiffs || []) {
      if (p.status === 'new') {
        projActions.value[p.projectName] = 'merge_take_remote'
      } else {
        projActions.value[p.projectName] = 'merge_keep_local'
      }
    }
  },
  { immediate: true }
)

function acceptNewOnly() {
  if (!props.diff) return
  for (const n of props.diff.noteDiffs) {
    noteActions.value[n.key] = n.status === 'new' ? 'take_remote' : 'keep_local'
  }
  for (const p of props.diff.projectDiffs) {
    projActions.value[p.projectName] = p.status === 'new' ? 'merge_take_remote' : 'keep_local'
  }
}

function acceptAllRemote() {
  if (!props.diff) return
  for (const n of props.diff.noteDiffs) {
    if (n.status !== 'missing_server') noteActions.value[n.key] = 'take_remote'
  }
  for (const p of props.diff.projectDiffs) {
    projActions.value[p.projectName] = 'merge_take_remote'
  }
}

function keepAllLocal() {
  if (!props.diff) return
  for (const n of props.diff.noteDiffs) {
    noteActions.value[n.key] = 'keep_local'
  }
  for (const p of props.diff.projectDiffs) {
    projActions.value[p.projectName] = 'keep_local'
  }
}

const selectedNotesCount = computed(() => {
  if (!props.diff) return 0
  return props.diff.noteDiffs.filter(
    (n) => n.status !== 'missing_server' && noteActions.value[n.key] === 'take_remote'
  ).length
})

const selectedProjectsCount = computed(() => {
  if (!props.diff) return 0
  return props.diff.projectDiffs.filter(
    (p) => projActions.value[p.projectName] && projActions.value[p.projectName] !== 'keep_local'
  ).length
})

const totalChanges = computed(() => selectedNotesCount.value + selectedProjectsCount.value)

function submitMerge() {
  if (!props.diff) return
  const notes: NoteDecision[] = props.diff.noteDiffs
    .filter((n) => n.status !== 'missing_server')
    .map((n) => ({
      serverId: n.serverId,
      containerName: n.containerName,
      action: noteActions.value[n.key] || 'keep_local',
      remoteRemark: n.remoteRemark,
      remoteTags: n.remoteTags,
    }))

  const projects: ProjectDecision[] = props.diff.projectDiffs.map((p) => ({
    projectName: p.projectName,
    action: projActions.value[p.projectName] || 'keep_local',
    remoteProject: p.remoteProject,
  }))

  emit('apply', { notes, projects })
}
</script>

<template>
  <NModal v-model:show="show" :mask-closable="true">
    <div
      v-if="diff"
      class="w-[880px] max-w-[94vw] bg-[#16161a] border border-[#32323a] rounded-[8px] shadow-2xl overflow-hidden text-[#d4d4d4] flex flex-col max-h-[86vh]"
    >
      <!-- Header -->
      <div class="px-4 py-3 border-b border-[#26262e] bg-[#121216] flex items-center justify-between shrink-0">
        <div class="flex items-center gap-2.5 min-w-0">
          <GitMerge :size="17" class="text-[#4fc1ff] shrink-0" />
          <span class="font-semibold fs-base text-white truncate">
            协作同步对比 · {{ diff.peerName }}
          </span>
          <span class="fs-xs font-mono text-[#7a7a85]">({{ diff.peerAddr }})</span>
          <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-[#4ec9b0]/10 text-[#4ec9b0] fs-xs shrink-0">
            <ShieldCheck :size="11" />
            不含密码/私钥
          </span>
        </div>
        <button class="ide-icon-btn sm" @click="show = false"><X :size="15" /></button>
      </div>

      <!-- Quick Batch Toolbar -->
      <div class="px-4 py-2 border-b border-[#24242c] bg-[#141418] flex items-center justify-between gap-2 flex-wrap shrink-0">
        <span class="fs-xs text-[#8a8a96]">
          逐条确认每一项变更，或使用右侧快捷策略一键决策：
        </span>
        <div class="flex items-center gap-1.5">
          <button
            class="px-2.5 h-[24px] rounded-[4px] bg-[#1f2937] hover:bg-[#2a384b] border border-[#334155] text-[#93c5fd] fs-xs"
            @click="acceptNewOnly"
          >
            仅采用全部新增
          </button>
          <button
            class="px-2.5 h-[24px] rounded-[4px] bg-[#1d2e28] hover:bg-[#264037] border border-[#2f5246] text-[#4ec9b0] fs-xs"
            @click="acceptAllRemote"
          >
            全部以对方为准
          </button>
          <button
            class="px-2.5 h-[24px] rounded-[4px] bg-[#222228] hover:bg-[#2d2d35] border border-[#363640] text-[#b0b0ba] fs-xs"
            @click="keepAllLocal"
          >
            全部保留我的
          </button>
        </div>
      </div>

      <!-- Diff Body -->
      <div class="flex-1 overflow-y-auto p-4 space-y-5">
        <!-- Empty diff -->
        <div
          v-if="diff.noteDiffs.length === 0 && diff.projectDiffs.length === 0"
          class="py-12 text-center space-y-2"
        >
          <div class="fs-base text-[#4ec9b0] font-medium">双方配置完全一致，无需合并</div>
          <div class="fs-xs text-[#7a7a85]">所有容器备注与项目分组均已同步</div>
        </div>

        <!-- 1. Container Notes Diff -->
        <div v-if="diff.noteDiffs.length > 0" class="space-y-2">
          <div class="fs-sm font-semibold text-white flex items-center gap-2">
            <span>容器备注变更</span>
            <span class="fs-xs font-mono text-[#7a7a85]">({{ diff.noteDiffs.length }})</span>
          </div>

          <div class="rounded-[6px] border border-[#282830] bg-[#111114] divide-y divide-[#202026]">
            <div
              v-for="n in diff.noteDiffs"
              :key="n.key"
              class="p-3 space-y-2"
            >
              <div class="flex items-center justify-between gap-2 flex-wrap">
                <div class="flex items-center gap-2 min-w-0">
                  <span
                    class="px-1.5 py-0.5 rounded-[2px] fs-xs font-medium shrink-0"
                    :class="
                      n.status === 'new'
                        ? 'bg-[#4ec9b0]/15 text-[#4ec9b0]'
                        : n.status === 'conflict'
                          ? 'bg-[#dcdcaa]/15 text-[#dcdcaa]'
                          : 'bg-[#858585]/20 text-[#999]'
                    "
                  >
                    {{ n.status === 'new' ? '新增' : n.status === 'conflict' ? '冲突' : '本地无此主机' }}
                  </span>
                  <span class="font-mono fs-sm font-medium text-white truncate">{{ n.containerName }}</span>
                  <span class="font-mono fs-xs text-[#7a7a85]">
                    @ {{ n.serverName ? `${n.serverName} (${n.serverHost})` : n.serverHost }}
                  </span>
                </div>

                <!-- Per-item decision toggle -->
                <div
                  v-if="n.status !== 'missing_server'"
                  class="inline-flex p-0.5 rounded-full bg-[#1a1a20] border border-[#2e2e38] shrink-0"
                >
                  <button
                    class="px-2.5 h-[22px] rounded-full fs-xs transition-colors"
                    :class="noteActions[n.key] === 'take_remote' ? 'bg-[#2f71e3] text-white font-medium' : 'text-[#888894]'"
                    @click="noteActions[n.key] = 'take_remote'"
                  >
                    采用对方
                  </button>
                  <button
                    class="px-2.5 h-[22px] rounded-full fs-xs transition-colors"
                    :class="noteActions[n.key] === 'keep_local' ? 'bg-[#32323c] text-white font-medium' : 'text-[#888894]'"
                    @click="noteActions[n.key] = 'keep_local'"
                  >
                    保留我的
                  </button>
                </div>
                <span v-else class="fs-xs text-[#7a7a85] inline-flex items-center gap-1">
                  <AlertCircle :size="12" /> 请先在本地添加该服务器
                </span>
              </div>

              <!-- Side-by-side Git diff -->
              <div class="grid grid-cols-2 gap-2 font-mono fs-xs">
                <div class="px-2.5 py-1.5 rounded-[4px] bg-[#18181d] border border-[#26262e]">
                  <div class="text-[#757582] mb-0.5">我的备注</div>
                  <div :class="n.localRemark ? 'text-[#cccccc]' : 'text-[#555] italic'">
                    {{ n.localRemark || '(空)' }}
                  </div>
                </div>
                <div class="px-2.5 py-1.5 rounded-[4px] bg-[#13221d] border border-[#214237]">
                  <div class="text-[#4ec9b0]/80 mb-0.5">同事备注 ({{ diff.peerName }})</div>
                  <div class="text-[#e5e5e5]">{{ n.remoteRemark }}</div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 2. Projects Diff -->
        <div v-if="diff.projectDiffs.length > 0" class="space-y-2">
          <div class="fs-sm font-semibold text-white flex items-center gap-2">
            <span>项目分组与容器编排变更</span>
            <span class="fs-xs font-mono text-[#7a7a85]">({{ diff.projectDiffs.length }})</span>
          </div>

          <div class="rounded-[6px] border border-[#282830] bg-[#111114] divide-y divide-[#202026]">
            <div
              v-for="p in diff.projectDiffs"
              :key="p.projectName"
              class="p-3 space-y-2.5"
            >
              <div class="flex items-center justify-between gap-2 flex-wrap">
                <div class="flex items-center gap-2 min-w-0">
                  <span
                    class="px-1.5 py-0.5 rounded-[2px] fs-xs font-medium shrink-0"
                    :class="p.status === 'new' ? 'bg-[#4ec9b0]/15 text-[#4ec9b0]' : 'bg-[#dcdcaa]/15 text-[#dcdcaa]'"
                  >
                    {{ p.status === 'new' ? '新项目' : '同名项目合并' }}
                  </span>
                  <span class="fs-base font-semibold text-white">{{ p.projectName }}</span>
                  <span class="fs-xs font-mono text-[#7a7a85]">
                    (本地 {{ p.localCount }} / 对方 {{ p.remoteCount }} 容器)
                  </span>
                </div>

                <!-- 3-way merge decision -->
                <div class="inline-flex p-0.5 rounded-full bg-[#1a1a20] border border-[#2e2e38] shrink-0">
                  <template v-if="p.status === 'new'">
                    <button
                      class="px-2.5 h-[22px] rounded-full fs-xs transition-colors"
                      :class="projActions[p.projectName] !== 'keep_local' ? 'bg-[#2f71e3] text-white font-medium' : 'text-[#888894]'"
                      @click="projActions[p.projectName] = 'merge_take_remote'"
                    >
                      导入项目
                    </button>
                    <button
                      class="px-2.5 h-[22px] rounded-full fs-xs transition-colors"
                      :class="projActions[p.projectName] === 'keep_local' ? 'bg-[#32323c] text-white font-medium' : 'text-[#888894]'"
                      @click="projActions[p.projectName] = 'keep_local'"
                    >
                      跳过
                    </button>
                  </template>
                  <template v-else>
                    <button
                      class="px-2.5 h-[22px] rounded-full fs-xs transition-colors"
                      :class="projActions[p.projectName] === 'merge_keep_local' ? 'bg-[#2f71e3] text-white font-medium' : 'text-[#888894]'"
                      title="保留我现有的角色与描述，仅把对方多出来的容器与书签合并进来"
                      @click="projActions[p.projectName] = 'merge_keep_local'"
                    >
                      合并 (以我为主)
                    </button>
                    <button
                      class="px-2.5 h-[22px] rounded-full fs-xs transition-colors"
                      :class="projActions[p.projectName] === 'merge_take_remote' ? 'bg-[#2a7b5f] text-white font-medium' : 'text-[#888894]'"
                      title="合并对方容器，且冲突的角色标签与项目描述以对方为准"
                      @click="projActions[p.projectName] = 'merge_take_remote'"
                    >
                      合并 (以对方为准)
                    </button>
                    <button
                      class="px-2.5 h-[22px] rounded-full fs-xs transition-colors"
                      :class="projActions[p.projectName] === 'keep_local' ? 'bg-[#32323c] text-white font-medium' : 'text-[#888894]'"
                      @click="projActions[p.projectName] = 'keep_local'"
                    >
                      保留我的
                    </button>
                  </template>
                </div>
              </div>

              <!-- Detailed container diff list -->
              <div class="space-y-1.5 font-mono fs-xs">
                <div v-if="(p.addedContainers || []).length > 0" class="flex flex-wrap items-center gap-1.5">
                  <span class="text-[#4ec9b0] inline-flex items-center gap-0.5"><Plus :size="11" /> 新增容器:</span>
                  <span
                    v-for="c in (p.addedContainers || [])"
                    :key="c"
                    class="px-1.5 py-0.5 rounded-[2px] bg-[#4ec9b0]/10 border border-[#4ec9b0]/25 text-[#d4f5ee]"
                  >
                    {{ c }}
                  </span>
                </div>

                <div v-if="(p.roleChanges || []).length > 0" class="flex flex-wrap items-center gap-1.5">
                  <span class="text-[#dcdcaa]">角色差异:</span>
                  <span
                    v-for="rc in (p.roleChanges || [])"
                    :key="`${rc.serverHost}-${rc.containerName}`"
                    class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] bg-[#dcdcaa]/10 border border-[#dcdcaa]/25 text-[#e5e5e5]"
                  >
                    {{ rc.containerName }}: {{ getRoleMeta(rc.localRole).short }}
                    <ArrowRight :size="10" />
                    {{ getRoleMeta(rc.remoteRole).short }}
                  </span>
                </div>

                <div v-if="(p.unmatchedServers || []).length > 0" class="text-[#f48771]/90">
                  注意：对方项目包含你本地未配置的主机 ({{ (p.unmatchedServers || []).join(', ') }})，这些主机上的容器将自动跳过。
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="px-4 py-3 border-t border-[#26262e] bg-[#121216] flex items-center justify-between shrink-0">
        <span class="fs-xs font-mono text-[#8a8a96]">
          待应用：更新 <strong class="text-[#4fc1ff]">{{ selectedNotesCount }}</strong> 条备注 ·
          合并 <strong class="text-[#4ec9b0]">{{ selectedProjectsCount }}</strong> 个项目
        </span>
        <div class="flex items-center gap-2">
          <button
            class="px-3.5 h-[30px] rounded-[4px] border border-[#34343f] hover:bg-[#25252e] fs-sm"
            @click="show = false"
          >
            取消
          </button>
          <button
            class="flex items-center gap-1.5 px-4 h-[30px] rounded-[4px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-sm font-medium disabled:opacity-40"
            :disabled="applying || totalChanges === 0"
            @click="submitMerge"
          >
            <Check :size="14" />
            <span>{{ applying ? '合并中...' : `确认应用合并 (${totalChanges})` }}</span>
          </button>
        </div>
      </div>
    </div>
  </NModal>
</template>
