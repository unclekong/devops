<template>
  <div class="ops-page">
    <div class="ops-header">
      <div>
        <h2 class="ops-title">成本管理</h2>
        <p class="ops-subtitle">按事业部维度统计云资源成本与预算执行情况</p>
      </div>
      <div class="flex items-center gap-3">
        <el-date-picker v-model="month" type="month" value-format="YYYY-MM" placeholder="选择账期" style="width: 150px" @change="loadData" />
        <el-button type="primary" :loading="calculating" @click="handleCalculate">重新计算成本</el-button>
      </div>
    </div>

    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">本月成本</div>
        <div class="kpi-value">¥ {{ formatMoney(overview.total) }}</div>
        <div class="kpi-foot">账期 {{ overview.month || month }}</div>
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">月度预算</div>
        <div class="kpi-value">¥ {{ formatMoney(totalBudget) }}</div>
        <div class="kpi-foot">共 {{ budgets.length }} 个事业部</div>
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">预算使用率</div>
        <div class="kpi-value">{{ budgetUsage }}%</div>
        <el-progress :percentage="Math.min(Number(budgetUsage), 100)" :stroke-width="8" :show-text="false" :status="Number(budgetUsage) > 100 ? 'exception' : 'success'" />
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">超预算事业部</div>
        <div class="kpi-value text-red-500">{{ overBudgetCount }}</div>
        <div class="kpi-foot">需重点关注成本</div>
      </el-card>
    </div>

    <div class="grid grid-cols-1 xl:grid-cols-3 gap-4 mt-4">
      <el-card shadow="never">
        <template #header><span class="card-title">事业部成本占比</span></template>
        <Chart :options="deptOption" height="280px" />
      </el-card>
      <el-card shadow="never">
        <template #header><span class="card-title">云厂商成本分布</span></template>
        <Chart :options="providerOption" height="280px" />
      </el-card>
      <el-card shadow="never">
        <template #header><span class="card-title">近 6 个月成本趋势</span></template>
        <Chart :options="trendOption" height="280px" />
      </el-card>
    </div>

    <div class="grid grid-cols-1 xl:grid-cols-2 gap-4 mt-4">
      <el-card shadow="never">
        <template #header><span class="card-title">事业部预算执行</span></template>
        <el-table :data="budgets" size="small">
          <el-table-column prop="department" label="事业部" min-width="120" />
          <el-table-column label="预算" width="120" align="right">
            <template #default="{ row }">¥{{ formatMoney(row.budget) }}</template>
          </el-table-column>
          <el-table-column label="已用" width="120" align="right">
            <template #default="{ row }">¥{{ formatMoney(row.amount) }}</template>
          </el-table-column>
          <el-table-column label="使用率" min-width="160">
            <template #default="{ row }">
              <el-progress :percentage="Math.min(Number(row.usagePercent || 0), 100)" :status="row.overBudget ? 'exception' : 'success'" :stroke-width="8" />
              <span class="text-xs text-gray-400">{{ row.usagePercent }}%</span>
            </template>
          </el-table-column>
        </el-table>
      </el-card>

      <el-card shadow="never">
        <template #header>
          <div class="flex justify-between items-center">
            <span class="card-title">成本明细</span>
            <div class="flex gap-2">
              <el-select v-model="listQuery.departmentId" placeholder="事业部" clearable size="small" style="width: 130px" @change="loadList">
                <el-option v-for="d in departments" :key="d.ID" :label="d.name" :value="d.ID" />
              </el-select>
              <el-select v-model="listQuery.provider" placeholder="云厂商" clearable size="small" style="width: 120px" @change="loadList">
                <el-option v-for="p in ['aliyun', 'aws', 'cloudflare', 'tencent', 'huawei']" :key="p" :label="p" :value="p" />
              </el-select>
            </div>
          </div>
        </template>
        <el-table :data="costList" size="small" v-loading="listLoading">
          <el-table-column prop="resourceName" label="资源" min-width="150" show-overflow-tooltip />
          <el-table-column prop="department" label="事业部" width="110" />
          <el-table-column prop="provider" label="云厂商" width="100" />
          <el-table-column label="金额" width="110" align="right">
            <template #default="{ row }">¥{{ formatMoney(row.amount) }}</template>
          </el-table-column>
        </el-table>
        <div class="pager">
          <el-pagination
            v-model:current-page="listQuery.page"
            v-model:page-size="listQuery.pageSize"
            :total="listTotal"
            layout="total, prev, pager, next"
            @change="loadList"
          />
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup>
  import { computed, onMounted, reactive, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import 'echarts'
  import Chart from '@/components/charts/index.vue'
  import { getCostOverview, getCostList, calculateCost, getDepartments } from '@/api/ops/cost'

  defineOptions({ name: 'OpsCost' })

  const month = ref(new Date().toISOString().slice(0, 7))
  const overview = ref({})
  const budgets = computed(() => overview.value.budgets || [])
  const calculating = ref(false)
  const departments = ref([])
  const costList = ref([])
  const listTotal = ref(0)
  const listLoading = ref(false)
  const listQuery = reactive({ page: 1, pageSize: 10, month: month.value, departmentId: undefined, provider: '' })

  const totalBudget = computed(() => budgets.value.reduce((sum, i) => sum + Number(i.budget || 0), 0))
  const overBudgetCount = computed(() => budgets.value.filter((i) => i.overBudget).length)
  const budgetUsage = computed(() => {
    if (!totalBudget.value) return 0
    return ((Number(overview.value.total || 0) / totalBudget.value) * 100).toFixed(1)
  })

  const deptOption = computed(() => ({
    tooltip: { trigger: 'item', formatter: '{b}: ¥{c} ({d}%)' },
    legend: { bottom: 0, type: 'scroll' },
    series: [{
      type: 'pie',
      radius: ['40%', '68%'],
      data: (overview.value.byDepartment || []).map((i) => ({ name: i.name, value: i.value }))
    }]
  }))

  const providerOption = computed(() => ({
    tooltip: { trigger: 'axis' },
    grid: { left: 60, right: 20, top: 20, bottom: 30 },
    xAxis: { type: 'category', data: (overview.value.byProvider || []).map((i) => i.name) },
    yAxis: { type: 'value', name: '元' },
    series: [{ type: 'bar', barWidth: 36, itemStyle: { borderRadius: [6, 6, 0, 0] }, data: (overview.value.byProvider || []).map((i) => i.value) }]
  }))

  const trendOption = computed(() => {
    const trend = overview.value.trend || []
    return {
      tooltip: { trigger: 'axis' },
      grid: { left: 60, right: 20, top: 20, bottom: 30 },
      xAxis: { type: 'category', data: trend.map((i) => i.month) },
      yAxis: { type: 'value', name: '元' },
      series: [{ type: 'line', smooth: true, areaStyle: { opacity: 0.15 }, data: trend.map((i) => i.amount) }]
    }
  })

  const loadData = async () => {
    listQuery.month = month.value
    listQuery.page = 1
    const [overviewRes, listRes, deptRes] = await Promise.all([
      getCostOverview(month.value),
      getCostList({ ...listQuery }),
      getDepartments()
    ])
    if (overviewRes.code === 0) overview.value = overviewRes.data || {}
    if (listRes.code === 0) {
      costList.value = listRes.data.list || []
      listTotal.value = listRes.data.total || 0
    }
    if (deptRes.code === 0) departments.value = deptRes.data || []
  }

  const loadList = async () => {
    listLoading.value = true
    try {
      const res = await getCostList({ ...listQuery, month: month.value })
      if (res.code === 0) {
        costList.value = res.data.list || []
        listTotal.value = res.data.total || 0
      }
    } finally {
      listLoading.value = false
    }
  }

  const handleCalculate = async () => {
    calculating.value = true
    try {
      const res = await calculateCost(month.value)
      if (res.code === 0) {
        ElMessage.success(res.data?.message || '计算完成')
        loadData()
      } else {
        ElMessage.error(res.msg)
      }
    } finally {
      calculating.value = false
    }
  }

  const formatMoney = (v) => Number(v || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })

  onMounted(loadData)
</script>

<style scoped>
  .ops-page { padding: 16px; height: 100%; overflow: auto; background: #f6f8fb; }
  .ops-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
  .ops-title { font-size: 20px; font-weight: 600; margin: 0; color: #1f2d3d; }
  .ops-subtitle { font-size: 12px; color: #8a94a6; margin: 4px 0 0; }
  .kpi-card { border-radius: 10px; }
  .kpi-label { font-size: 13px; color: #8a94a6; }
  .kpi-value { font-size: 26px; font-weight: 600; margin: 8px 0 4px; color: #1f2d3d; }
  .kpi-foot { font-size: 12px; color: #a3adc2; }
  .card-title { font-weight: 600; font-size: 14px; color: #1f2d3d; }
  .pager { display: flex; justify-content: flex-end; margin-top: 12px; }
</style>
