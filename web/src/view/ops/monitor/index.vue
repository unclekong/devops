<template>
  <div class="ops-page">
    <div class="ops-header">
      <div>
        <h2 class="ops-title">资源监控</h2>
        <p class="ops-subtitle">CPU、内存、磁盘、网络实时监控与目标可用性检测</p>
      </div>
      <div class="flex items-center gap-3">
        <el-switch v-model="autoRefresh" active-text="自动刷新" />
        <el-button type="primary" :loading="loading" @click="loadAll">立即刷新</el-button>
        <el-button type="success" @click="handleCheckAll">检测全部目标</el-button>
      </div>
    </div>

    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">CPU 使用率</div>
        <div class="kpi-value">{{ metrics.cpuPercent ?? 0 }}%</div>
        <el-progress :percentage="Math.min(metrics.cpuPercent || 0, 100)" :show-text="false" :stroke-width="8" />
        <div class="kpi-foot">负载 {{ metrics.load1 }} / {{ metrics.load5 }} / {{ metrics.load15 }}</div>
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">内存使用率</div>
        <div class="kpi-value">{{ metrics.memoryPercent ?? 0 }}%</div>
        <el-progress :percentage="Math.min(metrics.memoryPercent || 0, 100)" :show-text="false" :stroke-width="8" status="success" />
        <div class="kpi-foot">{{ formatBytes(metrics.memoryUsed) }} / {{ formatBytes(metrics.memoryTotal) }}</div>
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">磁盘使用率</div>
        <div class="kpi-value">{{ metrics.diskPercent ?? 0 }}%</div>
        <el-progress :percentage="Math.min(metrics.diskPercent || 0, 100)" :show-text="false" :stroke-width="8" status="warning" />
        <div class="kpi-foot">{{ formatBytes(metrics.diskUsed) }} / {{ formatBytes(metrics.diskTotal) }}</div>
      </el-card>
      <el-card shadow="hover" class="kpi-card">
        <div class="kpi-label">监控目标</div>
        <div class="kpi-value">{{ summary.up ?? 0 }} / {{ summary.total ?? 0 }}</div>
        <div class="kpi-foot text-red-500">异常 {{ summary.down ?? 0 }} 个</div>
        <div class="kpi-foot">网卡入/出：{{ formatBytes(metrics.netInBytes) }} / {{ formatBytes(metrics.netOutBytes) }}</div>
      </el-card>
    </div>

    <div class="grid grid-cols-1 xl:grid-cols-2 gap-4 mt-4">
      <el-card shadow="never">
        <template #header><span class="card-title">CPU 使用率趋势（近 60 分钟）</span></template>
        <Chart :options="cpuOption" height="260px" />
      </el-card>
      <el-card shadow="never">
        <template #header><span class="card-title">内存 / 磁盘使用率趋势</span></template>
        <Chart :options="memOption" height="260px" />
      </el-card>
    </div>

    <el-card shadow="never" class="mt-4">
      <template #header>
        <div class="flex justify-between items-center">
          <span class="card-title">监控目标</span>
          <el-button type="primary" size="small" @click="openTargetDialog()">新增目标</el-button>
        </div>
      </template>
      <el-table :data="targets" v-loading="loading" size="small">
        <el-table-column prop="name" label="名称" min-width="150" />
        <el-table-column prop="type" label="类型" width="100" />
        <el-table-column label="地址" min-width="240">
          <template #default="{ row }">{{ row.address }}{{ row.port ? ':' + row.port : '' }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'up' ? 'success' : row.status === 'down' ? 'danger' : 'info'" size="small">
              {{ row.status === 'up' ? '正常' : row.status === 'down' ? '异常' : '未知' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="响应耗时" width="110">
          <template #default="{ row }">{{ row.responseMs }} ms</template>
        </el-table-column>
        <el-table-column label="最后检测" width="170">
          <template #default="{ row }">{{ row.lastCheckAt ? formatDate(row.lastCheckAt) : '-' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button link type="success" @click="handleCheck(row)">检测</el-button>
            <el-button link type="primary" @click="openTargetDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除该监控目标？" @confirm="removeTarget(row)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-card shadow="never" class="mt-4">
      <template #header><span class="card-title">当前告警</span></template>
      <el-table :data="alerts" size="small">
        <el-table-column label="级别" width="90">
          <template #default="{ row }">
            <el-tag :type="row.level === 'critical' ? 'danger' : row.level === 'warning' ? 'warning' : 'info'" size="small">{{ row.level }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" width="200" />
        <el-table-column prop="message" label="内容" min-width="300" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">{{ row.status === 'open' ? '未处理' : row.status === 'acked' ? '处理中' : '已解决' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button v-if="row.status === 'open'" link type="primary" @click="handleAck(row)">标记处理</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="targetDialog.visible" :title="targetDialog.form.ID ? '编辑监控目标' : '新增监控目标'" width="520px">
      <el-form :model="targetDialog.form" label-width="90px">
        <el-form-item label="名称" required><el-input v-model="targetDialog.form.name" /></el-form-item>
        <el-form-item label="类型" required>
          <el-select v-model="targetDialog.form.type" style="width: 100%">
            <el-option label="HTTP" value="http" />
            <el-option label="TCP" value="tcp" />
          </el-select>
        </el-form-item>
        <el-form-item label="地址" required><el-input v-model="targetDialog.form.address" placeholder="https://example.com 或 IP/域名" /></el-form-item>
        <el-form-item label="端口"><el-input-number v-model="targetDialog.form.port" :min="0" :max="65535" style="width: 100%" /></el-form-item>
        <el-form-item label="启用"><el-switch v-model="targetDialog.form.enabled" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="targetDialog.form.remark" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="targetDialog.visible = false">取消</el-button>
        <el-button type="primary" @click="submitTarget">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
  import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import 'echarts'
  import Chart from '@/components/charts/index.vue'
  import {
    getMonitorOverview, getMonitorSeries, createTarget, updateTarget, deleteTarget,
    checkTarget, checkAllTargets, ackAlert
  } from '@/api/ops/monitor'

  defineOptions({ name: 'OpsMonitor' })

  const loading = ref(false)
  const autoRefresh = ref(true)
  const metrics = ref({})
  const summary = ref({})
  const targets = ref([])
  const alerts = ref([])
  const series = reactive({ cpu: [], memory: [], disk: [] })
  let timer = null

  const cpuOption = computed(() => ({
    tooltip: { trigger: 'axis' },
    grid: { left: 50, right: 20, top: 20, bottom: 30 },
    xAxis: { type: 'category', data: series.cpu.map((i) => i.timestamp.slice(11, 16)) },
    yAxis: { type: 'value', max: 100, name: '%' },
    series: [{ type: 'line', smooth: true, showSymbol: false, areaStyle: { opacity: 0.15 }, data: series.cpu.map((i) => i.value) }]
  }))

  const memOption = computed(() => ({
    tooltip: { trigger: 'axis' },
    legend: { top: 0 },
    grid: { left: 50, right: 20, top: 40, bottom: 30 },
    xAxis: { type: 'category', data: series.memory.map((i) => i.timestamp.slice(11, 16)) },
    yAxis: { type: 'value', max: 100, name: '%' },
    series: [
      { name: '内存', type: 'line', smooth: true, showSymbol: false, data: series.memory.map((i) => i.value) },
      { name: '磁盘', type: 'line', smooth: true, showSymbol: false, data: series.disk.map((i) => i.value) }
    ]
  }))

  const loadAll = async () => {
    loading.value = true
    try {
      const [overviewRes, cpuRes, memRes, diskRes] = await Promise.all([
        getMonitorOverview(),
        getMonitorSeries('cpu', 60),
        getMonitorSeries('memory', 60),
        getMonitorSeries('disk', 60)
      ])
      if (overviewRes.code === 0) {
        metrics.value = overviewRes.data.metrics || {}
        summary.value = overviewRes.data.summary || {}
        targets.value = overviewRes.data.targets || []
        alerts.value = overviewRes.data.alerts || []
      }
      if (cpuRes.code === 0) series.cpu = cpuRes.data || []
      if (memRes.code === 0) series.memory = memRes.data || []
      if (diskRes.code === 0) series.disk = diskRes.data || []
    } finally {
      loading.value = false
    }
  }

  const targetDialog = reactive({ visible: false, form: {} })

  const openTargetDialog = (row) => {
    targetDialog.form = row
      ? { ...row }
      : { name: '', type: 'http', address: '', port: 0, enabled: true, remark: '' }
    targetDialog.visible = true
  }

  const submitTarget = async () => {
    if (!targetDialog.form.name || !targetDialog.form.address) return ElMessage.warning('请填写名称与地址')
    const api = targetDialog.form.ID ? updateTarget : createTarget
    const res = await api(targetDialog.form)
    if (res.code === 0) {
      ElMessage.success('保存成功')
      targetDialog.visible = false
      loadAll()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const removeTarget = async (row) => {
    const res = await deleteTarget(row.ID)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      loadAll()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const handleCheck = async (row) => {
    const res = await checkTarget(row.ID)
    if (res.code === 0) {
      ElMessage.success(`检测完成：${res.data.status === 'up' ? '正常' : '异常'}，耗时 ${res.data.responseMs}ms`)
      loadAll()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const handleCheckAll = async () => {
    const res = await checkAllTargets()
    if (res.code === 0) {
      ElMessage.success(`已完成 ${res.data?.length || 0} 个目标检测`)
      loadAll()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const handleAck = async (row) => {
    const res = await ackAlert(row.ID)
    if (res.code === 0) {
      ElMessage.success('已标记处理')
      loadAll()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const formatBytes = (v) => {
    const n = Number(v || 0)
    if (!n) return '0 B'
    const units = ['B', 'KB', 'MB', 'GB', 'TB']
    const i = Math.min(Math.floor(Math.log(n) / Math.log(1024)), units.length - 1)
    return `${(n / Math.pow(1024, i)).toFixed(1)} ${units[i]}`
  }
  const formatDate = (v) => (v ? new Date(v).toLocaleString('zh-CN') : '-')

  onMounted(() => {
    loadAll()
    timer = setInterval(() => {
      if (autoRefresh.value) loadAll()
    }, 15000)
  })
  onUnmounted(() => timer && clearInterval(timer))
</script>

<style scoped>
  .ops-page { padding: 16px; height: 100%; overflow: auto; background: #f6f8fb; }
  .ops-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
  .ops-title { font-size: 20px; font-weight: 600; margin: 0; color: #1f2d3d; }
  .ops-subtitle { font-size: 12px; color: #8a94a6; margin: 4px 0 0; }
  .kpi-card { border-radius: 10px; }
  .kpi-label { font-size: 13px; color: #8a94a6; }
  .kpi-value { font-size: 26px; font-weight: 600; margin: 8px 0; color: #1f2d3d; }
  .kpi-foot { font-size: 12px; color: #a3adc2; margin-top: 4px; }
  .card-title { font-weight: 600; font-size: 14px; color: #1f2d3d; }
</style>
