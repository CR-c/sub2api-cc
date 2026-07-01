import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import CostProfitView from '../CostProfitView.vue'

const { listAccountCostProfit, updateAccount, getGroups, showError, showSuccess } = vi.hoisted(() => ({
  listAccountCostProfit: vi.fn(),
  updateAccount: vi.fn(),
  getGroups: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    costProfit: {
      listAccountCostProfit,
    },
    accounts: {
      update: updateAccount,
    },
    groups: {
      getAll: getGroups,
    },
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError,
    showSuccess,
  }),
}))

vi.mock('@/composables/usePersistedPageSize', () => ({
  getPersistedPageSize: () => 20,
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, string | number>) => {
        if (key === 'admin.costProfit.calculatorAccountHint') return `账号 #${params?.id}`
        const map: Record<string, string> = {
          'admin.costProfit.title': '成本与利润',
          'admin.costProfit.description': 'desc',
          'admin.costProfit.revenue': '消耗美元',
          'admin.costProfit.cost': '进货成本',
          'admin.costProfit.realizedProfit': '人民币利润',
          'admin.costProfit.margin': '利润率',
          'admin.costProfit.requests': '请求数',
          'admin.costProfit.revenueHint': 'revenue hint',
          'admin.costProfit.costHint': 'cost hint',
          'admin.costProfit.profitHint': 'profit hint',
          'admin.costProfit.marginHint': 'margin hint',
          'admin.costProfit.searchAccount': '搜索账号',
          'admin.costProfit.searchPlaceholder': '搜索',
          'admin.costProfit.platform': '平台',
          'admin.costProfit.allPlatforms': '全部平台',
          'admin.costProfit.status': '状态',
          'admin.costProfit.allStatuses': '全部状态',
          'admin.costProfit.group': '分组',
          'admin.costProfit.allGroups': '全部分组',
          'admin.costProfit.account': '账号',
          'admin.costProfit.exchangeRate': '汇率配置',
          'admin.costProfit.purchaseShort': '进货',
          'admin.costProfit.saleShort': '销售',
          'admin.costProfit.editPrices': '设置汇率',
          'admin.costProfit.calculatorTitle': '汇率设置',
          'admin.costProfit.selectAccountHint': '选择账号',
          'admin.costProfit.emptySelection': '请选择账号',
          'admin.costProfit.savePrices': '保存价格设置',
          'admin.costProfit.saveSuccess': '价格设置已保存',
          'admin.costProfit.saveFailed': '保存失败',
          'admin.costProfit.loadFailed': '加载失败',
          'admin.costProfit.empty': '暂无数据',
          'admin.dashboard.timeRange': '时间范围',
          'admin.accounts.status.active': 'active',
          'admin.accounts.status.inactive': 'inactive',
          'admin.accounts.status.error': 'error',
          'usage.model': '模型',
          'common.refresh': '刷新',
          'common.search': '搜索',
          'common.reset': '重置',
          'common.actions': '操作',
          'common.loading': '加载中',
          'common.saving': '保存中',
        }
        return map[key] ?? key
      },
    }),
  }
})

const AppLayoutStub = { template: '<div><slot /></div>' }
const DateRangePickerStub = {
  props: ['startDate', 'endDate'],
  emits: ['update:startDate', 'update:endDate', 'change'],
  template: '<div data-test="date-range"></div>',
}
const PaginationStub = {
  props: ['page', 'pageSize', 'total'],
  emits: ['update:page', 'update:pageSize'],
  template: '<div data-test="pagination"></div>',
}

const account = {
  id: 2419,
  name: '章鱼-gml',
  platform: 'openai',
  type: 'upstream',
  extra: {
    price_profit_calculator: {
      purchaseYuanPerUsd: 0.1736,
      saleYuanPerUsd: 0.2,
    },
  },
}

function mountView() {
  return mount(CostProfitView, {
    global: {
      stubs: {
        AppLayout: AppLayoutStub,
        DateRangePicker: DateRangePickerStub,
        Pagination: PaginationStub,
        Icon: true,
      },
    },
  })
}

describe('CostProfitView', () => {
  beforeEach(() => {
    listAccountCostProfit.mockReset()
    updateAccount.mockReset()
    getGroups.mockReset()
    showError.mockReset()
    showSuccess.mockReset()

    getGroups.mockResolvedValue([{ id: 18, name: '质谱' }])
    listAccountCostProfit.mockResolvedValue({
      items: [{
        account,
        summary: {
          account_id: 2419,
          requests: 3,
          total_input_tokens: 1000,
          total_output_tokens: 2000,
          total_cache_creation_tokens: 0,
          total_cache_read_tokens: 500,
          total_tokens: 3500,
          total_actual_cost: 10,
          total_account_cost: 4,
          total_profit: 6,
          profit_margin: 0.6,
          average_actual_cost_per_request: 3.3333,
          average_account_cost_per_request: 1.3333,
        },
      }],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
      page_totals: {
        requests: 3,
        total_tokens: 3500,
        total_actual_cost: 10,
        total_account_cost: 4,
        total_profit: 6,
        profit_margin: 0.6,
      },
      totals: {
        requests: 3,
        total_tokens: 3500,
        total_actual_cost: 10,
        total_account_cost: 4,
        total_profit: 6,
        profit_margin: 0.6,
      },
    })
  })

  it('renders realized account profit and margin', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('成本与利润')
    expect(wrapper.text()).toContain('章鱼-gml')
    expect(wrapper.text()).toContain('$10')
    expect(wrapper.text()).toContain('¥4')
    expect(wrapper.text()).toContain('¥6')
    expect(wrapper.text()).toContain('60.00%')
    expect(wrapper.text()).toContain('进货 ¥0.1736')
    expect(wrapper.text()).toContain('销售 ¥0.2')
  })

  it('filters account list and usage profit by group', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('select').setValue('openai')
    await wrapper.findAll('select')[2].setValue('18')
    await flushPromises()

    expect(listAccountCostProfit).toHaveBeenLastCalledWith(
      expect.objectContaining({
        group: '18',
        group_id: '18',
      }),
      expect.any(Object),
    )
  })

  it('saves the selected account price calculator config', async () => {
    updateAccount.mockResolvedValue({
      ...account,
      extra: {
        ...account.extra,
        price_profit_calculator: {
          purchaseYuanPerUsd: 0.18,
          saleYuanPerUsd: 0.2,
        },
      },
    })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.findAll('button').find(button => button.text().includes('设置汇率'))!.trigger('click')
    const input = wrapper.get('[data-testid="price-profit-purchase-yuan-per-usd"]')
    await input.setValue('0.18')
    await wrapper.get('[data-testid="save-cost-profit-config"]').trigger('click')
    await flushPromises()

    expect(updateAccount).toHaveBeenCalledWith(2419, expect.objectContaining({
      extra: expect.objectContaining({
        price_profit_calculator: expect.objectContaining({
          purchaseYuanPerUsd: 0.18,
        }),
      }),
    }))
    expect(showSuccess).toHaveBeenCalledWith('价格设置已保存')
  })
})
