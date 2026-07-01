<template>
  <AppLayout>
    <div class="mx-auto flex w-full max-w-7xl flex-col gap-5">
    <div class="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
      <div>
        <h1 class="text-2xl font-semibold tracking-normal text-gray-950 dark:text-gray-50">
          {{ t('admin.playground.title') }}
        </h1>
        <p class="mt-1 max-w-2xl text-sm text-gray-500 dark:text-gray-400">
          {{ t('admin.playground.description') }}
        </p>
      </div>
      <button
        type="button"
        class="inline-flex h-10 items-center justify-center rounded-md border border-gray-200 bg-white px-3 text-sm font-medium text-gray-700 transition hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700"
        :disabled="loadingPrimary"
        @click="loadPrimaryData"
      >
        {{ loadingPrimary ? t('common.loading') : t('admin.playground.refreshAccounts') }}
      </button>
    </div>

    <div class="grid gap-5 xl:grid-cols-[380px_minmax(0,1fr)]">
      <section class="space-y-5 rounded-lg border border-gray-200 bg-white p-5 shadow-sm dark:border-dark-600 dark:bg-dark-800">
        <div class="grid grid-cols-3 rounded-md bg-gray-100 p-1 dark:bg-dark-700">
          <button
            v-for="item in modeOptions"
            :key="item.value"
            type="button"
            class="h-9 rounded px-3 text-sm font-medium transition"
            :class="mode === item.value ? 'bg-white text-gray-950 shadow-sm dark:bg-dark-900 dark:text-gray-50' : 'text-gray-600 hover:text-gray-950 dark:text-gray-300 dark:hover:text-gray-50'"
            @click="mode = item.value"
          >
            {{ item.label }}
          </button>
        </div>

        <label v-if="isAdminPlayground" class="block space-y-2">
          <span class="text-sm font-medium text-gray-800 dark:text-gray-100">{{ t('admin.playground.account') }}</span>
          <select
            v-model.number="selectedAccountId"
            class="h-10 w-full rounded-md border border-gray-200 bg-white px-3 text-sm text-gray-900 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100"
          >
            <option :value="0">{{ t('admin.playground.selectAccount') }}</option>
            <option v-for="account in filteredAccounts" :key="account.id" :value="account.id">
              {{ account.name }} · {{ account.platform }}/{{ account.type }}
            </option>
          </select>
        </label>

        <label v-else class="block space-y-2">
          <span class="text-sm font-medium text-gray-800 dark:text-gray-100">{{ t('admin.playground.group') }}</span>
          <select
            v-model.number="selectedGroupId"
            class="h-10 w-full rounded-md border border-gray-200 bg-white px-3 text-sm text-gray-900 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100"
          >
            <option :value="0">{{ t('admin.playground.selectGroup') }}</option>
            <option v-for="group in userGroups" :key="group.id" :value="group.id">
              {{ group.name }}
            </option>
          </select>
        </label>

        <label class="block space-y-2">
          <span class="text-sm font-medium text-gray-800 dark:text-gray-100">{{ t('admin.playground.model') }}</span>
          <select
            v-model="selectedModelId"
            class="h-10 w-full rounded-md border border-gray-200 bg-white px-3 text-sm text-gray-900 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20 disabled:opacity-60 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100"
            :disabled="modelSelectDisabled"
          >
            <option value="">{{ loadingModels ? t('common.loading') : t('admin.playground.selectModel') }}</option>
            <option v-for="model in filteredModels" :key="model.id" :value="model.id">
              {{ model.display_name || model.id }}
            </option>
          </select>
        </label>

        <label class="block space-y-2">
          <span class="text-sm font-medium text-gray-800 dark:text-gray-100">{{ t('admin.playground.prompt') }}</span>
          <textarea
            v-model="prompt"
            rows="8"
            class="w-full resize-none rounded-md border border-gray-200 bg-white px-3 py-2 text-sm leading-6 text-gray-900 outline-none transition placeholder:text-gray-400 focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100"
            :placeholder="promptPlaceholder"
          />
        </label>

        <div v-if="mode === 'image' || mode === 'video'" class="space-y-3">
          <label v-if="mode === 'video'" class="block space-y-2">
            <span class="text-sm font-medium text-gray-700 dark:text-gray-200">{{ t('admin.playground.videoSeconds') }}</span>
            <select
              v-model.number="videoSeconds"
              class="h-10 w-full rounded-md border border-gray-200 bg-white px-3 text-sm text-gray-900 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100"
            >
              <option v-for="seconds in videoSecondsOptions" :key="seconds" :value="seconds">
                {{ t('admin.playground.videoSecondsOption', { seconds }) }}
              </option>
            </select>
          </label>

          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-gray-700 dark:text-gray-200">{{ t('admin.playground.imageInputs') }}</span>
              <span class="text-xs text-gray-400">{{ t('admin.playground.maxImages') }}</span>
            </div>
            <input
              type="file"
              accept="image/*"
              multiple
              class="block w-full rounded-md border border-gray-200 bg-white px-3 py-2 text-sm text-gray-900 file:mr-3 file:rounded-md file:border-0 file:bg-primary-50 file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-primary-700 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100 dark:file:bg-dark-700 dark:file:text-primary-300"
              @change="handleImageFilesChange"
            />
            <div v-if="imageInputFiles.length > 0" class="space-y-1 text-xs text-gray-500 dark:text-gray-400">
              <div v-for="file in imageInputFiles" :key="`${file.name}-${file.size}`">{{ file.name }}</div>
            </div>
          </div>

          <div v-if="mode === 'video'" class="space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-gray-700 dark:text-gray-200">{{ t('admin.playground.videoInputs') }}</span>
              <span class="text-xs text-gray-400">{{ t('admin.playground.maxVideos') }}</span>
            </div>
            <input
              type="file"
              accept="video/*"
              multiple
              class="block w-full rounded-md border border-gray-200 bg-white px-3 py-2 text-sm text-gray-900 file:mr-3 file:rounded-md file:border-0 file:bg-primary-50 file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-primary-700 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100 dark:file:bg-dark-700 dark:file:text-primary-300"
              @change="handleVideoFilesChange"
            />
            <div v-if="videoInputFiles.length > 0" class="space-y-1 text-xs text-gray-500 dark:text-gray-400">
              <div v-for="file in videoInputFiles" :key="`${file.name}-${file.size}`">{{ file.name }}</div>
            </div>
          </div>

          <label v-if="mode === 'video'" class="block space-y-2">
            <span class="text-sm font-medium text-gray-700 dark:text-gray-200">{{ t('admin.playground.audioInput') }}</span>
            <input
              type="file"
              accept="audio/*"
              class="block w-full rounded-md border border-gray-200 bg-white px-3 py-2 text-sm text-gray-900 file:mr-3 file:rounded-md file:border-0 file:bg-primary-50 file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-primary-700 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100 dark:file:bg-dark-700 dark:file:text-primary-300"
              @change="handleAudioFileChange"
            />
            <div v-if="audioInputFile" class="text-xs text-gray-500 dark:text-gray-400">{{ audioInputFile.name }}</div>
          </label>
        </div>

        <button
          type="button"
          class="flex h-10 w-full items-center justify-center rounded-md bg-primary-600 px-4 text-sm font-semibold text-white transition hover:bg-primary-700 disabled:cursor-not-allowed disabled:bg-primary-400"
          :disabled="runDisabled"
          @click="startTest"
        >
          {{ running ? t('admin.playground.running') : t('admin.playground.run') }}
        </button>
      </section>

      <section class="min-h-[560px] rounded-lg border border-gray-200 bg-white p-5 shadow-sm dark:border-dark-600 dark:bg-dark-800">
        <div v-if="mode === 'text'" class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
          <div class="space-y-3">
            <div class="flex items-center justify-between">
              <h2 class="text-sm font-semibold text-gray-900 dark:text-gray-100">{{ t('admin.playground.output') }}</h2>
              <span class="rounded-md border border-gray-200 bg-gray-50 px-2.5 py-1 text-xs text-gray-600 dark:border-dark-600 dark:bg-dark-700 dark:text-gray-300">
                {{ statusLabel }}
              </span>
            </div>
            <div data-test="playground-output-console" class="h-[484px] overflow-y-auto rounded-md border border-gray-200 bg-gray-950 p-4 font-mono text-sm leading-6 text-gray-200 dark:border-dark-600">
              <div v-if="outputLines.length === 0" class="text-gray-500">{{ t('admin.playground.emptyOutput') }}</div>
              <div v-for="(line, index) in outputLines" :key="index" :class="line.className">{{ line.text }}</div>
            </div>
          </div>

          <div class="space-y-4">
            <div>
              <h2 class="mb-2 text-sm font-semibold text-gray-800 dark:text-gray-100">{{ t('admin.playground.media') }}</h2>
              <div v-if="mediaGenerating" class="rounded-lg border border-primary-200 bg-primary-50 p-4 text-sm text-primary-700 dark:border-primary-500/40 dark:bg-primary-500/10 dark:text-primary-200">
                <div class="space-y-2">
                  <div class="flex items-center justify-between gap-3">
                    <span>{{ t('admin.playground.mediaGenerating') }}</span>
                    <span class="font-mono text-xs">{{ mediaProgress }}%</span>
                  </div>
                  <div class="h-2 overflow-hidden rounded-full bg-primary-100 dark:bg-primary-950">
                    <div
                      class="h-full rounded-full bg-primary-600 transition-all duration-500 ease-out"
                      :style="{ width: `${mediaProgress}%` }"
                    ></div>
                  </div>
                </div>
              </div>
              <div v-else-if="images.length === 0 && videos.length === 0" class="rounded-lg border border-dashed border-gray-200 p-4 text-sm text-gray-500 dark:border-dark-500 dark:text-gray-400">
                {{ t('admin.playground.emptyMedia') }}
              </div>
              <div class="space-y-3">
                <img
                  v-for="(image, index) in images"
                  :key="`${image.url}-${index}`"
                  :src="image.url"
                  :alt="`playground-image-${index + 1}`"
                  class="max-h-72 w-full rounded-lg border border-gray-200 object-contain dark:border-dark-500"
                />
	                <video
	                  v-for="(video, index) in videos"
	                  :key="`${video.url}-${index}`"
	                  :src="video.playbackUrl || video.url"
	                  controls
	                  class="w-full rounded-lg border border-gray-200 dark:border-dark-500"
	                />
              </div>
            </div>

            <div v-if="combinedMediaHistory.length > 0" class="space-y-2">
              <div class="flex items-center justify-between">
                <h2 class="text-sm font-semibold text-gray-800 dark:text-gray-100">{{ t('admin.playground.mediaHistory') }}</h2>
                <button
                  type="button"
                  class="text-xs font-medium text-gray-500 transition hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-100"
                  @click="clearMediaHistory"
                >
                  {{ t('admin.playground.clearHistory') }}
                </button>
              </div>
              <div class="max-h-64 space-y-2 overflow-y-auto">
                <div
                  v-for="item in combinedMediaHistory"
                  :key="item.id"
                  class="rounded-md border border-gray-200 p-2 dark:border-dark-500"
                >
                  <div class="mb-2 flex items-center justify-between gap-2 text-xs text-gray-500 dark:text-gray-400">
                    <span class="truncate">{{ item.model }}</span>
                    <span>{{ item.createdAt }}</span>
                  </div>
                  <div v-if="item.status === 'running'" class="space-y-2 rounded border border-primary-100 bg-primary-50 p-2 text-xs text-primary-700 dark:border-primary-500/30 dark:bg-primary-500/10 dark:text-primary-200">
                    <div class="flex items-center justify-between">
                      <span>{{ t('admin.playground.status.running') }}</span>
                      <span class="font-mono">{{ item.progress }}%</span>
                    </div>
                    <div class="h-1.5 overflow-hidden rounded-full bg-primary-100 dark:bg-primary-950">
                      <div
                        class="h-full rounded-full bg-primary-600 transition-all duration-500"
                        :style="{ width: `${item.progress}%` }"
                      ></div>
                    </div>
                  </div>
                  <div v-else-if="item.status === 'error'" class="rounded border border-red-100 bg-red-50 p-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
                    {{ item.error || t('admin.playground.status.error') }}
                  </div>
                  <img
                    v-else-if="item.kind === 'image' && item.url"
                    :src="item.url"
                    :alt="item.prompt"
                    class="max-h-32 w-full rounded border border-gray-200 object-contain dark:border-dark-500"
                  />
	                  <video
	                    v-else-if="item.kind === 'video' && item.url"
	                    :src="mediaHistoryVideoSource(item)"
	                    controls
	                    class="w-full rounded border border-gray-200 dark:border-dark-500"
	                  />
                  <a
                    v-if="item.url"
                    :href="item.url"
                    :download="mediaDownloadName(item.kind)"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="mt-2 inline-flex text-xs font-medium text-primary-600 transition hover:text-primary-700 dark:text-primary-300 dark:hover:text-primary-200"
                  >
                    {{ t('admin.playground.download') }}
                  </a>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div v-else data-test="playground-media-workspace" class="space-y-5">
          <div class="flex flex-col gap-3 border-b border-gray-100 pb-4 dark:border-dark-700 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h2 class="text-base font-semibold text-gray-950 dark:text-gray-50">
                {{ t('admin.playground.media') }}
              </h2>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                {{ mode === 'image' ? t('admin.playground.generatedImagesHint') : t('admin.playground.generatedVideosHint') }}
              </p>
            </div>
            <span class="w-fit rounded-md border border-gray-200 bg-gray-50 px-2.5 py-1 text-xs text-gray-600 dark:border-dark-600 dark:bg-dark-700 dark:text-gray-300">
              {{ statusLabel }}
            </span>
          </div>

          <div v-if="mediaGenerating" class="rounded-lg border border-primary-200 bg-primary-50 p-4 text-sm text-primary-700 dark:border-primary-500/40 dark:bg-primary-500/10 dark:text-primary-200">
            <div class="space-y-3">
              <div class="flex items-center justify-between gap-3">
                <span class="font-medium">{{ t('admin.playground.mediaGenerating') }}</span>
                <span class="font-mono text-xs">{{ mediaProgress }}%</span>
              </div>
              <div class="h-2 overflow-hidden rounded-full bg-primary-100 dark:bg-primary-950">
                <div
                  class="h-full rounded-full bg-primary-600 transition-all duration-500 ease-out"
                  :style="{ width: `${mediaProgress}%` }"
                ></div>
              </div>
            </div>
          </div>

          <div v-if="images.length > 0 || videos.length > 0" class="grid gap-4 md:grid-cols-2">
            <article
              v-for="(image, index) in images"
              :key="`${image.url}-${index}`"
              class="overflow-hidden rounded-lg border border-gray-200 bg-gray-50 dark:border-dark-600 dark:bg-dark-900/40"
            >
              <div class="flex items-center justify-between gap-3 border-b border-gray-200 px-3 py-2 text-xs text-gray-500 dark:border-dark-600 dark:text-gray-400">
                <span class="truncate">{{ selectedModelId }}</span>
                <a
                  :href="image.url"
                  :download="mediaDownloadName('image', index)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="shrink-0 font-medium text-primary-600 transition hover:text-primary-700 dark:text-primary-300 dark:hover:text-primary-200"
                >
                  {{ t('admin.playground.download') }}
                </a>
              </div>
              <img
                :src="image.url"
                :alt="`playground-image-${index + 1}`"
                class="aspect-square w-full object-contain"
              />
            </article>
            <article
              v-for="(video, index) in videos"
              :key="`${video.url}-${index}`"
              class="overflow-hidden rounded-lg border border-gray-200 bg-gray-50 dark:border-dark-600 dark:bg-dark-900/40"
            >
              <div class="flex items-center justify-between gap-3 border-b border-gray-200 px-3 py-2 text-xs text-gray-500 dark:border-dark-600 dark:text-gray-400">
                <span class="truncate">{{ selectedModelId }}</span>
                <a
                  :href="video.url"
                  :download="mediaDownloadName('video', index)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="shrink-0 font-medium text-primary-600 transition hover:text-primary-700 dark:text-primary-300 dark:hover:text-primary-200"
                >
                  {{ t('admin.playground.download') }}
                </a>
              </div>
	              <video
	                :src="video.playbackUrl || video.url"
	                controls
	                class="w-full bg-black"
	              />
            </article>
          </div>

          <div v-if="!mediaGenerating && images.length === 0 && videos.length === 0 && mediaHistoryForMode.length === 0" class="flex min-h-[360px] flex-col items-center justify-center rounded-lg border border-dashed border-gray-200 bg-gray-50 p-8 text-center dark:border-dark-600 dark:bg-dark-900/40">
            <div class="text-base font-semibold text-gray-800 dark:text-gray-100">
              {{ mode === 'image' ? t('admin.playground.noImagesYet') : t('admin.playground.noVideosYet') }}
            </div>
            <p class="mt-2 max-w-sm text-sm text-gray-500 dark:text-gray-400">
              {{ mode === 'image' ? t('admin.playground.generatedImagesHint') : t('admin.playground.generatedVideosHint') }}
            </p>
          </div>

          <div v-if="mediaHistoryForMode.length > 0" class="space-y-3">
            <div class="flex items-center justify-between">
              <h2 class="text-sm font-semibold text-gray-800 dark:text-gray-100">{{ t('admin.playground.mediaHistory') }}</h2>
              <button
                type="button"
                class="text-xs font-medium text-gray-500 transition hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-100"
                @click="clearMediaHistory"
              >
                {{ t('admin.playground.clearHistory') }}
              </button>
            </div>
            <div class="grid gap-3 md:grid-cols-2">
              <article
                v-for="item in mediaHistoryForMode"
                :key="item.id"
                class="overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-900/40"
              >
                <div class="space-y-1 border-b border-gray-100 p-3 dark:border-dark-700">
                  <div class="flex items-center justify-between gap-3 text-xs text-gray-500 dark:text-gray-400">
                    <span class="truncate font-medium text-gray-700 dark:text-gray-200">{{ item.model }}</span>
                    <span>{{ item.createdAt }}</span>
                  </div>
                  <div class="flex items-start justify-between gap-3">
                    <p class="line-clamp-2 text-sm text-gray-800 dark:text-gray-100">{{ item.prompt }}</p>
                    <a
                      v-if="item.url"
                      data-test="media-history-download"
                      :href="item.url"
                      :download="mediaDownloadName(item.kind)"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="shrink-0 text-xs font-medium text-primary-600 transition hover:text-primary-700 dark:text-primary-300 dark:hover:text-primary-200"
                    >
                      {{ t('admin.playground.download') }}
                    </a>
                  </div>
                </div>
                <div v-if="item.status === 'running'" class="space-y-3 p-4 text-sm text-primary-700 dark:text-primary-200">
                  <div class="flex items-center justify-between">
                    <span>{{ t('admin.playground.status.running') }}</span>
                    <span class="font-mono text-xs">{{ item.progress }}%</span>
                  </div>
                  <div class="h-2 overflow-hidden rounded-full bg-primary-100 dark:bg-primary-950">
                    <div
                      class="h-full rounded-full bg-primary-600 transition-all duration-500"
                      :style="{ width: `${item.progress}%` }"
                    ></div>
                  </div>
                </div>
                <div v-else-if="item.status === 'error'" class="m-3 rounded border border-red-100 bg-red-50 p-3 text-sm text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
                  {{ item.error || t('admin.playground.status.error') }}
                </div>
                <img
                  v-else-if="item.kind === 'image' && item.url"
                  :src="item.url"
                  :alt="item.prompt"
                  class="aspect-square w-full bg-gray-50 object-contain dark:bg-dark-950"
                />
	                <video
	                  v-else-if="item.kind === 'video' && item.url"
	                  :src="mediaHistoryVideoSource(item)"
	                  controls
	                  class="w-full bg-black"
	                />
              </article>
            </div>
          </div>
        </div>
      </section>
    </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { adminAPI } from '@/api/admin'
