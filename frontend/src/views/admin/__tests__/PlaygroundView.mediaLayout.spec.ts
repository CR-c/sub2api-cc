import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import PlaygroundView from '../PlaygroundView.vue'

const { listAccounts, getAvailableModels, listKeys, createKey, getAvailableGroups, routePath } = vi.hoisted(() => ({
  listAccounts: vi.fn(),
  getAvailableModels: vi.fn(),
  listKeys: vi.fn(),
  createKey: vi.fn(),
  getAvailableGroups: vi.fn(),
  routePath: { value: '/admin/playground' },
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      list: listAccounts,
      getAvailableModels,
    },
  },
}))

vi.mock('@/api/keys', () => ({
  default: {
    list: listKeys,
    create: createKey,
  },
}))

vi.mock('@/api/groups', () => ({
  default: {
    getAvailable: getAvailableGroups,
  },
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({
    path: routePath.value,
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, string | number>) => {
        if (key === 'admin.playground.videoSecondsOption') return `${params?.seconds} seconds`
        const map: Record<string, string> = {
          'admin.playground.title': 'Playground',
          'admin.playground.description': 'desc',
          'admin.playground.refreshAccounts': 'Refresh accounts',
          'admin.playground.account': 'Account',
          'admin.playground.selectAccount': 'Select account',
          'admin.playground.group': 'Group',
          'admin.playground.selectGroup': 'Select group',
          'admin.playground.model': 'Model',
          'admin.playground.selectModel': 'Select model',
          'admin.playground.prompt': 'Prompt',
          'admin.playground.run': 'Run',
          'admin.playground.running': 'Running',
          'admin.playground.output': 'Output',
          'admin.playground.media': 'Media',
          'admin.playground.emptyOutput': 'Select an account and model.',
          'admin.playground.emptyMedia': 'Image or video results will appear here.',
          'admin.playground.noImagesYet': 'No images yet',
          'admin.playground.noVideosYet': 'No videos yet',
          'admin.playground.generatedImagesHint': 'Generated images will appear here.',
          'admin.playground.generatedVideosHint': 'Video tasks will appear here.',
          'admin.playground.mediaGenerating': 'Generating...',
          'admin.playground.mediaHistory': 'Generation history',
          'admin.playground.clearHistory': 'Clear',
          'admin.playground.download': 'Download',
          'admin.playground.modeText': 'Text',
          'admin.playground.modeImage': 'Image',
          'admin.playground.modeVideo': 'Video',
          'admin.playground.textPromptPlaceholder': 'Text prompt',
          'admin.playground.imagePromptPlaceholder': 'Image prompt',
          'admin.playground.videoPromptPlaceholder': 'Video prompt',
          'admin.playground.defaultImagePrompt': 'Image prompt',
          'admin.playground.defaultVideoPrompt': 'Video prompt',
          'admin.playground.imageInputs': 'Reference images',
          'admin.playground.videoInputs': 'Reference videos',
          'admin.playground.audioInput': 'Reference audio',
          'admin.playground.videoSeconds': 'Video duration',
          'admin.playground.maxImages': 'Up to 4',
          'admin.playground.maxVideos': 'Up to 3',
          'admin.playground.status.idle': 'Idle',
          'admin.playground.status.running': 'Running',
          'admin.playground.status.success': 'Success',
          'admin.playground.status.error': 'Error',
          'common.loading': 'Loading',
        }
        return map[key] ?? key
      },
    }),
  }
})

const AppLayoutStub = { template: '<div><slot /></div>' }

const mountView = async () => {
  const wrapper = mount(PlaygroundView, {
    global: {
      stubs: {
        AppLayout: AppLayoutStub,
      },
    },
  })
  await flushPromises()
  return wrapper
}

