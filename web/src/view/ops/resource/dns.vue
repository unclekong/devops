<template>
  <div class="ops-page">
    <div class="ops-header">
      <div>
        <h2 class="ops-title">DNS 记录</h2>
        <p class="ops-subtitle">多云域名解析记录管理与解析链路诊断</p>
      </div>
      <div class="flex gap-2">
        <el-button @click="handleSync">同步解析记录</el-button>
        <el-button type="primary" @click="openDialog()">新增记录</el-button>
      </div>
    </div>

    <el-card shadow="never">
      <div class="filter-bar">
        <el-select v-model="query.zoneName" placeholder="域名" clearable filterable style="width: 220px">
          <el-option v-for="z in zones" :key="z.name" :label="`${z.name} (${z.provider})`" :value="z.name" />
        </el-select>
        <el-select v-model="query.provider" placeholder="所属平台" clearable style="width: 140px">
          <el-option v-for="p in providers" :key="p.value" :label="p.label" :value="p.value" />
        </el-select>
        <el-input v-model="query.accountName" placeholder="平台账号" clearable style="width: 170px" @keyup.enter="load" />
        <el-select v-model="query.type" placeholder="记录类型" clearable style="width: 120px">
          <el-option v-for="t in recordTypes" :key="t" :label="t" :value="t" />
        </el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <el-button @click="reset">重置</el-button>
      </div>

      <el-table :data="list" v-loading="loading" size="small" class="mt-3">
        <el-table-column prop="zoneName" label="域名" min-width="170" show-overflow-tooltip />
        <el-table-column prop="name" label="主机记录" width="120" />
        <el-table-column prop="type" label="记录类型" width="100" />
        <el-table-column prop="content" label="记录值" min-width="220" show-overflow-tooltip />
        <el-table-column prop="ttl" label="TTL" width="90" />
        <el-table-column label="代理" width="90">
          <template #default="{ row }">
            <el-tag :type="row.proxied ? 'success' : 'info'" size="small">{{ row.proxied ? '已代理' : '直连' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="provider" label="所属平台" width="110" />
        <el-table-column prop="accountName" label="平台账号" width="160" show-overflow-tooltip />
        <el-table-column label="操作" width="210" fixed="right">
          <template #default="{ row }">
            <el-button link type="success" @click="openTrace(row)">解析链路</el-button>
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除该解析记录？" @confirm="remove(row)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination v-model:current-page="query.page" v-model:page-size="query.pageSize" :total="total" :page-sizes="[10, 20, 50]" layout="total, sizes, prev, pager, next" @change="load" />
      </div>
    </el-card>

    <!-- 解析记录编辑 -->
    <el-dialog v-model="dialog.visible" :title="dialog.form.ID ? '编辑解析记录' : '新增解析记录'" width="560px">
      <el-form :model="dialog.form" label-width="90px">
        <el-form-item label="所属域名" required>
          <el-select v-model="dialog.form.resourceId" style="width: 100%" @change="onZoneChange">
            <el-option v-for="z in zones" :key="z.id" :label="`${z.name} (${z.provider})`" :value="z.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="域名"><el-input v-model="dialog.form.zoneName" /></el-form-item>
        <el-form-item label="主机记录" required><el-input v-model="dialog.form.name" placeholder="@ 或 www" /></el-form-item>
        <el-form-item label="记录类型" required>
          <el-select v-model="dialog.form.type" style="width: 100%">
            <el-option v-for="t in recordTypes" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item label="记录值" required><el-input v-model="dialog.form.content" /></el-form-item>
        <el-form-item label="TTL"><el-input-number v-model="dialog.form.ttl" :min="60" :step="60" style="width: 100%" /></el-form-item>
        <el-form-item label="平台账号"><el-input v-model="dialog.form.accountName" /></el-form-item>
        <el-form-item label="开启代理"><el-switch v-model="dialog.form.proxied" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.visible = false">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
      </template>
    </el-dialog>

    <!-- 解析链路 -->
    <el-dialog v-model="trace.visible" title="解析链路查询" width="760px">
      <div class="flex gap-2">
        <el-input v-model="trace.domain" placeholder="输入域名，如 www.example.com" @keyup.enter="runTrace" />
        <el-button type="primary" :loading="trace.loading" @click="runTrace">查询链路</el-button>
      </div>
      <div v-if="trace.data" class="mt-4">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="解析域名">{{ trace.data.domain }}</el-descriptions-item>
          <el-descriptions-item label="所属 Zone">{{ trace.data.zone || '-' }}</el-descriptions-item>
          <el-descriptions-item label="解析 IP">{{ (trace.data.resolvedIPs || []).join(', ') || '未解析到 IP' }}</el-descriptions-item>
          <el-descriptions-item label="权威 DNS">{{ (trace.data.nameservers || []).join(', ') || '未查询到' }}</el-descriptions-item>
          <el-descriptions-item label="CNAME 链路" :span="2">{{ (trace.data.cnameChain || []).join(' → ') || '无 CNAME' }}</el-descriptions-item>
        </el-descriptions>

        <el-timeline class="mt-4">
          <el-timeline-item
            v-for="(step, idx) in trace.data.steps || []"
            :key="idx"
            :type="step.ok ? 'success' : 'danger'"
            :timestamp="step.costMs ? step.costMs + ' ms' : ''"
          >
            <div class="step-title">{{ step.step }}</div>
            <div class="step-detail">{{ step.detail }}</div>
          </el-timeline-item>
        </el-timeline>

        <div v-if="(trace.data.localRecords || []).length" class="mt-3">
          <div class="step-title mb-2">平台内解析记录</div>
          <el-table :data="trace.data.localRecords" size="small">
            <el-table-column prop="zoneName" label="域名" min-width="150" />
            <el-table-column prop="name" label="主机记录" width="110" />
            <el-table-column prop="type" label="类型" width="80" />
            <el-table-column prop="content" label="记录值" min-width="180" show-overflow-tooltip />
            <el-table-column prop="provider" label="平台" width="100" />
          </el-table>
        </div>

        <el-alert
          v-for="(s, i) in trace.data.suggestions || []"
          :key="i"
          :title="s"
          type="warning"
          :closable="false"
          show-icon
          class="mt-2"
        />
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
  import { onMounted, reactive, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { getDNSList, createDNS, updateDNS, deleteDNS, getDNSZones, syncDNS, traceDNS } from '@/api/ops/resource'

  defineOptions({ name: 'OpsDNS' })

  const providers = [
    { label: '阿里云', value: 'aliyun' },
    { label: 'AWS', value: 'aws' },
    { label: 'Cloudflare', value: 'cloudflare' },
    { label: '腾讯云', value: 'tencent' },
    { label: '华为云', value: 'huawei' }
  ]
  const recordTypes = ['A', 'AAAA', 'CNAME', 'TXT', 'MX', 'NS']
  const list = ref([])
  const total = ref(0)
  const loading = ref(false)
  const zones = ref([])
  const query = reactive({ page: 1, pageSize: 10, zoneName: '', provider: '', accountName: '', type: '' })
  const dialog = reactive({ visible: false, form: {} })
  const trace = reactive({ visible: false, loading: false, domain: '', data: null })

  const load = async () => {
    loading.value = true
    try {
      const res = await getDNSList(query)
      if (res.code === 0) {
        list.value = res.data.list || []
        total.value = res.data.total || 0
      }
    } finally {
      loading.value = false
    }
  }

  const loadZones = async () => {
    const res = await getDNSZones()
    if (res.code === 0) zones.value = res.data || []
  }

  const reset = () => {
    Object.assign(query, { page: 1, zoneName: '', provider: '', accountName: '', type: '' })
    load()
  }

  const openDialog = (row) => {
    dialog.form = row
      ? { ...row }
      : { resourceId: zones.value[0]?.id, zoneName: zones.value[0]?.name || '', name: '', type: 'A', content: '', ttl: 300, proxied: false, accountName: '' }
    dialog.visible = true
  }

  const onZoneChange = (id) => {
    const zone = zones.value.find((z) => z.id === id)
    if (zone) {
      dialog.form.zoneName = zone.name
      dialog.form.provider = zone.provider
    }
  }

  const submit = async () => {
    if (!dialog.form.zoneName || !dialog.form.name) return ElMessage.warning('请填写域名与主机记录')
    const api = dialog.form.ID ? updateDNS : createDNS
    const res = await api(dialog.form)
    if (res.code === 0) {
      ElMessage.success('保存成功')
      dialog.visible = false
      load()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const remove = async (row) => {
    const res = await deleteDNS(row.ID)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      load()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const handleSync = async () => {
    const zone = zones.value.find((z) => z.name === query.zoneName) || zones.value[0]
    if (!zone) return ElMessage.warning('暂无可同步的域名')
    const res = await syncDNS(zone.id)
    if (res.code === 0) {
      ElMessage.success(`已同步 ${res.data?.count || 0} 条解析记录${res.data?.mock ? '（模拟数据）' : ''}`)
      load()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const openTrace = (row) => {
    trace.domain = row.name && row.name !== '@' ? `${row.name}.${row.zoneName}` : row.zoneName
    trace.data = null
    trace.visible = true
  }

  const runTrace = async () => {
    if (!trace.domain) return ElMessage.warning('请输入域名')
    trace.loading = true
    try {
      const res = await traceDNS(trace.domain)
      if (res.code === 0) trace.data = res.data
      else ElMessage.error(res.msg)
    } finally {
      trace.loading = false
    }
  }

  onMounted(() => {
    load()
    loadZones()
  })
</script>

<style scoped>
  .ops-page { padding: 16px; height: 100%; overflow: auto; background: #f6f8fb; }
  .ops-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
  .ops-title { font-size: 20px; font-weight: 600; margin: 0; color: #1f2d3d; }
  .ops-subtitle { font-size: 12px; color: #8a94a6; margin: 4px 0 0; }
  .filter-bar { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; }
  .pager { display: flex; justify-content: flex-end; margin-top: 12px; }
  .step-title { font-size: 13px; font-weight: 600; color: #1f2d3d; }
  .step-detail { font-size: 12px; color: #8a94a6; margin-top: 2px; }
</style>