import AppLayout from '@/components/layout/AppLayout.vue'
import keysAPI from '@/api/keys'
import userGroupsAPI from '@/api/groups'
import type { Account, ApiKey, ClaudeModel, Group } from '@/types'

type PlaygroundMode = 'text' | 'image' | 'video'

interface OutputLine {
  text: string
  className: string
}

interface MediaItem {
  url: string
  playbackUrl?: string
  mimeType?: string
}

interface VideoTaskInfo {
  taskId: string
  status: 'queued' | 'in_progress' | 'completed' | 'failed'
  progress: number
  contentUrl?: string
  error?: string
  raw?: unknown
}

interface MediaHistoryItem {
  id: string
  kind: 'image' | 'video'
  url: string
  taskId?: string
  mimeType?: string
  model: string
  prompt: string
  createdAt: string
  status: 'running' | 'success' | 'error'
  progress: number
  error?: string
}

type MediaKind = 'image' | 'video'

const legacyMediaHistoryStorageKey = 'sub2api.playground.mediaHistory.v1'
const mediaHistoryStorageKeys: Record<MediaKind, string> = {
  image: 'sub2api.playground.imageHistory.v1',
  video: 'sub2api.playground.videoHistory.v1'
}
const maxMediaHistoryItems = 30

const { t } = useI18n()
const route = useRoute()

