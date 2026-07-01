import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../AppSidebar.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const stylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../style.css')
const styleSource = readFileSync(stylePath, 'utf8')

describe('AppSidebar custom SVG styles', () => {
  it('does not override uploaded SVG fill or stroke colors', () => {
    expect(componentSource).toContain('.sidebar-svg-icon {')
    expect(componentSource).toContain('color: currentColor;')
    expect(componentSource).toContain('display: block;')
    expect(componentSource).not.toContain('stroke: currentColor;')
    expect(componentSource).not.toContain('fill: none;')
  })
})

describe('AppSidebar header styles', () => {
  it('does not clip the version badge dropdown', () => {
    const sidebarHeaderBlockMatch = styleSource.match(/\.sidebar-header\s*\{[\s\S]*?\n {2}\}/)
    const sidebarBrandBlockMatch = componentSource.match(/\.sidebar-brand\s*\{[\s\S]*?\n\}/)

    expect(sidebarHeaderBlockMatch).not.toBeNull()
    expect(sidebarBrandBlockMatch).not.toBeNull()
    expect(sidebarHeaderBlockMatch?.[0]).not.toContain('@apply overflow-hidden;')
    expect(sidebarBrandBlockMatch?.[0]).not.toContain('overflow: hidden;')
  })
})

describe('AppSidebar playground navigation', () => {
  it('exposes playground in the regular user navigation', () => {
    const buildSelfNavItemsMatch = componentSource.match(/function buildSelfNavItems[\s\S]*?function finalizeNav/)

    expect(buildSelfNavItemsMatch).not.toBeNull()
    expect(buildSelfNavItemsMatch?.[0]).toContain("{ path: '/playground'")
    expect(buildSelfNavItemsMatch?.[0]).not.toContain("{ path: '/admin/playground'")
  })
})

describe('PlaygroundView layout and media inputs', () => {
  const playgroundPath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../views/admin/PlaygroundView.vue')
  const playgroundSource = readFileSync(playgroundPath, 'utf8')

  it('uses the shared application shell so regular users see the sidebar', () => {
    expect(playgroundSource).toContain('<AppLayout>')
    expect(playgroundSource).toContain('</AppLayout>')
    expect(playgroundSource).toContain("import AppLayout from '@/components/layout/AppLayout.vue'")
  })

  it('keeps image and video modes available to regular users', () => {
    expect(playgroundSource).toContain('v-for="item in modeOptions"')
    expect(playgroundSource).not.toContain('v-if="isAdminPlayground" class="grid grid-cols-3')
    expect(playgroundSource).toContain("await startUserImageGeneration()")
    expect(playgroundSource).toContain("await startUserVideoGeneration()")
    expect(playgroundSource).toContain('videoSeconds')
    expect(playgroundSource).toContain("fetch('/v1/videos'")
    expect(playgroundSource).toContain('seconds: videoSecondsOptions.includes(videoSeconds.value) ? videoSeconds.value : 15')
    expect(playgroundSource).toContain("aspect_ratio: '16:9'")
    expect(playgroundSource).toContain('images: media.imageURLs')
    expect(playgroundSource).toContain('videos: media.videoURLs')
    expect(playgroundSource).toContain('audios: media.audioURL ? [media.audioURL] : []')
  })

  it('uses the selected group for user model choices and limits video seconds to supported choices', () => {
    expect(playgroundSource).toContain('videoSecondsOptions')
    expect(playgroundSource).toContain('v-for="seconds in videoSecondsOptions"')
    expect(playgroundSource).toContain('[5, 10, 15]')
    expect(playgroundSource).toContain('selectedGroupId')
    expect(playgroundSource).toContain("{{ t('admin.playground.group') }}")
    expect(playgroundSource).toContain("import userGroupsAPI from '@/api/groups'")
    expect(playgroundSource).toContain('userGroupsAPI.getAvailable()')
    expect(playgroundSource).toContain("fetch('/v1/models'")
    expect(playgroundSource).toContain('await ensureSelectedGroupApiKey()')
    expect(playgroundSource).toContain("keysAPI.create(`playground-temp-${selectedGroupId.value}`")
    expect(playgroundSource).toContain('apiKeys.value = [created, ...apiKeys.value]')
    expect(playgroundSource).toContain('const filteredModels = computed(() => models.value.filter((model) => isModelAllowedForMode(model.id, mode.value)))')
    expect(playgroundSource).toContain('const isModelAllowedForMode = (modelId: string, currentMode: PlaygroundMode)')
    expect(playgroundSource).not.toContain("from '@/api/channels'")
    expect(playgroundSource).not.toContain('userChannelsAPI.getAvailable')
    expect(playgroundSource).not.toContain('type="number"')
  })

  it('accepts uploaded media files instead of media URLs', () => {
    expect(playgroundSource).toContain('type="file"')
    expect(playgroundSource).toContain('accept="image/*"')
    expect(playgroundSource).toContain('accept="video/*"')
    expect(playgroundSource).toContain('accept="audio/*"')
    expect(playgroundSource).toContain('fileToDataURL')
    expect(playgroundSource).not.toContain('type="url"')
    expect(playgroundSource).not.toContain('imageInputUrls')
    expect(playgroundSource).not.toContain('videoInputUrls')
    expect(playgroundSource).not.toContain('audioInputUrl')
  })

  it('reads media responses as streams and only marks success after media is found', () => {
    expect(playgroundSource).toContain('readMediaResponseBody')
    expect(playgroundSource).toContain("response.body?.getReader()")
    expect(playgroundSource).toContain("contentType.includes('text/event-stream')")
    expect(playgroundSource).toContain('handleMediaStreamLines')
    expect(playgroundSource).toContain('collectMediaFromText')
    expect(playgroundSource).toContain('extractVideoTaskInfo')
    expect(playgroundSource).toContain('pollVideoTask')
    expect(playgroundSource).toContain("fetch(`/v1/videos/${encodeURIComponent(taskId)}`")
    expect(playgroundSource).toContain("`/v1/videos/${encodeURIComponent(task.taskId)}/content`")
    expect(playgroundSource).toContain("status.value = 'error'")
    expect(playgroundSource).toContain("t('admin.playground.noMediaResult')")
  })

  it('shows media loading state and stores generation history', () => {
    expect(playgroundSource).toContain('mediaGenerating')
    expect(playgroundSource).toContain("t('admin.playground.mediaGenerating')")
    expect(playgroundSource).toContain('mediaProgress')
    expect(playgroundSource).toContain("width: `${mediaProgress}%`")
    expect(playgroundSource).toContain('startMediaHistory')
    expect(playgroundSource).toContain("status: 'running'")
    expect(playgroundSource).toContain('mediaHistoryStorageKey')
    expect(playgroundSource).toContain('finishActiveMediaHistory')
    expect(playgroundSource).toContain('window.localStorage.setItem')
    expect(playgroundSource).toContain("t('admin.playground.mediaHistory')")
  })
})
