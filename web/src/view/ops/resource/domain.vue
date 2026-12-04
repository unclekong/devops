<template>
  <div class="ops-page">
    <div class="ops-header">
      <div>
        <h2 class="ops-title">域名</h2>
        <p class="ops-subtitle">域名资产、归属账号与到期状态管理</p>
      </div>
      <el-button type="primary" @click="openDialog()">新增域名</el-button>
    </div>

    <el-card shadow="never">
      <div class="filter-bar">
        <el-input v-model="query.domain" placeholder="域名" clearable style="width: 200px" @keyup.enter="load" />
        <el-input v-model="query.accountSubject" placeholder="账号主体" clearable style="width: 180px" @keyup.enter="load" />
        <el-select v-model="query.provider" placeholder="所属平台" clearable style="width: 130px">
          <el-option v-for="p in providers" :key="p.value" :label="p.label" :value="p.value" />
        </el-select>
        <el-input v-model="query.accountName" placeholder="平台账号" clearable style="width: 160px" @keyup.enter="load" />
        <el-select v-model="query.status" placeholder="状态" clearable style="width: 110px">
          <el-option label="运行中" value="running" />
          <el-option label="告警" value="warning" />
          <el-option label="已到期" value="expired" />
        </el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <el-button @click="reset">重置</el-button>
      </div>

      <el-table :data="list" v-loading="loading" size="small" class="mt-3">
        <el-table-column prop="address" label="域名" min-width="200" show-overflow-tooltip />
        <el-table-column prop="provider" label="所属平台" width="110" />
        <el-table-column prop="accountName" label="平台账号" width="170" show-overflow-tooltip />
        <el-table-column prop="accountSubject" label="账号主体" min-width="200" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="到期时间" width="130">
          <template #default="{ row }">
            <span :class="{ 'text-red-500': isExpiring(row.expireAt) }">{{ formatDate(row.expireAt) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="月成本" width="100" align="right">
          <template #default="{ row }">¥{{ Number(row.monthlyCost || 0).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
        <el-table-column label="操作" width="130" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除该域名？" @confirm="remove(row)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination v-model:current-page="query.page" v-model:page-size="query.pageSize" :total="total" :page-sizes="[10, 20, 50]" layout="total, sizes, prev, pager, next" @change="load" />
      </div>
    </el-card>

    <el-dialog v-model="dialog.visible" :title="dialog.form.ID ? '编辑域名' : '新增域名'" width="620px">
      <el-form :model="dialog.form" label-width="90px">
        <div class="grid grid-cols-2 gap-x-4">
          <el-form-item label="域名" required><el-input v-model="dialog.form.address" placeholder="example.com" /></el-form-item>
          <el-form-item label="资源名称"><el-input v-model="dialog.form.name" /></el-form-item>
          <el-form-item label="所属平台">
            <el-select v-model="dialog.form.provider" style="width: 100%">
              <el-option v-for="p in providers" :key="p.value" :label="p.label" :value="p.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="平台账号"><el-input v-model="dialog.form.accountName" /></el-form-item>
          <el-form-item label="账号主体"><el-input v-model="dialog.form.accountSubject" /></el-form-item>
          <el-form-item label="状态">
            <el-select v-model="dialog.form.status" style="width: 100%">
              <el-option label="运行中" value="running" />
              <el-option label="告警" value="warning" />
              <el-option label="已到期" value="expired" />
            </el-select>
          </el-form-item>
          <el-form-item label="到期时间">
            <el-date-picker v-model="dialog.form.expireAt" type="date" value-format="YYYY-MM-DDTHH:mm:ssZ" style="width: 100%" />
          </el-form-item>
          <el-form-item label="月成本">
            <el-input-number v-model="dialog.form.monthlyCost" :min="0" :precision="2" style="width: 100%" />
          </el-form-item>
          <el-form-item label="自动续费"><el-switch v-model="dialog.form.autoRenew" /></el-form-item>
          <el-form-item label="备注" class="col-span-2"><el-input v-model="dialog.form.remark" type="textarea" :rows="2" /></el-form-item>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="dialog.visible = false">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
  import { onMounted, reactive, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { getResourceList, createResource, updateResource, deleteResource } from '@/api/ops/resource'

  defineOptions({ name: 'OpsDomain' })

  const providers = [
    { label: '阿里云', value: 'aliyun' },
    { label: 'AWS', value: 'aws' },
    { label: 'Cloudflare', value: 'cloudflare' },
    { label: '腾讯云', value: 'tencent' },
    { label: '华为云', value: 'huawei' }
  ]
  const list = ref([])
  const total = ref(0)
  const loading = ref(false)
  const query = reactive({ page: 1, pageSize: 10, type: 'domain', domain: '', accountSubject: '', provider: '', accountName: '', status: '' })
  const dialog = reactive({ visible: false, form: {} })

  const load = async () => {
    loading.value = true
    try {
      const res = await getResourceList(query)
      if (res.code === 0) {
        list.value = res.data.list || []
        total.value = res.data.total || 0
      }
    } finally {
      loading.value = false
    }
  }

  const reset = () => {
    Object.assign(query, { page: 1, domain: '', accountSubject: '', provider: '', accountName: '', status: '' })
    load()
  }

  const openDialog = (row) => {
    dialog.form = row
      ? { ...row }
      : { name: '', type: 'domain', address: '', provider: 'cloudflare', accountName: '', accountSubject: '', status: 'running', monthlyCost: 0, currency: 'CNY', expireAt: '', autoRenew: true, remark: '' }
    dialog.visible = true
  }

  const submit = async () => {
    if (!dialog.form.address) return ElMessage.warning('请输入域名')
    dialog.form.type = 'domain'
    if (!dialog.form.name) dialog.form.name = dialog.form.address
    const api = dialog.form.ID ? updateResource : createResource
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
    const res = await deleteResource(row.ID)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      load()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const statusLabel = (v) => ({ running: '正常', stopped: '已停止', warning: '告警', expired: '已到期' }[v] || v)
  const statusType = (v) => ({ running: 'success', stopped: 'info', warning: 'warning', expired: 'danger' }[v] || 'info')
  const formatDate = (v) => (v ? new Date(v).toLocaleDateString('zh-CN') : '-')
  const isExpiring = (v) => {
    if (!v) return false
    const days = (new Date(v).getTime() - Date.now()) / 86400000
    return days >= 0 && days <= 30
  }

  onMounted(load)
</script>

<style scoped>
  .ops-page { padding: 16px; height: 100%; overflow: auto; background: #f6f8fb; }
  .ops-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
  .ops-title { font-size: 20px; font-weight: 600; margin: 0; color: #1f2d3d; }
  .ops-subtitle { font-size: 12px; color: #8a94a6; margin: 4px 0 0; }
  .filter-bar { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; }
  .pager { display: flex; justify-content: flex-end; margin-top: 12px; }
</style>