const accounts = ref<Account[]>([])
const apiKeys = ref<ApiKey[]>([])
const userGroups = ref<Group[]>([])
const models = ref<ClaudeModel[]>([])
const selectedAccountId = ref(0)
const selectedApiKey = ref('')
const selectedGroupId = ref(0)
const selectedModelId = ref('')
const mode = ref<PlaygroundMode>('text')
const prompt = ref('')
const videoSeconds = ref(15)
const videoSecondsOptions = [5, 10, 15]
const imageInputFiles = ref<File[]>([])
const videoInputFiles = ref<File[]>([])
const audioInputFile = ref<File | null>(null)
const outputLines = ref<OutputLine[]>([])
const images = ref<MediaItem[]>([])
const videos = ref<MediaItem[]>([])
const imageHistory = ref<MediaHistoryItem[]>([])
const videoHistory = ref<MediaHistoryItem[]>([])
const videoPlaybackUrls = ref<Record<string, string>>({})
const loadingAccounts = ref(false)
const loadingModels = ref(false)
const running = ref(false)
const status = ref<'idle' | 'running' | 'success' | 'error'>('idle')
const creatingTemporaryApiKey = ref(false)
const mediaProgress = ref(0)
const activeMediaHistoryId = ref('')
let abortController: AbortController | null = null
let mediaProgressTimer: number | null = null
let recoveringVideoHistory = false

const isAdminPlayground = computed(() => route.path.startsWith('/admin/'))
const activeApiKeys = computed(() => apiKeys.value.filter((key) => key.status === 'active'))
const loadingPrimary = computed(() => isAdminPlayground.value ? loadingAccounts.value : loadingAccounts.value || loadingModels.value)
const mediaGenerating = computed(() => running.value && (mode.value === 'image' || mode.value === 'video'))

const modeOptions = computed(() => [
  { value: 'text' as const, label: t('admin.playground.modeText') },
  { value: 'image' as const, label: t('admin.playground.modeImage') },
  { value: 'video' as const, label: t('admin.playground.modeVideo') }
])

