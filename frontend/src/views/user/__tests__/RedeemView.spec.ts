import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import RedeemView from '../RedeemView.vue'

const {
  getHistoryMock,
  getPublicSettingsMock,
  refreshUserMock,
  showErrorMock,
  showSuccessMock,
  showWarningMock,
  fetchActiveSubscriptionsMock
} = vi.hoisted(() => ({
  getHistoryMock: vi.fn(),
  getPublicSettingsMock: vi.fn(),
  refreshUserMock: vi.fn(),
  showErrorMock: vi.fn(),
  showSuccessMock: vi.fn(),
  showWarningMock: vi.fn(),
  fetchActiveSubscriptionsMock: vi.fn()
}))

vi.mock('@/api', () => ({
  redeemAPI: {
    getHistory: getHistoryMock,
    redeem: vi.fn()
  },
  authAPI: {
    getPublicSettings: getPublicSettingsMock
  }
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    user: {
      balance: 12.34,
      concurrency: 5
    },
    refreshUser: refreshUserMock
  })
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: showErrorMock,
    showSuccess: showSuccessMock,
    showWarning: showWarningMock
  })
}))

vi.mock('@/stores/subscriptions', () => ({
  useSubscriptionStore: () => ({
    fetchActiveSubscriptions: fetchActiveSubscriptionsMock
  })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  const translations: Record<string, string> = {
    'redeem.redeemCodeLabel': '兑换码',
    'redeem.rechargeLink': '如需充值看这里！'
  }

  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => translations[key] ?? key
    })
  }
})

describe('RedeemView', () => {
  beforeEach(() => {
    getHistoryMock.mockReset().mockResolvedValue([])
    getPublicSettingsMock.mockReset().mockResolvedValue({ contact_info: '' })
    refreshUserMock.mockReset()
    showErrorMock.mockReset()
    showSuccessMock.mockReset()
    showWarningMock.mockReset()
    fetchActiveSubscriptionsMock.mockReset()
  })

  it('shows a recharge link next to the redeem code label', async () => {
    const wrapper = mount(RedeemView, {
      global: {
        stubs: {
          AppLayout: { template: '<main><slot /></main>' },
          Icon: { template: '<span />' }
        }
      }
    })

    await flushPromises()

    const label = wrapper.get('label[for="code"]')
    const link = wrapper.get('a[href="https://pay.ldxp.cn/shop/UA3PMTYS"]')

    expect(label.text()).toBe('兑换码')
    expect(label.element.parentElement?.contains(link.element)).toBe(true)
    expect(link.text()).toBe('如需充值看这里！')
    expect(link.attributes('target')).toBe('_blank')
    expect(link.attributes('rel')).toBe('noopener noreferrer')
  })
})