describe('PlaygroundView media layout', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    routePath.value = '/admin/playground'
    window.localStorage.clear()
    listAccounts.mockResolvedValue({
      items: [{ id: 1, name: '大香蕉', platform: 'openai', type: 'upstream' }],
    })
    listKeys.mockResolvedValue({
      items: [{ id: 76, name: '即梦 key', key: 'sk-live-test', status: 'active', group_id: 23 }],
    })
    createKey.mockResolvedValue({ id: 77, name: 'temp', key: 'sk-temp-test', status: 'active', group_id: 23 })
    getAvailableGroups.mockResolvedValue([{ id: 23, name: '即梦视频' }])
    getAvailableModels.mockResolvedValue([
      { id: 'gpt-4.1', display_name: 'GPT 4.1', type: 'model', created_at: '' },
      { id: 'gemini-3.1-flash-image', display_name: 'Banana Image', type: 'model', created_at: '' },
      { id: 'video-ds-2.0', display_name: 'Video DS 2.0', type: 'model', created_at: '' },
      { id: 'video-ds-2.0-fast', display_name: 'Video DS', type: 'model', created_at: '' },
    ])
    vi.stubGlobal('URL', {
      ...URL,
      createObjectURL: vi.fn(() => 'blob:playground-video'),
    })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ data: [] }),
      text: async () => '',
      headers: new Headers({ 'content-type': 'application/json' }),
    }))
  })

  it('keeps the response console for text mode only', async () => {
    const wrapper = await mountView()

    expect(wrapper.find('[data-test="playground-output-console"]').exists()).toBe(true)

    await wrapper.findAll('button').find((button) => button.text() === 'Image')?.trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-test="playground-output-console"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="playground-media-workspace"]').text()).toContain('No images yet')

    await wrapper.findAll('button').find((button) => button.text() === 'Video')?.trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-test="playground-output-console"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="playground-media-workspace"]').text()).toContain('No videos yet')
  })

  it('migrates image and video history into separate stores and renders download actions', async () => {
    window.localStorage.setItem('sub2api.playground.mediaHistory.v1', JSON.stringify([
      {
        id: 'img-1',
        kind: 'image',
        url: 'https://example.com/generated.png',
        model: 'gemini-3.1-flash-image',
        prompt: 'image prompt',
        createdAt: '2026-06-30 09:20:00',
        status: 'success',
        progress: 100,
      },
      {
        id: 'vid-1',
        kind: 'video',
        url: 'https://example.com/generated.mp4',
        model: 'video-ds-2.0-fast',
        prompt: 'video prompt',
        createdAt: '2026-06-30 09:21:00',
        status: 'success',
        progress: 100,
      },
    ]))

    const wrapper = await mountView()

    await wrapper.findAll('button').find((button) => button.text() === 'Image')?.trigger('click')
    await flushPromises()

    const imageWorkspace = wrapper.find('[data-test="playground-media-workspace"]')
    expect(imageWorkspace.text()).toContain('image prompt')
    expect(imageWorkspace.text()).not.toContain('video prompt')
    expect(imageWorkspace.find('[data-test="media-history-download"]').exists()).toBe(true)

    await wrapper.findAll('button').find((button) => button.text() === 'Video')?.trigger('click')
    await flushPromises()

    const videoWorkspace = wrapper.find('[data-test="playground-media-workspace"]')
    expect(videoWorkspace.text()).toContain('video prompt')
    expect(videoWorkspace.text()).not.toContain('image prompt')
    expect(videoWorkspace.find('[data-test="media-history-download"]').exists()).toBe(true)

    const imageHistory = JSON.parse(window.localStorage.getItem('sub2api.playground.imageHistory.v1') || '[]')
    const videoHistory = JSON.parse(window.localStorage.getItem('sub2api.playground.videoHistory.v1') || '[]')
    expect(imageHistory).toHaveLength(1)
    expect(videoHistory).toHaveLength(1)
    expect(imageHistory[0].kind).toBe('image')
    expect(videoHistory[0].kind).toBe('video')
  })

  it('treats newly added Banana image models as image models', async () => {
    routePath.value = '/playground'
    getAvailableGroups.mockResolvedValue([
      { id: 15, name: '大香蕉生图', platform: 'openai', status: 'active', allow_image_generation: true },
    ])
    listKeys.mockResolvedValue({
      items: [{ id: 88, name: '大香蕉 key', key: 'sk-banana-test', status: 'active', group_id: 15 }],
    })
    const fetchMock = vi.fn(async (url: string) => {
      if (url === '/v1/models') {
        return {
          ok: true,
          json: async () => ({
            data: [
              { id: 'gpt-4.1', object: 'model' },
              { id: 'gpt-image-2', object: 'model' },
              { id: 'gpt-image-2-all', object: 'model' },
              { id: 'video-ds-2.0', object: 'model' },
            ],
          }),
          text: async () => '',
          headers: new Headers({ 'content-type': 'application/json' }),
        }
      }
      throw new Error(`Unexpected fetch ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = await mountView()
    await flushPromises()

    await wrapper.findAll('button').find((button) => button.text() === 'Image')?.trigger('click')
    await flushPromises()

    const imageOptions = wrapper.findAll('select')[1].findAll('option').map((option) => option.text())
    expect(imageOptions).toContain('gpt-image-2')
    expect(imageOptions).toContain('gpt-image-2-all')
    expect(imageOptions).not.toContain('gpt-4.1')
    expect(imageOptions).not.toContain('video-ds-2.0')

    await wrapper.findAll('button').find((button) => button.text() === 'Video')?.trigger('click')
    await flushPromises()

    const videoOptions = wrapper.findAll('select')[1].findAll('option').map((option) => option.text())
    expect(videoOptions).toContain('video-ds-2.0')
    expect(videoOptions).not.toContain('gpt-image-2')
    expect(videoOptions).not.toContain('gpt-image-2-all')
  })

  it('finishes a queued video task when polling returns nested Jimeng 2.0 output URLs', async () => {
    routePath.value = '/playground'
    const encoder = new TextEncoder()
    const fetchMock = vi.fn(async (url: string) => {
      if (url === '/v1/models') {
        return {
          ok: true,
          json: async () => ({
            data: [
              { id: 'gpt-4.1', object: 'model' },
              { id: 'gemini-3.1-flash-image', object: 'model' },
              { id: 'video-ds-2.0', object: 'model' },
              { id: 'video-ds-2.0-fast', object: 'model' },
            ],
          }),
          text: async () => '',
          headers: new Headers({ 'content-type': 'application/json' }),
        }
      }
      if (url === '/v1/videos') {
        return {
          ok: true,
          body: new ReadableStream({
            start(controller) {
              controller.enqueue(encoder.encode(JSON.stringify({
                id: 'task_0PMYtTF6PyItFyGwev2bnXR86tFAKvg4',
                task_id: 'task_0PMYtTF6PyItFyGwev2bnXR86tFAKvg4',
                object: 'video',
                model: 'video-ds-2.0',
                status: 'queued',
                progress: 0,
              })))
              controller.close()
            },
          }),
          headers: new Headers({ 'content-type': 'application/json' }),
          text: async () => '',
        }
      }
      if (url === '/v1/videos/task_0PMYtTF6PyItFyGwev2bnXR86tFAKvg4') {
        return {
          ok: true,
          json: async () => ({
            id: 'task_0PMYtTF6PyItFyGwev2bnXR86tFAKvg4',
            task_id: 'task_0PMYtTF6PyItFyGwev2bnXR86tFAKvg4',
            object: 'video',
            model: 'video-ds-2.0',
            status: 'completed',
            progress: 100,
            result: {
              output: {
                outputUrls: ['https://update.asiot.top/runtime-assets/generated-videos/result.mp4'],
              },
            },
          }),
          text: async () => '',
        }
      }
      if (url === '/v1/videos/task_0PMYtTF6PyItFyGwev2bnXR86tFAKvg4/content') {
        return {
          ok: true,
          blob: async () => new Blob(['mp4-data'], { type: 'video/mp4' }),
          text: async () => '',
        }
      }
      throw new Error(`Unexpected fetch ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = await mountView()
    await wrapper.findAll('button').find((button) => button.text() === 'Video')?.trigger('click')
    await flushPromises()

    const modelSelect = wrapper.findAll('select')[1]
    await modelSelect.setValue('video-ds-2.0')
    await wrapper.find('textarea').setValue('A cinematic test video')
    await wrapper.findAll('button').find((button) => button.text() === 'Run')?.trigger('click')
    await flushPromises()
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledWith('/v1/videos', expect.objectContaining({
      method: 'POST',
      body: expect.stringContaining('"model":"video-ds-2.0"'),
    }))
    expect(fetchMock).toHaveBeenCalledWith('/v1/videos/task_0PMYtTF6PyItFyGwev2bnXR86tFAKvg4', expect.any(Object))
    expect(fetchMock).toHaveBeenCalledWith('/v1/videos/task_0PMYtTF6PyItFyGwev2bnXR86tFAKvg4/content', expect.objectContaining({
      headers: { Authorization: 'Bearer sk-live-test' },
    }))
    expect(wrapper.find('video').attributes('src')).toBe('blob:playground-video')
    expect(wrapper.find('[data-test="media-history-download"]').attributes('href')).toBe('https://update.asiot.top/runtime-assets/generated-videos/result.mp4')
    const videoHistory = JSON.parse(window.localStorage.getItem('sub2api.playground.videoHistory.v1') || '[]')
    expect(videoHistory[0]).toMatchObject({
      kind: 'video',
      status: 'success',
      url: 'https://update.asiot.top/runtime-assets/generated-videos/result.mp4',
      model: 'video-ds-2.0',
    })
  })

  it('recovers a running video history item from its task id on load', async () => {
    routePath.value = '/playground'
    window.localStorage.setItem('sub2api.playground.videoHistory.v1', JSON.stringify([
      {
        id: 'stuck-video',
        kind: 'video',
        url: '',
        taskId: 'task_stuck_92',
        model: 'video-ds-2.0',
        prompt: 'stuck prompt',
        createdAt: '2026-06-30 13:51:24',
        status: 'running',
        progress: 92,
      },
    ]))
    const fetchMock = vi.fn(async (url: string) => {
      if (url === '/v1/models') {
        return {
          ok: true,
          json: async () => ({ data: [{ id: 'video-ds-2.0', object: 'model' }] }),
          text: async () => '',
          headers: new Headers({ 'content-type': 'application/json' }),
        }
      }
      if (url === '/v1/videos/task_stuck_92') {
        return {
          ok: true,
          json: async () => ({
            id: 'task_stuck_92',
            task_id: 'task_stuck_92',
            status: 'completed',
            progress: 100,
            result: {
              videoUrl: 'https://update.asiot.top/runtime-assets/generated-videos/recovered.mp4',
            },
          }),
          text: async () => '',
        }
      }
      if (url === '/v1/videos/task_stuck_92/content') {
        return {
          ok: true,
          blob: async () => new Blob(['mp4-data'], { type: 'video/mp4' }),
          text: async () => '',
        }
      }
      throw new Error(`Unexpected fetch ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = await mountView()
    await wrapper.findAll('button').find((button) => button.text() === 'Video')?.trigger('click')
    await flushPromises()
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledWith('/v1/videos/task_stuck_92', expect.any(Object))
    expect(wrapper.find('[data-test="playground-media-workspace"]').text()).toContain('stuck prompt')
    expect(wrapper.find('video').attributes('src')).toBe('blob:playground-video')
    expect(wrapper.find('[data-test="media-history-download"]').attributes('href')).toBe('https://update.asiot.top/runtime-assets/generated-videos/recovered.mp4')
    const videoHistory = JSON.parse(window.localStorage.getItem('sub2api.playground.videoHistory.v1') || '[]')
    expect(videoHistory[0]).toMatchObject({
      id: 'stuck-video',
      status: 'success',
      progress: 100,
      url: 'https://update.asiot.top/runtime-assets/generated-videos/recovered.mp4',
      taskId: 'task_stuck_92',
    })
  })

  it('keeps video history running when polling hits a transient fetch failure', async () => {
    routePath.value = '/playground'
    const encoder = new TextEncoder()
    const fetchMock = vi.fn(async (url: string) => {
      if (url === '/v1/models') {
        return {
          ok: true,
          json: async () => ({ data: [{ id: 'video-ds-2.0', object: 'model' }] }),
          text: async () => '',
          headers: new Headers({ 'content-type': 'application/json' }),
        }
      }
      if (url === '/v1/videos') {
        return {
          ok: true,
          body: new ReadableStream({
            start(controller) {
              controller.enqueue(encoder.encode(JSON.stringify({
                id: 'task_network_retry',
                task_id: 'task_network_retry',
                status: 'queued',
                progress: 0,
              })))
              controller.close()
            },
          }),
          headers: new Headers({ 'content-type': 'application/json' }),
          text: async () => '',
        }
      }
      if (url === '/v1/videos/task_network_retry') {
        throw new TypeError('Failed to fetch')
      }
      throw new Error(`Unexpected fetch ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = await mountView()
    await wrapper.findAll('button').find((button) => button.text() === 'Video')?.trigger('click')
    await flushPromises()
    await wrapper.find('textarea').setValue('A network retry video')
    await wrapper.findAll('button').find((button) => button.text() === 'Run')?.trigger('click')
    await flushPromises()
    await flushPromises()

    expect(wrapper.find('[data-test="playground-media-workspace"]').text()).toContain('Running')
    const videoHistory = JSON.parse(window.localStorage.getItem('sub2api.playground.videoHistory.v1') || '[]')
    expect(videoHistory[0]).toMatchObject({
      status: 'running',
      taskId: 'task_network_retry',
      progress: 92,
      error: 'Failed to fetch',
    })
    expect(videoHistory[0].url).toBe('')
  })

  it('recovers a Failed to fetch video history item when the task later completed', async () => {
    routePath.value = '/playground'
    window.localStorage.setItem('sub2api.playground.videoHistory.v1', JSON.stringify([
      {
        id: 'failed-fetch-video',
        kind: 'video',
        url: '',
        taskId: 'task_failed_fetch_done',
        model: 'video-ds-2.0',
        prompt: 'network failed prompt',
        createdAt: '2026/6/30 14:34:49',
        status: 'error',
        progress: 92,
        error: 'Failed to fetch',
      },
    ]))
    const fetchMock = vi.fn(async (url: string) => {
      if (url === '/v1/models') {
        return {
          ok: true,
          json: async () => ({ data: [{ id: 'video-ds-2.0', object: 'model' }] }),
          text: async () => '',
          headers: new Headers({ 'content-type': 'application/json' }),
        }
      }
      if (url === '/v1/videos/task_failed_fetch_done') {
        return {
          ok: true,
          json: async () => ({
            id: 'task_failed_fetch_done',
            task_id: 'task_failed_fetch_done',
            status: 'completed',
            progress: 100,
            result: {
              output: {
                outputUrls: ['https://update.asiot.top/runtime-assets/generated-videos/recovered-failed-fetch.mp4'],
              },
            },
          }),
          text: async () => '',
        }
      }
      if (url === '/v1/videos/task_failed_fetch_done/content') {
        return {
          ok: true,
          blob: async () => new Blob(['mp4-data'], { type: 'video/mp4' }),
          text: async () => '',
        }
      }
      throw new Error(`Unexpected fetch ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = await mountView()
    await wrapper.findAll('button').find((button) => button.text() === 'Video')?.trigger('click')
    await flushPromises()
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledWith('/v1/videos/task_failed_fetch_done', expect.any(Object))
    expect(wrapper.find('video').attributes('src')).toBe('blob:playground-video')
    expect(wrapper.find('[data-test="media-history-download"]').attributes('href')).toBe('https://update.asiot.top/runtime-assets/generated-videos/recovered-failed-fetch.mp4')
    const videoHistory = JSON.parse(window.localStorage.getItem('sub2api.playground.videoHistory.v1') || '[]')
    expect(videoHistory[0]).toMatchObject({
      id: 'failed-fetch-video',
      status: 'success',
      progress: 100,
      url: 'https://update.asiot.top/runtime-assets/generated-videos/recovered-failed-fetch.mp4',
      taskId: 'task_failed_fetch_done',
    })
  })

  it('recovers a Failed to fetch video history item after creating a temporary group key', async () => {
    routePath.value = '/playground'
    listKeys.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 100 })
    createKey.mockResolvedValue({
      id: 99,
      key: 'sk-temp-created',
      name: 'playground-temp-23',
      group_id: 23,
      status: 'active',
    })
    window.localStorage.setItem('sub2api.playground.videoHistory.v1', JSON.stringify([
      {
        id: 'failed-fetch-video-temp-key',
        kind: 'video',
        url: '',
        taskId: 'task_temp_key_done',
        model: 'video-ds-2.0',
        prompt: 'network failed prompt',
        createdAt: '2026/6/30 14:34:49',
        status: 'error',
        progress: 92,
        error: 'Failed to fetch',
      },
    ]))
    const fetchMock = vi.fn(async (url: string) => {
      if (url === '/v1/models') {
        return {
          ok: true,
          json: async () => ({ data: [{ id: 'video-ds-2.0', object: 'model' }] }),
          text: async () => '',
          headers: new Headers({ 'content-type': 'application/json' }),
        }
      }
      if (url === '/v1/videos/task_temp_key_done') {
        return {
          ok: true,
          json: async () => ({
            id: 'task_temp_key_done',
            task_id: 'task_temp_key_done',
            status: 'completed',
            progress: 100,
            video_url: 'https://update.asiot.top/runtime-assets/generated-videos/recovered-temp-key.mp4',
          }),
          text: async () => '',
        }
      }
      if (url === '/v1/videos/task_temp_key_done/content') {
        return {
          ok: true,
          blob: async () => new Blob(['mp4-data'], { type: 'video/mp4' }),
          text: async () => '',
        }
      }
      throw new Error(`Unexpected fetch ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = await mountView()
    await wrapper.findAll('button').find((button) => button.text() === 'Video')?.trigger('click')
    await flushPromises()
    await flushPromises()

    expect(createKey).toHaveBeenCalledWith('playground-temp-23', 23, undefined, undefined, undefined, 0, 1)
    expect(fetchMock).toHaveBeenCalledWith('/v1/videos/task_temp_key_done', expect.objectContaining({
      headers: { Authorization: 'Bearer sk-temp-created' },
    }))
    const videoHistory = JSON.parse(window.localStorage.getItem('sub2api.playground.videoHistory.v1') || '[]')
    expect(videoHistory[0]).toMatchObject({
      id: 'failed-fetch-video-temp-key',
      status: 'success',
      progress: 100,
      url: 'https://update.asiot.top/runtime-assets/generated-videos/recovered-temp-key.mp4',
      taskId: 'task_temp_key_done',
    })
  })
})