const selectedAccount = computed(() => accounts.value.find((account) => account.id === selectedAccountId.value) ?? null)
const selectedGroup = computed(() => userGroups.value.find((group) => group.id === selectedGroupId.value) ?? null)

const isImageModel = (modelId: string) => {
  const normalized = modelId.trim().toLowerCase()
  if (!normalized) return false
  return normalized.startsWith('gpt-image') ||
    normalized.startsWith('nano-banana-') ||
    (normalized.startsWith('gemini-') && normalized.includes('image'))
}

const isVideoModel = (modelId: string) => {
  const normalized = modelId.trim().toLowerCase()
  if (!normalized) return false
  return normalized.startsWith('video-') ||
    normalized.startsWith('jimeng-') ||
    normalized.startsWith('kling-') ||
    normalized.startsWith('seedance-') ||
    normalized.startsWith('wan-') ||
    normalized.startsWith('veo-') ||
    normalized.includes('video')
}

const isModelAllowedForMode = (modelId: string, currentMode: PlaygroundMode) => {
  if (currentMode === 'image') return isImageModel(modelId)
  if (currentMode === 'video') return isVideoModel(modelId)
  return !isImageModel(modelId) && !isVideoModel(modelId)
}

const filteredAccounts = computed(() => {
  if (mode.value === 'image') {
    return accounts.value.filter((account) => account.platform === 'gemini' || account.platform === 'antigravity' || account.platform === 'openai')
  }
  if (mode.value === 'video') {
    return accounts.value.filter((account) => account.platform === 'openai')
  }
  return accounts.value
})

const filteredModels = computed(() => models.value.filter((model) => isModelAllowedForMode(model.id, mode.value)))
const mediaHistoryForMode = computed(() => {
  if (mode.value === 'image') return imageHistory.value
  if (mode.value === 'video') return videoHistory.value
  return []
})
const combinedMediaHistory = computed(() => [...imageHistory.value, ...videoHistory.value]
  .sort((a, b) => Date.parse(b.createdAt) - Date.parse(a.createdAt))
  .slice(0, maxMediaHistoryItems))

const modelSelectDisabled = computed(() => {
  if (isAdminPlayground.value) return loadingModels.value || !selectedAccount.value
  return loadingModels.value || !selectedGroupId.value
})

const runDisabled = computed(() => {
  if (running.value || !selectedModelId.value || !prompt.value.trim()) return true
  if (isAdminPlayground.value) return !selectedAccount.value
  return !selectedGroupId.value || creatingTemporaryApiKey.value
})

const promptPlaceholder = computed(() => {
  if (mode.value === 'image') return t('admin.playground.imagePromptPlaceholder')
  if (mode.value === 'video') return t('admin.playground.videoPromptPlaceholder')
  return t('admin.playground.textPromptPlaceholder')
})

const statusLabel = computed(() => t(`admin.playground.status.${status.value}`))

watch(mode, () => {
  selectedModelId.value = ''
  if (mode.value === 'image') prompt.value = t('admin.playground.defaultImagePrompt')
  if (mode.value === 'video') prompt.value = t('admin.playground.defaultVideoPrompt')
  if (mode.value === 'text') prompt.value = 'hi'
  const firstModel = filteredModels.value[0]
  if (firstModel) {
    selectedModelId.value = firstModel.id
  }
})

watch(selectedGroupId, async () => {
  if (isAdminPlayground.value) return
  selectedModelId.value = ''
  syncSelectedApiKeyForGroup()
  await loadUserModels()
  await recoverPendingVideoHistory()
  await prepareVideoHistoryPlayback()
})

watch(selectedAccountId, async () => {
  selectedModelId.value = ''
  models.value = []
  if (selectedAccountId.value) {
    await loadModels(selectedAccountId.value)
  }
})

watch(filteredModels, (next) => {
  if (selectedModelId.value && !next.some((model) => model.id === selectedModelId.value)) {
    selectedModelId.value = ''
  }
  if (!selectedModelId.value && next.length > 0) {
    selectedModelId.value = next[0].id
  }
})

onMounted(async () => {
  prompt.value = 'hi'
  const history = loadSeparatedMediaHistory()
  imageHistory.value = history.image
  videoHistory.value = history.video
  await loadPrimaryData()
  await recoverPendingVideoHistory()
  await prepareVideoHistoryPlayback()
})

const loadPrimaryData = async () => {
  if (isAdminPlayground.value) {
    await loadAccounts()
  } else {
    await loadApiKeys()
    await loadUserGroups()
    await loadUserModels()
  }
}

const loadAccounts = async () => {
  loadingAccounts.value = true
  try {
    const result = await adminAPI.accounts.list(1, 200, { status: 'active', sort_by: 'id', sort_order: 'desc' })
    accounts.value = result.items
    const preferred = accounts.value.find((account) => mode.value === 'video' ? account.name.includes('即梦') : account.name.includes('大香蕉'))
    selectedAccountId.value = preferred?.id ?? accounts.value[0]?.id ?? 0
  } finally {
    loadingAccounts.value = false
  }
}

const loadModels = async (accountId: number) => {
  loadingModels.value = true
  try {
    models.value = await adminAPI.accounts.getAvailableModels(accountId)
  } finally {
    loadingModels.value = false
  }
}

const loadApiKeys = async () => {
  loadingAccounts.value = true
  try {
    const result = await keysAPI.list(1, 100, { status: 'active', sort_by: 'id', sort_order: 'desc' })
    apiKeys.value = result.items
    syncSelectedApiKeyForGroup()
  } finally {
    loadingAccounts.value = false
  }
}

const loadUserGroups = async () => {
  userGroups.value = (await userGroupsAPI.getAvailable()).slice().sort((a, b) => a.name.localeCompare(b.name))
  if (!selectedGroupId.value) {
    selectedGroupId.value = userGroups.value[0]?.id ?? 0
  }
  syncSelectedApiKeyForGroup()
}

const loadUserModels = async () => {
  loadingModels.value = true
  try {
    models.value = []
    selectedModelId.value = ''
    await ensureSelectedGroupApiKey()
    if (!selectedApiKey.value) return
    const response = await fetch('/v1/models', {
      headers: {
        Authorization: `Bearer ${selectedApiKey.value}`
      }
    })
    if (!response.ok) throw new Error(`HTTP ${response.status}: ${await response.text()}`)
    const data = await response.json()
    const items = Array.isArray(data?.data) ? data.data : []
    models.value = items
      .map((model: { id?: unknown; display_name?: unknown; object?: unknown; created?: unknown }) => {
        const id = typeof model.id === 'string' ? model.id.trim() : ''
        if (!id) return null
        return {
          id,
          type: typeof model.object === 'string' ? model.object : 'model',
          display_name: typeof model.display_name === 'string' ? model.display_name : id,
          created_at: typeof model.created === 'number' ? new Date(model.created * 1000).toISOString() : ''
        } satisfies ClaudeModel
      })
      .filter((model: ClaudeModel | null): model is ClaudeModel => model !== null)
      .sort((a: ClaudeModel, b: ClaudeModel) => a.id.localeCompare(b.id))
    selectedModelId.value = filteredModels.value[0]?.id ?? ''
  } finally {
    loadingModels.value = false
  }
}

const syncSelectedApiKeyForGroup = () => {
  const keyForGroup = activeApiKeys.value.find((key) => key.group_id === selectedGroupId.value)
  selectedApiKey.value = keyForGroup?.key ?? ''
}

const ensureSelectedGroupApiKey = async () => {
  syncSelectedApiKeyForGroup()
  if (selectedApiKey.value || !selectedGroupId.value) return

  creatingTemporaryApiKey.value = true
  try {
    const created = await keysAPI.create(`playground-temp-${selectedGroupId.value}`, selectedGroupId.value, undefined, undefined, undefined, 0, 1)
    apiKeys.value = [created, ...apiKeys.value]
    selectedApiKey.value = created.key
  } finally {
    creatingTemporaryApiKey.value = false
  }
}

