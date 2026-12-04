<template>
  <div class="ops-page">
    <div class="ops-header">
      <div>
        <h2 class="ops-title">云服务器</h2>
        <p class="ops-subtitle">多云云主机统一查询、维护与同步</p>
      </div>
      <div class="flex gap-2">
        <el-button @click="openAccounts">云账号管理</el-button>
        <el-button :loading="syncing" @click="handleSync">同步云资源</el-button>
        <el-button type="primary" @click="openDialog()">新增云服务器</el-button>
      </div>
    </div>

    <el-card shadow="never">
      <div class="filter-bar">
        <el-input v-model="query.hostname" placeholder="主机名" clearable style="width: 150px" @keyup.enter="load" />
        <el-input v-model="query.publicIp" placeholder="公网IP" clearable style="width: 140px" @keyup.enter="load" />
        <el-input v-model="query.privateIp" placeholder="私网IP" clearable style="width: 140px" @keyup.enter="load" />
        <el-input v-model="query.accountSubject" placeholder="账号主体" clearable style="width: 180px" @keyup.enter="load" />
        <el-select v-model="query.provider" placeholder="所属平台" clearable style="width: 130px">
          <el-option v-for="p in providers" :key="p.value" :label="p.label" :value="p.value" />
        </el-select>
        <el-input v-model="query.accountName" placeholder="平台账号" clearable style="width: 160px" @keyup.enter="load" />
        <el-input v-model="query.region" placeholder="区域" clearable style="width: 130px" @keyup.enter="load" />
        <el-select v-model="query.regionType" placeholder="区域类型" clearable style="width: 120px">
          <el-option label="国内" value="国内" />
          <el-option label="海外" value="海外" />
        </el-select>
        <el-select v-model="query.status" placeholder="状态" clearable style="width: 110px">
          <el-option label="运行中" value="running" />
          <el-option label="已停止" value="stopped" />
          <el-option label="告警" value="warning" />
          <el-option label="已到期" value="expired" />
        </el-select>
        <el-button type="primary" @click="load">查询</el-button>
        <el-button @click="reset">重置</el-button>
      </div>

      <el-table :data="list" v-loading="loading" size="small" class="mt-3">
        <el-table-column prop="name" label="资源名称" min-width="140" show-overflow-tooltip />
        <el-table-column prop="hostname" label="主机名" width="130" show-overflow-tooltip />
        <el-table-column prop="publicIp" label="公网IP" width="130" />
        <el-table-column prop="privateIp" label="私网IP" width="130" />
        <el-table-column prop="provider" label="所属平台" width="100" />
        <el-table-column prop="accountName" label="平台账号" width="150" show-overflow-tooltip />
        <el-table-column prop="accountSubject" label="账号主体" min-width="180" show-overflow-tooltip />
        <el-table-column prop="region" label="区域" width="120" />
        <el-table-column prop="regionType" label="区域类型" width="90" />
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="月成本" width="100" align="right">
          <template #default="{ row }">¥{{ Number(row.monthlyCost || 0).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="到期时间" width="115">
          <template #default="{ row }">{{ formatDate(row.expireAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="130" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除该云服务器？" @confirm="remove(row)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination v-model:current-page="query.page" v-model:page-size="query.pageSize" :total="total" :page-sizes="[10, 20, 50]" layout="total, sizes, prev, pager, next" @change="load" />
      </div>
    </el-card>

    <el-dialog v-model="dialog.visible" :title="dialog.form.ID ? '编辑云服务器' : '新增云服务器'" width="680px">
      <el-form :model="dialog.form" label-width="90px">
        <div class="grid grid-cols-2 gap-x-4">
          <el-form-item label="资源名称" required><el-input v-model="dialog.form.name" /></el-form-item>
          <el-form-item label="主机名"><el-input v-model="dialog.form.hostname" /></el-form-item>
          <el-form-item label="公网IP"><el-input v-model="dialog.form.publicIp" /></el-form-item>
          <el-form-item label="私网IP"><el-input v-model="dialog.form.privateIp" /></el-form-item>
          <el-form-item label="所属平台">
            <el-select v-model="dialog.form.provider" style="width: 100%">
              <el-option v-for="p in providers" :key="p.value" :label="p.label" :value="p.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="平台账号"><el-input v-model="dialog.form.accountName" /></el-form-item>
          <el-form-item label="账号主体"><el-input v-model="dialog.form.accountSubject" /></el-form-item>
          <el-form-item label="区域"><el-input v-model="dialog.form.region" /></el-form-item>
          <el-form-item label="区域类型">
            <el-select v-model="dialog.form.regionType" style="width: 100%">
              <el-option label="国内" value="国内" />
              <el-option label="海外" value="海外" />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="dialog.form.status" style="width: 100%">
              <el-option label="运行中" value="running" />
              <el-option label="已停止" value="stopped" />
              <el-option label="告警" value="warning" />
              <el-option label="已到期" value="expired" />
            </el-select>
          </el-form-item>
          <el-form-item label="事业部">
            <el-select v-model="dialog.form.departmentId" style="width: 100%" @change="onDeptChange">
              <el-option v-for="d in departments" :key="d.ID" :label="d.name" :value="d.ID" />
            </el-select>
          </el-form-item>
          <el-form-item label="月成本">
            <el-input-number v-model="dialog.form.monthlyCost" :min="0" :precision="2" style="width: 100%" />
          </el-form-item>
          <el-form-item label="到期时间">
            <el-date-picker v-model="dialog.form.expireAt" type="date" value-format="YYYY-MM-DDTHH:mm:ssZ" style="width: 100%" />
          </el-form-item>
          <el-form-item label="备注" class="col-span-2"><el-input v-model="dialog.form.remark" type="textarea" :rows="2" /></el-form-item>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="dialog.visible = false">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="accounts.visible" title="云账号管理" width="940px">
      <div class="flex justify-between items-center mb-2">
        <span class="text-xs text-gray-400">配置真实 AccessKey / API Token 后，同步将拉取真实云资源</span>
        <el-button type="primary" size="small" @click="openAccountForm()">新增账号</el-button>
      </div>
      <el-table :data="accounts.list" size="small" v-loading="accounts.loading">
        <el-table-column prop="provider" label="云厂商" width="100" />
        <el-table-column prop="name" label="账号名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="accountId" label="账号ID" width="130" show-overflow-tooltip />
        <el-table-column prop="accessKey" label="AccessKey" width="150" show-overflow-tooltip />
        <el-table-column prop="region" label="默认地域" width="120" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'connected' ? 'success' : row.status === 'error' ? 'danger' : 'info'" size="small">
              {{ row.status || 'unknown' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="启用" width="70">
          <template #default="{ row }"><el-switch v-model="row.enabled" disabled /></template>
        </el-table-column>
        <el-table-column label="操作" width="190" fixed="right">
          <template #default="{ row }">
            <el-button link type="success" @click="testAccountConn(row)">测试</el-button>
            <el-button link type="primary" @click="openAccountForm(row)">编辑</el-button>
            <el-popconfirm title="确认删除该云账号？" @confirm="removeAccount(row)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <el-dialog v-model="accounts.formVisible" :title="accounts.form.ID ? '编辑云账号' : '新增云账号'" width="620px" append-to-body>
      <el-form :model="accounts.form" label-width="95px">
        <div class="grid grid-cols-2 gap-x-4">
          <el-form-item label="云厂商" required>
            <el-select v-model="accounts.form.provider" style="width: 100%">
              <el-option v-for="p in providers" :key="p.value" :label="p.label" :value="p.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="账号名称" required><el-input v-model="accounts.form.name" /></el-form-item>
          <el-form-item label="账号ID"><el-input v-model="accounts.form.accountId" /></el-form-item>
          <el-form-item label="AccessKey"><el-input v-model="accounts.form.accessKey" /></el-form-item>
          <el-form-item label="SecretKey">
            <el-input v-model="accounts.form.secretKey" type="password" show-password :placeholder="accounts.form.ID ? '留空则保持原凭据' : '请输入 SecretKey / API Token'" />
          </el-form-item>
          <el-form-item label="默认地域"><el-input v-model="accounts.form.region" /></el-form-item>
          <el-form-item label="接口地址"><el-input v-model="accounts.form.endpoint" /></el-form-item>
          <el-form-item label="启用"><el-switch v-model="accounts.form.enabled" /></el-form-item>
          <el-form-item label="备注" class="col-span-2"><el-input v-model="accounts.form.description" type="textarea" :rows="2" /></el-form-item>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="accounts.formVisible = false">取消</el-button>
        <el-button type="primary" @click="submitAccount">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
  import { onMounted, reactive, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import {
    getResourceList, createResource, updateResource, deleteResource, syncResources,
    getAccounts, createAccount, updateAccount, deleteAccount, testAccount
  } from '@/api/ops/resource'
  import { getDepartments } from '@/api/ops/cost'

  defineOptions({ name: 'OpsCloudServer' })

  const providers = [
    { label: '阿里云', value: 'aliyun' },
    { label: 'AWS', value: 'aws' },
    { label: 'Cloudflare', value: 'cloudflare' },
    { label: '腾讯云', value: 'tencent' },
    { label: '华为云', value: 'huawei' }
  ]
  const departments = ref([])
  const list = ref([])
  const total = ref(0)
  const loading = ref(false)
  const syncing = ref(false)
  const query = reactive({
    page: 1, pageSize: 10, type: 'ecs', hostname: '', publicIp: '', privateIp: '',
    accountSubject: '', provider: '', accountName: '', region: '', regionType: '', status: ''
  })
  const dialog = reactive({ visible: false, form: {} })
  const accounts = reactive({ visible: false, loading: false, list: [], formVisible: false, form: {} })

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
    Object.assign(query, {
      page: 1, hostname: '', publicIp: '', privateIp: '', accountSubject: '', provider: '',
      accountName: '', region: '', regionType: '', status: ''
    })
    load()
  }

  const openDialog = (row) => {
    dialog.form = row
      ? { ...row }
      : { name: '', type: 'ecs', hostname: '', publicIp: '', privateIp: '', provider: 'aliyun', accountName: '', accountSubject: '', region: '', regionType: '国内', status: 'running', departmentId: undefined, department: '', monthlyCost: 0, currency: 'CNY', expireAt: '', remark: '' }
    dialog.visible = true
  }

  const onDeptChange = (id) => {
    const dept = departments.value.find((d) => d.ID === id)
    dialog.form.department = dept ? dept.name : ''
  }

  const submit = async () => {
    if (!dialog.form.name) return ElMessage.warning('请输入资源名称')
    dialog.form.type = 'ecs'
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

  const handleSync = async () => {
    syncing.value = true
    try {
      const res = await syncResources('')
      if (res.code === 0) {
        ElMessage.success(`同步完成：${res.data.synced || 0} 个账号，新增 ${res.data.created || 0} 个资源`)
        load()
      } else {
        ElMessage.error(res.msg)
      }
    } finally {
      syncing.value = false
    }
  }

  const loadAccounts = async () => {
    accounts.loading = true
    try {
      const res = await getAccounts()
      if (res.code === 0) accounts.list = res.data || []
    } finally {
      accounts.loading = false
    }
  }

  const openAccounts = () => {
    accounts.visible = true
    loadAccounts()
  }

  const openAccountForm = (row) => {
    accounts.form = row
      ? { ...row, secretKey: '' }
      : { provider: 'aliyun', name: '', accountId: '', accessKey: '', secretKey: '', region: '', endpoint: '', enabled: true, description: '' }
    accounts.formVisible = true
  }

  const submitAccount = async () => {
    if (!accounts.form.name) return ElMessage.warning('请输入账号名称')
    const api = accounts.form.ID ? updateAccount : createAccount
    const res = await api(accounts.form)
    if (res.code === 0) {
      ElMessage.success('保存成功')
      accounts.formVisible = false
      loadAccounts()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const removeAccount = async (row) => {
    const res = await deleteAccount(row.ID)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      loadAccounts()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const testAccountConn = async (row) => {
    const res = await testAccount(row.ID)
    if (res.code === 0) {
      ElMessage.success(res.msg || '连接正常')
      loadAccounts()
    } else {
      ElMessage.error(res.msg)
    }
  }

  const statusLabel = (v) => ({ running: '运行中', stopped: '已停止', warning: '告警', expired: '已到期' }[v] || v)
  const statusType = (v) => ({ running: 'success', stopped: 'info', warning: 'warning', expired: 'danger' }[v] || 'info')
  const formatDate = (v) => (v ? new Date(v).toLocaleDateString('zh-CN') : '-')

  onMounted(async () => {
    const res = await getDepartments()
    if (res.code === 0) departments.value = res.data || []
    load()
  })
</script>

<style scoped>
  .ops-page { padding: 16px; height: 100%; overflow: auto; background: #f6f8fb; }
  .ops-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
  .ops-title { font-size: 20px; font-weight: 600; margin: 0; color: #1f2d3d; }
  .ops-subtitle { font-size: 12px; color: #8a94a6; margin: 4px 0 0; }
  .filter-bar { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; }
  .pager { display: flex; justify-content: flex-end; margin-top: 12px; }
</style>
