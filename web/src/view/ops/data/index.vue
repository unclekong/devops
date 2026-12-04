<template>
  <div class="ops-page">
    <div class="ops-header">
      <div>
        <h2 class="ops-title">数据管理</h2>
        <p class="ops-subtitle">将资源、DNS、成本、告警与监控数据导出为 Excel / CSV</p>
      </div>
    </div>

    <el-card shadow="never">
      <el-form :inline="true" :model="exportForm" class="export-form">
        <el-form-item label="数据集">
          <el-select v-model="exportForm.dataset" style="width: 180px">
            <el-option v-for="d in datasets" :key="d.key" :label="d.name" :value="d.key" />
          </el-select>
        </el-form-item>
        <el-form-item label="导出格式">
          <el-radio-group v-model="exportForm.format">
            <el-radio-button value="xlsx">Excel (.xlsx)</el-radio-button>
            <el-radio-button value="csv">CSV (.csv)</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="exportForm.dataset === 'cost'" label="账期">
          <el-date-picker v-model="exportForm.month" type="month" value-format="YYYY-MM" style="width: 150px" />
        </el-form-item>
        <el-form-item v-if="exportForm.dataset === 'resources' || exportForm.dataset === 'dns'" label="云厂商">
          <el-select v-model="exportForm.provider" clearable placeholder="全部" style="width: 140px">
            <el-option v-for="p in ['aliyun', 'aws', 'cloudflare', 'tencent', 'huawei']" :key="p" :label="p" :value="p" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="exportForm.dataset === 'resources'" label="资源类型">
          <el-select v-model="exportForm.type" clearable placeholder="全部" style="width: 140px">
            <el-option v-for="t in ['ecs', 'domain', 'certificate', 'dns', 'database', 'storage', 'cdn']" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="exporting" @click="handleExport">导出下载</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <div class="grid grid-cols-2 lg:grid-cols-5 gap-4 mt-4">
      <el-card v-for="d in datasets" :key="d.key" shadow="hover" class="dataset-card" @click="exportForm.dataset = d.key">
        <div class="dataset-name">{{ d.name }}</div>
        <div class="dataset-key">{{ d.key }}</div>
      </el-card>
    </div>

    <el-card shadow="never" class="mt-4">
      <template #header>
        <div class="flex justify-between items-center">
          <span class="card-title">导出记录</span>
          <el-button size="small" @click="loadTasks">刷新</el-button>
        </div>
      </template>
      <el-table :data="tasks" size="small" v-loading="taskLoading">
        <el-table-column prop="filename" label="文件名" min-width="260" show-overflow-tooltip />
        <el-table-column prop="dataset" label="数据集" width="140" />
        <el-table-column prop="format" label="格式" width="100" />
        <el-table-column label="大小" width="120">
          <template #default="{ row }">{{ formatSize(row.size) }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" />
        <el-table-column label="导出时间" width="180">
          <template #default="{ row }">{{ new Date(row.CreatedAt).toLocaleString('zh-CN') }}</template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
  import { onMounted, reactive, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { getDatasets, getExportTasks, exportData } from '@/api/ops/data'

  defineOptions({ name: 'OpsData' })

  const datasets = ref([])
  const tasks = ref([])
  const taskLoading = ref(false)
  const exporting = ref(false)
  const exportForm = reactive({ dataset: 'resources', format: 'xlsx', month: '', provider: '', type: '' })

  const loadTasks = async () => {
    taskLoading.value = true
    try {
      const res = await getExportTasks()
      if (res.code === 0) tasks.value = res.data || []
    } finally {
      taskLoading.value = false
    }
  }

  const handleExport = async () => {
    exporting.value = true
    try {
      const params = { ...exportForm }
      if (!params.month) delete params.month
      if (!params.provider) delete params.provider
      if (!params.type) delete params.type
      const res = await exportData(params)
      const blob = new Blob([res.data])
      const link = document.createElement('a')
      const url = URL.createObjectURL(blob)
      link.href = url
      link.download = `${exportForm.dataset}_${new Date().toISOString().slice(0, 10)}.${exportForm.format}`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      URL.revokeObjectURL(url)
      ElMessage.success('导出成功，文件已开始下载')
      loadTasks()
    } catch (e) {
      ElMessage.error('导出失败，请稍后重试')
    } finally {
      exporting.value = false
    }
  }

  const formatSize = (v) => {
    const n = Number(v || 0)
    if (!n) return '0 B'
    const units = ['B', 'KB', 'MB']
    const i = Math.min(Math.floor(Math.log(n) / Math.log(1024)), units.length - 1)
    return `${(n / Math.pow(1024, i)).toFixed(1)} ${units[i]}`
  }

  onMounted(async () => {
    const res = await getDatasets()
    if (res.code === 0) datasets.value = res.data || []
    loadTasks()
  })
</script>

<style scoped>
  .ops-page { padding: 16px; height: 100%; overflow: auto; background: #f6f8fb; }
  .ops-header { margin-bottom: 12px; }
  .ops-title { font-size: 20px; font-weight: 600; margin: 0; color: #1f2d3d; }
  .ops-subtitle { font-size: 12px; color: #8a94a6; margin: 4px 0 0; }
  .card-title { font-weight: 600; font-size: 14px; color: #1f2d3d; }
  .dataset-card { cursor: pointer; border-radius: 10px; }
  .dataset-name { font-size: 15px; font-weight: 600; color: #1f2d3d; }
  .dataset-key { font-size: 12px; color: #a3adc2; margin-top: 4px; }
  .export-form { margin-bottom: 0; }
</style>