const addLine = (text: string, className = 'text-gray-200') => {
  outputLines.value.push({ text, className })
}

const handleImageFilesChange = (event: Event) => {
  const input = event.target as HTMLInputElement
  imageInputFiles.value = Array.from(input.files ?? []).slice(0, 4)
}

const handleVideoFilesChange = (event: Event) => {
  const input = event.target as HTMLInputElement
  videoInputFiles.value = Array.from(input.files ?? []).slice(0, 3)
}

const handleAudioFileChange = (event: Event) => {
  const input = event.target as HTMLInputElement
  audioInputFile.value = input.files?.[0] ?? null
}

const fileToDataURL = (file: File): Promise<string> => new Promise((resolve, reject) => {
  const reader = new FileReader()
  reader.onload = () => resolve(String(reader.result || ''))
  reader.onerror = () => reject(reader.error || new Error('Failed to read file'))
  reader.readAsDataURL(file)
})

const buildMediaData = async () => ({
  imageURLs: mode.value === 'image' || mode.value === 'video'
    ? await Promise.all(imageInputFiles.value.slice(0, 4).map(fileToDataURL))
    : [],
  videoURLs: mode.value === 'video'
    ? await Promise.all(videoInputFiles.value.slice(0, 3).map(fileToDataURL))
    : [],
  audioURL: mode.value === 'video' && audioInputFile.value
    ? await fileToDataURL(audioInputFile.value)
    : ''
})

const buildRequestBody = async () => {
  const media = await buildMediaData()
  return {
    model_id: selectedModelId.value,
    prompt: prompt.value.trim(),
    mode: mode.value,
    image_urls: media.imageURLs,
    video_urls: media.videoURLs,
    audio_url: media.audioURL,
    seconds: videoSecondsOptions.includes(videoSeconds.value) ? videoSeconds.value : 15
  }
}

const resetRunState = () => {
  outputLines.value = []
  images.value = []
  videos.value = []
  status.value = 'idle'
  mediaProgress.value = 0
  activeMediaHistoryId.value = ''
}

const startTest = async () => {
  if (runDisabled.value) return
  abortController?.abort()
  abortController = new AbortController()
  resetRunState()
  running.value = true
  status.value = 'running'
  if (isAdminPlayground.value && selectedAccount.value) {
    addLine(`${t('admin.playground.account')}: ${selectedAccount.value.name}`, 'text-cyan-300')
  } else {
    addLine(`${t('admin.playground.group')}: ${selectedGroup.value?.name ?? selectedGroupId.value}`, 'text-cyan-300')
  }
  addLine(`${t('admin.playground.model')}: ${selectedModelId.value}`, 'text-cyan-300')

  try {
    if (!isAdminPlayground.value) {
      await ensureSelectedGroupApiKey()
      if (!selectedApiKey.value) throw new Error('No API key available for selected group')
      if (mode.value === 'image') {
        await startUserImageGeneration()
      } else if (mode.value === 'video') {
        await startUserVideoGeneration()
      } else {
        await startUserChatCompletion()
      }
      return
    }
    if (!selectedAccount.value) return
    const response = await fetch(`/api/v1/admin/accounts/${selectedAccount.value.id}/test`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${localStorage.getItem('auth_token')}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(await buildRequestBody()),
      signal: abortController.signal
    })
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    const reader = response.body?.getReader()
    if (!reader) throw new Error('No response body')
    const decoder = new TextDecoder()
    let buffer = ''
    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop() || ''
      for (const line of lines) {
        if (!line.startsWith('data: ')) continue
        const json = line.slice(6).trim()
        if (!json) continue
        handleEvent(JSON.parse(json))
      }
    }
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') return
    const message = error instanceof Error ? error.message : String(error)
    if (mode.value === 'video' && activeMediaHistoryId.value && isRetriableFetchError(error)) {
      status.value = 'running'
      updateMediaHistory(activeMediaHistoryId.value, {
        status: 'running',
        progress: Math.max(mediaProgress.value, 92),
        error: message
      })
      addLine(message, 'text-yellow-300')
      activeMediaHistoryId.value = ''
      return
    }
    status.value = 'error'
    finishActiveMediaHistory('error', message)
    addLine(message, 'text-red-300')
  } finally {
    stopMediaProgress()
    running.value = false
  }
}

const startUserChatCompletion = async () => {
  const response = await fetch('/v1/chat/completions', {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${selectedApiKey.value}`,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      model: selectedModelId.value,
      messages: [{ role: 'user', content: prompt.value.trim() }],
      stream: false
    }),
    signal: abortController?.signal
  })
  if (!response.ok) throw new Error(`HTTP ${response.status}`)
  const data = await response.json()
  const content = data?.choices?.[0]?.message?.content
  addLine(t('admin.playground.connected'), 'text-green-300')
  if (typeof content === 'string' && content.trim()) {
    addLine(content, 'text-gray-100')
  } else {
    addLine(JSON.stringify(data, null, 2), 'text-gray-100')
  }
  status.value = 'success'
}

const startUserImageGeneration = async () => {
  const media = await buildMediaData()
  const response = await fetch('/v1/images/generations', {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${selectedApiKey.value}`,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      model: selectedModelId.value,
      prompt: prompt.value.trim(),
      image_urls: media.imageURLs
    }),
    signal: abortController?.signal
  })
  await handleUserMediaResponse(response, 'image')
}

