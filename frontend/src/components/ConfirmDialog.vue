<script setup lang="ts">
import { NModal } from 'naive-ui'
import { AlertTriangle, X } from 'lucide-vue-next'

const show = defineModel<boolean>('show', { default: false })

defineProps<{
  title: string
  message: string
  detail?: string
  confirmText?: string
  danger?: boolean
}>()

const emit = defineEmits<{
  (e: 'confirm'): void
  (e: 'cancel'): void
}>()

function onConfirm() {
  show.value = false
  emit('confirm')
}

function onCancel() {
  show.value = false
  emit('cancel')
}
</script>

<template>
  <NModal v-model:show="show" :mask-closable="true">
    <div class="w-[440px] max-w-[90vw] bg-[#1a1a1d] border border-[#34343a] rounded-[8px] shadow-2xl overflow-hidden text-[#d4d4d4]">
      <div class="px-4 py-3 border-b border-[#2a2a2f] flex items-center justify-between">
        <div class="flex items-center gap-2">
          <AlertTriangle
            :size="16"
            :class="danger ? 'text-[#f48771]' : 'text-[#dcdcaa]'"
          />
          <span class="font-semibold fs-base text-white">{{ title }}</span>
        </div>
        <button class="ide-icon-btn sm" @click="onCancel">
          <X :size="14" />
        </button>
      </div>

      <div class="px-4 py-4 space-y-2">
        <p class="fs-sm text-[#e5e5e5] leading-relaxed">{{ message }}</p>
        <div
          v-if="detail"
          class="px-2.5 py-1.5 rounded-[4px] bg-[#121214] border border-[#2a2a2f] font-mono fs-xs text-[#9cdcfe] break-all whitespace-pre-wrap"
        >
          {{ detail }}
        </div>
      </div>

      <div class="px-4 py-3 border-t border-[#2a2a2f] bg-[#151518] flex items-center justify-end gap-2">
        <button
          class="px-3.5 h-[28px] rounded-[4px] border border-[#3a3a40] hover:bg-[#2a2a30] fs-sm text-[#cccccc]"
          @click="onCancel"
        >
          取消
        </button>
        <button
          class="px-4 h-[28px] rounded-[4px] fs-sm font-medium text-white transition-colors"
          :class="
            danger
              ? 'bg-[#c93c37] hover:bg-[#dc4c46]'
              : 'bg-[#2f71e3] hover:bg-[#3f80f0]'
          "
          @click="onConfirm"
        >
          {{ confirmText || '确认执行' }}
        </button>
      </div>
    </div>
  </NModal>
</template>
