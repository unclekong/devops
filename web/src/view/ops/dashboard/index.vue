<template>
  <div class="ops-page">
    <div class="ops-header">
      <div>
        <h2 class="ops-title">运维总览</h2>
        <p class="ops-subtitle">系统运行状态、资源使用与成本分析</p>
      </div>
      <div class="flex items-center gap-3">
        <span class="text-xs text-gray-400">{{ updatedAt }}</span>
        <el-button type="primary" :loading="loading" @click="loadData">刷新数据</el-button>
      </div>
    </div>

    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">资源总数</div>
        <div class="kpi-value">{{ overview.resource?.total ?? 0 }}</div>
        <div class="kpi-foot">30 天内到期 {{ overview.resource?.expiringCount ?? 0 }} 个</div>
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">本月成本</div>
        <div class="kpi-value">¥ {{ formatMoney(overview.cost?.monthTotal) }}</div>
        <div class="kpi-foot">账期 {{ overview.cost?.month || '-' }}</div>
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">未处理告警</div>
        <div class="kpi-value text-red-500">{{ overview.alert?.open ?? 0 }}</div>
        <div class="kpi-foot">严重告警 {{ overview.alert?.critical ?? 0 }} 条</div>
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">监控异常</div>
        <div class="kpi-value text-orange-500">{{ overview.monitor?.targetDown ?? 0 }}</div>
        <div class="kpi-foot">监控目标 {{ overview.monitor?.targetCount ?? 0 }} 个</div>
      </el-card>
    </div>

    <div class="grid grid-cols-1 xl:grid-cols-3 gap-4 mt-4">
      <el-card shadow="never" class="chart-card">
        <template #header><span class="card-title">资源平台分布</span></template>
        <Chart :options="providerOption" height="260px" />
      </el-card>
      <el-card shadow="never" class="chart-card xl:col-span-2">
        <template #header><span class="card-title">近 6 个月成本趋势</span></template>
        <Chart :options="trendOption" height="260px" />
      </el-card>
    </div>

    <div class="grid grid-cols-1 xl:grid-cols-3 gap-4 mt-4">
      <el-card shadow="never">
        <template #header><span class="card-title">系统运行状态</span></template>
        <div class="metric-row"><span>CPU 使用率</span><b>{{ metrics.cpuPercent ?? 0 }}%</b></div>
        <el-progress :percentage="Math.min(metrics.cpuPercent || 0, 100)" :stroke-width="10" :show-text="false" status="success" />
        <div class="metric-row mt-4"><span>内存使用率</span><b>{{ metrics.memoryPercent ?? 0 }}%</b></div>
        <el-progress :percentage="Math.min(metrics.memoryPercent || 0, 100)" :stroke-width="10" :show-text="false" />
        <div class="metric-row mt-4"><span>磁盘使用率</span><b>{{ metrics.diskPercent ?? 0 }}%</b></div>
        <el-progress :percentage="Math.min(metrics.diskPercent || 0, 100)" :stroke-width="10" :show-text="false" status="warning" />
        <el-descriptions :column="1" size="small" class="mt-5">
          <el-descriptions-item label="主机名">{{ systemInfo.hostname || '-' }}</el-descriptions-item>
          <el-descriptions-item label="操作系统">{{ systemInfo.platform || systemInfo.os || '-' }}</el-descriptions-item>
          <el-descriptions-item label="运行时长">{{ formatUptime(systemInfo.uptime) }}</el-descriptions-item>
          <el-descriptions-item label="负载 (1/5/15)">{{ metrics.load1 }} / {{ metrics.load5 }} / {{ metrics.load15 }}</el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card shadow="never">
        <template #header><span class="card-title">成本按事业部分布</span></template>
        <Chart :options="deptOption" height="280px" />
      </el-card>

      <el-card shadow="never">
        <template #header>
          <div class="flex justify-between items-center">
            <span class="card-title">最新告警</span>
            <el-tag size="small" type="danger">{{ overview.alert?.open ?? 0 }} 未处理</el-tag>
          </div>
        </template>
        <el-empty v-if="!overview.alert?.list?.length" description="暂无告警" :image-size="70" />
        <div v-for="item in overview.alert?.list || []" :key="item.ID" class="alert-item">
          <el-tag :type="item.level === 'critical' ? 'danger' : 'warning'" size="small">{{ item.level }}</el-tag>
          <div class="flex-1 min-w-0">
            <div class="alert-title">{{ item.title }}</div>
            <div class="alert-msg">{{ item.message }}</div>
          </div>
        </div>
      </el-card>
    </div>

    <el-card shadow="never" class="mt-4">
      <template #header><span class="card-title">即将到期资源</span></template>
      <el-table :data="overview.resource?.expiring || []" size="small">
        <el-table-column prop="name" label="资源名称" min-width="160" />
        <el-table-column prop="provider" label="云厂商" width="110" />
        <el-table-column prop="type" label="类型" width="110" />
        <el-table-column prop="department" label="事业部" width="120" />
        <el-table-column prop="address" label="地址" min-width="180" show-overflow-tooltip />
        <el-table-column label="到期时间" width="170">
          <template #default="{ row }">{{ formatDate(row.expireAt) }}</template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
  import { computed, onMounted, reactive, ref } from 'vue'
  import 'echarts'
  import Chart from '@/components/charts/index.vue'
  import { getDashboardOverview } from '@/api/ops/dashboard'

  defineOptions({ name: 'OpsDashboard' })

  const loading = ref(false)
  const updatedAt = ref('')
  const overview = reactive({})
  const metrics = computed(() => overview.system?.metrics || {})
  const systemInfo = computed(() => overview.system?.info || {})

  const providerOption = computed(() => ({
    tooltip: { trigger: 'item' },
    legend: { bottom: 0 },
    series: [{
      type: 'pie',
      radius: ['45%', '70%'],
      avoidLabelOverlap: true,
      itemStyle: { borderRadius: 6, borderColor: '#fff', borderWidth: 2 },
      label: { show: false },
      data: (overview.resource?.byProvider || []).map((i) => ({ name: i.name || '未知', value: i.value }))
    }]
  }))

  const trendOption = computed(() => {
    const list = overview.cost?.trend || []
    return {
      tooltip: { trigger: 'axis' },
      grid: { left: 50, right: 20, top: 20, bottom: 30 },
      xAxis: { type: 'category', data: list.map((i) => i.month) },
      yAxis: { type: 'value', name: '元' },
      series: [{
        type: 'line',
        smooth: true,
        symbolSize: 7,
        areaStyle: { opacity: 0.15 },
        itemStyle: { color: '#409eff' },
        data: list.map((i) => i.amount)
      }]
    }
  })

  const deptOption = computed(() => ({
    tooltip: { trigger: 'item', formatter: '{b}: ¥{c} ({d}%)' },
    legend: { bottom: 0, type: 'scroll' },
    series: [{
      type: 'pie',
      radius: '62%',
      center: ['50%', '45%'],
      data: (overview.cost?.byDepartment || []).map((i) => ({ name: i.name || '未分配', value: i.value }))
    }]
  }))

  const loadData = async () => {
    loading.value = true
    try {
      const res = await getDashboardOverview()
      if (res.code === 0) {
        Object.assign(overview, res.data)
        updatedAt.value = '更新于 ' + new Date().toLocaleTimeString()
      }
    } finally {
      loading.value = false
    }
  }

  const formatMoney = (v) => Number(v || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
  const formatDate = (v) => (v ? new Date(v).toLocaleDateString('zh-CN') : '-')
  const formatUptime = (sec) => {
    if (!sec) return '-'
    const d = Math.floor(sec / 86400)
    const h = Math.floor((sec % 86400) / 3600)
    return `${d} 天 ${h} 小时`
  }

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
  .chart-card { border-radius: 10px; }
  .metric-row { display: flex; justify-content: space-between; font-size: 13px; color: #606b7d; margin-bottom: 6px; }
  .alert-item { display: flex; gap: 10px; padding: 10px 0; border-bottom: 1px dashed #eef1f6; }
  .alert-item:last-child { border-bottom: none; }
  .alert-title { font-size: 13px; font-weight: 500; color: #1f2d3d; }
  .alert-msg { font-size: 12px; color: #8a94a6; margin-top: 2px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