const startUserVideoGeneration = async () => {
  const media = await buildMediaData()

  const response = await fetch('/v1/videos', {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${selectedApiKey.value}`,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      model: selectedModelId.value,
      prompt: prompt.value.trim(),
      seconds: videoSecondsOptions.includes(videoSeconds.value) ? videoSeconds.value : 15,
      aspect_ratio: '16:9',
      images: media.imageURLs,
      videos: media.videoURLs,
      audios: media.audioURL ? [media.audioURL] : []
    }),
    signal: abortController?.signal
  })
  await handleUserMediaResponse(response, 'video')
}

const handleUserMediaResponse = async (response: Response, kind: MediaKind) => {
  const historyId = startMediaHistory(kind)
  startMediaProgress(historyId)

  if (!response.ok) throw new Error(`HTTP ${response.status}: ${await response.text()}`)

  addLine(t('admin.playground.connected'), 'text-green-300')
  addLine(t('admin.playground.readingStream'), 'text-cyan-300')

  const beforeCount = kind === 'image' ? images.value.length : videos.value.length
  const rawText = await readMediaResponseBody(response, kind)
  const taskInfo = kind === 'video' ? extractVideoTaskInfo(parseJSONSafely(rawText)) : null
  if (taskInfo?.taskId) {
    updateMediaHistory(historyId, { taskId: taskInfo.taskId, progress: taskInfo.progress })
    if (taskInfo.status === 'completed' && taskInfo.contentUrl) {
      addVideoResult(taskInfo.contentUrl)
    } else if (taskInfo.status !== 'completed' && taskInfo.status !== 'failed') {
      addLine(t('admin.playground.videoTaskQueued', { taskId: taskInfo.taskId }), 'text-cyan-300')
      await pollVideoTask(taskInfo.taskId, historyId)
    }
  }
  const afterCount = kind === 'image' ? images.value.length : videos.value.length

  if (rawText.trim()) {
    addLine(formatResponseText(rawText), 'text-gray-100')
  }

  if (afterCount <= beforeCount) {
    status.value = 'error'
    finishActiveMediaHistory('error', t('admin.playground.noMediaResult'))
    addLine(t('admin.playground.noMediaResult'), 'text-red-300')
    return
  }

  const addedItems = kind === 'image'
    ? images.value.slice(beforeCount)
    : videos.value.slice(beforeCount)
  finishActiveMediaHistory('success', undefined, addedItems[0])
  appendExtraMediaHistory(kind, addedItems.slice(1))
  status.value = 'success'
}

const pollVideoTask = async (taskId: string, historyId = activeMediaHistoryId.value) => {
  const maxAttempts = 120
  for (let attempt = 0; attempt < maxAttempts; attempt++) {
    if (abortController?.signal.aborted) {
      throw new DOMException('Aborted', 'AbortError')
    }
    if (attempt > 0) {
      await delay(5000)
    }
    const response = await fetch(`/v1/videos/${encodeURIComponent(taskId)}`, {
      headers: {
        Authorization: `Bearer ${selectedApiKey.value}`
      },
      signal: abortController?.signal
    })
    if (!response.ok) throw new Error(`HTTP ${response.status}: ${await response.text()}`)
    const data = await response.json()
    addLine(JSON.stringify(data, null, 2), 'text-gray-100')
    const task = extractVideoTaskInfo(data)
    if (!task) continue

    const progress = Math.max(mediaProgress.value, task.progress)
    mediaProgress.value = progress
    updateMediaHistory(historyId, { taskId: task.taskId, progress })

    if (task.status === 'failed') {
      updateMediaHistory(historyId, {
        status: 'error',
        progress,
        error: task.error || t('admin.playground.videoTaskFailed')
      })
      throw new Error(task.error || t('admin.playground.videoTaskFailed'))
    }
    if (task.status === 'completed') {
      const url = task.contentUrl || `/v1/videos/${encodeURIComponent(task.taskId)}/content`
      const playbackUrl = await createVideoPlaybackUrlSafely(task.taskId)
      addVideoResult(url, playbackUrl)
      updateMediaHistory(historyId, {
        status: 'success',
        progress: 100,
        url,
        mimeType: 'video/mp4',
        error: undefined
      })
      return
    }
  }
  throw new Error(t('admin.playground.videoTaskTimeout'))
}

const recoverPendingVideoHistory = async () => {
  if (isAdminPlayground.value || !selectedApiKey.value || recoveringVideoHistory) return
  recoveringVideoHistory = true
  try {
    const pending = videoHistory.value.filter(isRecoverableVideoHistoryItem)
    for (const item of pending) {
      try {
        await pollVideoTask(item.taskId!, item.id)
      } catch (error) {
        if (isRetriableFetchError(error)) {
          updateMediaHistory(item.id, {
            status: 'running',
            progress: Math.max(item.progress, 92),
            error: error instanceof Error ? error.message : String(error)
          })
          continue
        }
        updateMediaHistory(item.id, {
          status: 'error',
          error: error instanceof Error ? error.message : String(error)
        })
      }
    }
  } finally {
    recoveringVideoHistory = false
  }
}

const addVideoResult = (url: string, playbackUrl?: string) => {
  const trimmed = url.trim()
  if (!trimmed || videos.value.some((item) => item.url === trimmed)) return
  videos.value.push({ url: trimmed, playbackUrl, mimeType: 'video/mp4' })
  addLine(t('admin.playground.videoReceived'), 'text-purple-300')
}

const mediaHistoryVideoSource = (item: MediaHistoryItem) => {
  if (item.kind !== 'video') return item.url
  return videoPlaybackUrls.value[item.id] || item.url
}

const prepareVideoHistoryPlayback = async () => {
  if (isAdminPlayground.value || !selectedApiKey.value) return
  const items = videoHistory.value.filter((item) => item.status === 'success' && item.taskId && item.url && !videoPlaybackUrls.value[item.id])
  for (const item of items) {
    try {
      const playbackUrl = await createVideoPlaybackUrl(item.taskId!)
      if (playbackUrl) {
        videoPlaybackUrls.value = { ...videoPlaybackUrls.value, [item.id]: playbackUrl }
      }
    } catch {
      // Keep the original download URL visible if inline playback preparation fails.
    }
  }
}

const createVideoPlaybackUrlSafely = async (taskId: string) => {
  try {
    return await createVideoPlaybackUrl(taskId)
  } catch {
    return ''
  }
}

const createVideoPlaybackUrl = async (taskId: string) => {
  if (!taskId || !selectedApiKey.value) return ''
  const response = await fetch(`/v1/videos/${encodeURIComponent(taskId)}/content`, {
    headers: {
      Authorization: `Bearer ${selectedApiKey.value}`
    }
  })
  if (!response.ok) throw new Error(`HTTP ${response.status}: ${await response.text()}`)
  const blob = await response.blob()
  if (!blob.size) return ''
  return window.URL.createObjectURL(blob.type ? blob : new Blob([blob], { type: 'video/mp4' }))
}

const readMediaResponseBody = async (response: Response, kind: MediaKind) => {
  const contentType = response.headers.get('content-type')?.toLowerCase() ?? ''
  const reader = response.body?.getReader()
  if (!reader) {
    const text = await response.text()
    collectMediaFromText(text, kind)
    return text
  }

  const decoder = new TextDecoder()
  let fullText = ''
  let buffer = ''
  const isEventStream = contentType.includes('text/event-stream')

  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    const chunk = decoder.decode(value, { stream: true })
    fullText += chunk
    if (isEventStream) {
      buffer += chunk
      const lines = buffer.split('\n')
      buffer = lines.pop() || ''
      handleMediaStreamLines(lines, kind)
    }
  }

  const tail = decoder.decode()
  if (tail) {
    fullText += tail
    if (isEventStream) {
      buffer += tail
    }
  }
  if (isEventStream && buffer.trim()) {
    handleMediaStreamLines([buffer], kind)
  }
  if (!isEventStream) {
    collectMediaFromText(fullText, kind)
  }
  return fullText
}

const handleMediaStreamLines = (lines: string[], kind: MediaKind) => {
  lines.forEach((line) => {
    const trimmed = line.trim()
    if (!trimmed.startsWith('data:')) return
    const payload = trimmed.slice(5).trim()
    if (!payload || payload === '[DONE]') return
    collectMediaFromText(payload, kind)
  })
}

const collectMediaFromText = (text: string, kind: MediaKind) => {
  const trimmed = text.trim()
  if (!trimmed) return

  const data = parseJSONSafely(trimmed)
  if (data !== null) {
    collectMediaFromResponse(data, kind)
    return
  }

  // Some upstreams stream plain text fragments before the final JSON payload.
  if (kind === 'image') {
    collectImagesFromResponse({ text: trimmed })
  } else {
    collectVideosFromResponse({ text: trimmed })
  }
}

const collectMediaFromResponse = (data: unknown, kind: MediaKind) => {
  if (kind === 'image') {
    collectImagesFromResponse(data)
  } else {
    collectVideosFromResponse(data)
  }
}

const collectImagesFromResponse = (data: unknown) => {
  const seen = new Set<string>()
  const addImage = (url: string, mimeType?: string) => {
    if (!url.trim() || seen.has(url) || images.value.some((item) => item.url === url)) return
    seen.add(url)
    images.value.push({ url, mimeType })
    addLine(t('admin.playground.imageReceived'), 'text-purple-300')
  }
  const walk = (value: unknown, key = '') => {
    if (Array.isArray(value)) {
      value.forEach((item) => walk(item, key))
      return
    }
    if (value && typeof value === 'object') {
      Object.entries(value).forEach(([entryKey, entryValue]) => walk(entryValue, entryKey))
      return
    }
    if (typeof value !== 'string') return
    const trimmed = value.trim()
    const lowerKey = key.toLowerCase()
    if (isMediaURL(trimmed) && (trimmed.startsWith('data:image/') || /\.(png|jpe?g|webp|gif)(\?|$)/i.test(trimmed) || lowerKey.includes('image') || lowerKey === 'url')) {
      addImage(trimmed)
    }
  }
  if (!data || typeof data !== 'object') return
  const items = Array.isArray((data as { data?: unknown }).data) ? (data as { data: unknown[] }).data : []
  items.forEach((item) => {
    if (!item || typeof item !== 'object') return
    const value = item as { url?: unknown; b64_json?: unknown; mime_type?: unknown }
    if (typeof value.url === 'string' && value.url.trim()) {
      addImage(value.url, typeof value.mime_type === 'string' ? value.mime_type : undefined)
    } else if (typeof value.b64_json === 'string' && value.b64_json.trim()) {
      addImage(`data:image/png;base64,${value.b64_json}`, 'image/png')
    }
  })
  walk(data)
}

const collectVideosFromResponse = (data: unknown) => {
  const seen = new Set<string>()
  const walk = (value: unknown, key = '') => {
    if (Array.isArray(value)) {
      value.forEach((item) => walk(item, key))
      return
    }
    if (value && typeof value === 'object') {
      Object.entries(value).forEach(([entryKey, entryValue]) => walk(entryValue, entryKey))
      return
    }
    if (typeof value !== 'string') return
    const trimmed = value.trim()
    if (!trimmed || seen.has(trimmed) || videos.value.some((item) => item.url === trimmed)) return
    const lowerKey = key.toLowerCase()
    const lowerValue = trimmed.toLowerCase()
    if (isMediaURL(trimmed) && (lowerKey.includes('video') || lowerKey === 'url' || lowerValue.startsWith('data:video/') || /\.(mp4|webm|mov|m4v)(\?|$)/i.test(trimmed))) {
      seen.add(trimmed)
      videos.value.push({ url: trimmed, mimeType: 'video/mp4' })
      addLine(t('admin.playground.videoReceived'), 'text-purple-300')
    }
  }
  walk(data)
}

const isMediaURL = (value: string) => {
  const trimmed = value.trim().toLowerCase()
  return trimmed.startsWith('http://') ||
    trimmed.startsWith('https://') ||
    trimmed.startsWith('data:image/') ||
    trimmed.startsWith('data:video/') ||
    trimmed.startsWith('blob:')
}

const formatResponseText = (text: string) => {
  const trimmed = text.trim()
  if (!trimmed) return ''
  const parsed = parseJSONSafely(trimmed)
  return parsed === null ? trimmed : JSON.stringify(parsed, null, 2)
}

const parseJSONSafely = (text: string) => {
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

const extractVideoTaskInfo = (value: unknown): VideoTaskInfo | null => {
  if (!value || typeof value !== 'object') return null
  const data = (value as { data?: unknown }).data && typeof (value as { data?: unknown }).data === 'object'
    ? (value as { data: Record<string, unknown> }).data
    : value as Record<string, unknown>
  const taskId = stringValue(data.id) || stringValue(data.task_id)
  if (!taskId) return null
  const status = normalizeVideoTaskStatus(stringValue(data.status))
  const progress = normalizeProgress(data.progress, status)
  const metadata = data.metadata && typeof data.metadata === 'object' ? data.metadata as Record<string, unknown> : {}
  const contentUrl = extractFirstVideoURL(data) || extractFirstVideoURL(metadata)
  const errorObject = data.error && typeof data.error === 'object' ? data.error as Record<string, unknown> : {}
  const error = stringValue(errorObject.message) || stringValue(data.error) || stringValue(data.fail_reason)
  return { taskId, status, progress, contentUrl, error, raw: value }
}

const extractFirstVideoURL = (value: unknown): string => {
  if (!value || typeof value !== 'object') return ''
  const candidates = [
    getValueAtPath(value, ['content_url']),
    getValueAtPath(value, ['video_url']),
    getValueAtPath(value, ['videoUrl']),
    getValueAtPath(value, ['output_url']),
    getValueAtPath(value, ['result_url']),
    getValueAtPath(value, ['url']),
    getValueAtPath(value, ['videoUrls', 0]),
    getValueAtPath(value, ['outputs', 0]),
    getValueAtPath(value, ['resultUrls', 0]),
    getValueAtPath(value, ['outputUrls', 0]),
    getValueAtPath(value, ['result', 'content_url']),
    getValueAtPath(value, ['result', 'video_url']),
    getValueAtPath(value, ['result', 'videoUrl']),
    getValueAtPath(value, ['result', 'output_url']),
    getValueAtPath(value, ['result', 'result_url']),
    getValueAtPath(value, ['result', 'videoUrls', 0]),
    getValueAtPath(value, ['result', 'outputs', 0]),
    getValueAtPath(value, ['result', 'resultUrls', 0]),
    getValueAtPath(value, ['result', 'outputUrls', 0]),
    getValueAtPath(value, ['result', 'output', 'url']),
    getValueAtPath(value, ['result', 'output', 'video_url']),
    getValueAtPath(value, ['result', 'output', 'videoUrl']),
    getValueAtPath(value, ['result', 'output', 'videoUrls', 0]),
    getValueAtPath(value, ['result', 'output', 'outputs', 0]),
    getValueAtPath(value, ['result', 'output', 'resultUrls', 0]),
    getValueAtPath(value, ['result', 'output', 'outputUrls', 0]),
    getValueAtPath(value, ['data', 'content_url']),
    getValueAtPath(value, ['data', 'video_url']),
    getValueAtPath(value, ['data', 'videoUrl']),
    getValueAtPath(value, ['data', 'output_url']),
    getValueAtPath(value, ['data', 'result_url']),
    getValueAtPath(value, ['data', 'videoUrls', 0]),
    getValueAtPath(value, ['data', 'outputs', 0]),
    getValueAtPath(value, ['data', 'resultUrls', 0]),
    getValueAtPath(value, ['data', 'result', 'video_url']),
    getValueAtPath(value, ['data', 'result', 'videoUrl']),
    getValueAtPath(value, ['data', 'result', 'videoUrls', 0]),
    getValueAtPath(value, ['data', 'result', 'outputs', 0]),
    getValueAtPath(value, ['data', 'result', 'resultUrls', 0]),
    getValueAtPath(value, ['data', 'result', 'output', 'outputUrls', 0])
  ]
  for (const candidate of candidates) {
    const url = stringValue(candidate)
    if (url && isMediaURL(url)) return url
  }
  return ''
}

const getValueAtPath = (value: unknown, path: Array<string | number>): unknown => {
  let current = value
  for (const segment of path) {
    if (typeof segment === 'number') {
      if (!Array.isArray(current)) return undefined
      current = current[segment]
      continue
    }
    if (!current || typeof current !== 'object') return undefined
    current = (current as Record<string, unknown>)[segment]
  }
  return current
}

const normalizeVideoTaskStatus = (status: string): VideoTaskInfo['status'] => {
  const normalized = status.trim().toLowerCase()
  if (['success', 'succeeded', 'completed', 'complete'].includes(normalized)) return 'completed'
  if (['failure', 'failed', 'error', 'cancelled', 'canceled'].includes(normalized)) return 'failed'
  if (['in_progress', 'processing', 'running'].includes(normalized)) return 'in_progress'
  return 'queued'
}

const normalizeProgress = (value: unknown, status: VideoTaskInfo['status']) => {
  if (typeof value === 'number' && Number.isFinite(value)) return Math.max(0, Math.min(100, value))
  if (typeof value === 'string') {
    const parsed = Number(value.replace('%', ''))
    if (Number.isFinite(parsed)) return Math.max(0, Math.min(100, parsed))
  }
  return status === 'completed' || status === 'failed' ? 100 : 0
}

const stringValue = (value: unknown) => typeof value === 'string' && value.trim() ? value.trim() : ''

const delay = (ms: number) => new Promise((resolve) => window.setTimeout(resolve, ms))

const isRetriableFetchError = (error: unknown) => {
  if (!(error instanceof TypeError)) return false
  const message = error.message.toLowerCase()
  return message.includes('failed to fetch') ||
    message.includes('networkerror') ||
    message.includes('load failed')
}

const isRecoverableVideoHistoryItem = (item: MediaHistoryItem) => {
  if (item.kind !== 'video' || !item.taskId || item.url) return false
  if (item.status === 'running') return true
  return item.status === 'error' && isRetriableFetchMessage(item.error)
}

const isRetriableFetchMessage = (message?: string) => {
  const normalized = (message ?? '').toLowerCase()
  return normalized.includes('failed to fetch') ||
    normalized.includes('networkerror') ||
    normalized.includes('load failed')
}

const mediaDownloadName = (kind: MediaKind, index = 0) => {
  const extension = kind === 'image' ? 'png' : 'mp4'
  return `playground-${kind}-${Date.now()}-${index + 1}.${extension}`
}

const readHistoryItems = (storageKey: string): MediaHistoryItem[] => {
  if (typeof window === 'undefined') return []
  try {
    const raw = window.localStorage.getItem(storageKey)
    const parsed = raw ? JSON.parse(raw) : []
    if (!Array.isArray(parsed)) return []
    return parsed.filter(isMediaHistoryItem).slice(0, maxMediaHistoryItems)
  } catch {
    return []
  }
}

const loadSeparatedMediaHistory = () => {
  const image = readHistoryItems(mediaHistoryStorageKeys.image).filter((item) => item.kind === 'image')
  const video = readHistoryItems(mediaHistoryStorageKeys.video).filter((item) => item.kind === 'video')
  if (image.length > 0 || video.length > 0 || typeof window === 'undefined') {
    return { image, video }
  }

  const legacy = readHistoryItems(legacyMediaHistoryStorageKey)
  const migrated = {
    image: legacy.filter((item) => item.kind === 'image').slice(0, maxMediaHistoryItems),
    video: legacy.filter((item) => item.kind === 'video').slice(0, maxMediaHistoryItems)
  }
  saveMediaHistory('image', migrated.image)
  saveMediaHistory('video', migrated.video)
  return migrated
}

const saveMediaHistory = (kind: MediaKind, items = getMediaHistory(kind)) => {
  if (typeof window === 'undefined') return
  const storageKey = mediaHistoryStorageKeys[kind]
  try {
    window.localStorage.setItem(storageKey, JSON.stringify(items))
  } catch {
    const compact = items.filter((item) => !item.url.startsWith('data:')).slice(0, 10)
    try {
      window.localStorage.setItem(storageKey, JSON.stringify(compact))
    } catch {
      // Ignore storage quota errors; the current page still keeps the latest results.
    }
  }
}

const getMediaHistory = (kind: MediaKind) => kind === 'image' ? imageHistory.value : videoHistory.value

const setMediaHistory = (kind: MediaKind, items: MediaHistoryItem[]) => {
  if (kind === 'image') {
    imageHistory.value = items
  } else {
    videoHistory.value = items
  }
  saveMediaHistory(kind, items)
}

const startMediaHistory = (kind: MediaKind) => {
  const id = `${Date.now()}-${Math.random().toString(36).slice(2)}`
  activeMediaHistoryId.value = id
  const entry: MediaHistoryItem = {
    id,
    kind,
    url: '',
    taskId: undefined,
    model: selectedModelId.value,
    prompt: prompt.value.trim(),
    createdAt: new Date().toLocaleString(),
    status: 'running',
    progress: 8
  }
  setMediaHistory(kind, [entry, ...getMediaHistory(kind)].slice(0, maxMediaHistoryItems))
  mediaProgress.value = entry.progress
  return id
}

const startMediaProgress = (historyId: string) => {
  stopMediaProgress()
  mediaProgress.value = Math.max(mediaProgress.value, 8)
  mediaProgressTimer = window.setInterval(() => {
    if (mediaProgress.value >= 92) return
    mediaProgress.value = Math.min(92, mediaProgress.value + progressStepFor(mediaProgress.value))
    updateMediaHistory(historyId, { progress: mediaProgress.value })
  }, 900)
}

const stopMediaProgress = () => {
  if (mediaProgressTimer) {
    window.clearInterval(mediaProgressTimer)
    mediaProgressTimer = null
  }
}

const progressStepFor = (current: number) => {
  if (current < 35) return 9
  if (current < 70) return 6
  return 3
}

const updateMediaHistory = (id: string, patch: Partial<MediaHistoryItem>) => {
  if (!id) return
  const updateKind = (kind: MediaKind) => {
    const items = getMediaHistory(kind)
    if (!items.some((item) => item.id === id)) return false
    setMediaHistory(kind, items.map((item) => item.id === id ? { ...item, ...patch } : item))
    return true
  }
  updateKind('image') || updateKind('video')
}

const finishActiveMediaHistory = (nextStatus: 'success' | 'error', error?: string, item?: MediaItem) => {
  if (!activeMediaHistoryId.value) return
  stopMediaProgress()
  mediaProgress.value = nextStatus === 'success' ? 100 : mediaProgress.value
  updateMediaHistory(activeMediaHistoryId.value, {
    status: nextStatus,
    progress: nextStatus === 'success' ? 100 : mediaProgress.value,
    url: item?.url ?? '',
    mimeType: item?.mimeType,
    error
  })
  activeMediaHistoryId.value = ''
}

const appendExtraMediaHistory = (kind: MediaKind, items: MediaItem[]) => {
  const createdAt = new Date().toLocaleString()
  const entries: MediaHistoryItem[] = items.map((item, index) => ({
    id: `${Date.now()}-${index}-${Math.random().toString(36).slice(2)}`,
    kind,
    url: item.url,
    taskId: undefined,
    mimeType: item.mimeType,
    model: selectedModelId.value,
    prompt: prompt.value.trim(),
    createdAt,
    status: 'success',
    progress: 100
  }))
  setMediaHistory(kind, [...entries, ...getMediaHistory(kind)].slice(0, maxMediaHistoryItems))
}

const clearMediaHistory = () => {
  if (mode.value === 'image' || mode.value === 'video') {
    setMediaHistory(mode.value, [])
    return
  }
  setMediaHistory('image', [])
  setMediaHistory('video', [])
}

const isMediaHistoryItem = (value: unknown): value is MediaHistoryItem => {
  if (!value || typeof value !== 'object') return false
  const item = value as Partial<MediaHistoryItem>
  if ((item.kind !== 'image' && item.kind !== 'video') ||
    typeof item.url !== 'string' ||
    typeof item.model !== 'string' ||
    typeof item.prompt !== 'string' ||
    typeof item.createdAt !== 'string') {
    return false
  }
  item.status = item.status === 'running' || item.status === 'success' || item.status === 'error' ? item.status : 'success'
  item.progress = typeof item.progress === 'number' ? item.progress : item.status === 'success' ? 100 : 0
  item.taskId = typeof item.taskId === 'string' && item.taskId.trim() ? item.taskId.trim() : undefined
  return true
}

const handleEvent = (event: { type: string; text?: string; model?: string; success?: boolean; error?: string; image_url?: string; video_url?: string; mime_type?: string }) => {
  if (event.type === 'test_start') {
    addLine(t('admin.playground.connected'), 'text-green-300')
    return
  }
  if (event.type === 'content' && event.text) {
    addLine(event.text, 'text-gray-100')
    return
  }
  if (event.type === 'image' && event.image_url) {
    images.value.push({ url: event.image_url, mimeType: event.mime_type })
    addLine(t('admin.playground.imageReceived'), 'text-purple-300')
    return
  }
  if (event.type === 'video' && event.video_url) {
    videos.value.push({ url: event.video_url, mimeType: event.mime_type })
    addLine(t('admin.playground.videoReceived'), 'text-purple-300')
    return
  }
  if (event.type === 'test_complete') {
    status.value = event.success ? 'success' : 'error'
    return
  }
  if (event.type === 'error') {
    status.value = 'error'
    addLine(event.error || 'Unknown error', 'text-red-300')
  }
}
</script>
