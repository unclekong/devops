<template>
  <div class="ops-page">
    <div class="ops-header">
      <div>
        <h2 class="ops-title">工具箱</h2>
        <p class="ops-subtitle">CDN 刷新、日志分析、请求诊断、性能测试与故障排除</p>
      </div>
    </div>

    <el-tabs v-model="activeTab" class="ops-tabs">
      <!-- CDN 刷新 -->
      <el-tab-pane label="CDN 刷新" name="cdn">
        <el-card shadow="never">
          <el-form :model="cdnForm" label-width="100px" style="max-width: 720px">
            <el-form-item label="云厂商">
              <el-select v-model="cdnForm.provider" style="width: 220px">
                <el-option label="Cloudflare" value="cloudflare" />
                <el-option label="阿里云" value="aliyun" />
                <el-option label="AWS" value="aws" />
              </el-select>
            </el-form-item>
            <el-form-item label="域名"><el-input v-model="cdnForm.zone" placeholder="example.com" /></el-form-item>
            <el-form-item label="全站刷新"><el-switch v-model="cdnForm.everything" /></el-form-item>
            <el-form-item v-if="!cdnForm.everything" label="URL 列表">
              <el-input v-model="cdnURLs" type="textarea" :rows="4" placeholder="每行一个 URL" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="cdnLoading" @click="handlePurge">提交刷新</el-button>
            </el-form-item>
          </el-form>
          <el-alert v-if="cdnResult" :title="cdnResult" :type="cdnMmock ? 'warning' : 'success'" :closable="false" show-icon />
        </el-card>
      </el-tab-pane>

      <!-- 日志分析 -->
      <el-tab-pane label="日志分析" name="log">
        <el-card shadow="never">
          <el-input v-model="logContent" type="textarea" :rows="8" placeholder="粘贴日志内容，支持多行（自动识别 ERROR/WARN/INFO/DEBUG）" />
          <div class="mt-3">
            <el-button type="primary" :loading="logLoading" @click="handleAnalyzeLog">开始分析</el-button>
          </div>
          <div v-if="logResult" class="mt-4">
            <div class="flex gap-3 flex-wrap">
              <el-tag type="danger">ERROR {{ logResult.levels?.ERROR || 0 }}</el-tag>
              <el-tag type="warning">WARN {{ logResult.levels?.WARN || 0 }}</el-tag>
              <el-tag type="info">INFO {{ logResult.levels?.INFO || 0 }}</el-tag>
              <el-tag>DEBUG {{ logResult.levels?.DEBUG || 0 }}</el-tag>
              <el-tag type="success">共 {{ logResult.totalLines || 0 }} 行</el-tag>
            </div>
            <el-table :data="logResult.topErrors || []" size="small" class="mt-3">
              <el-table-column prop="count" label="次数" width="80" />
              <el-table-column prop="message" label="错误模式" min-width="400" show-overflow-tooltip />
            </el-table>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- 请求诊断 -->
      <el-tab-pane label="请求诊断" name="request">
        <el-card shadow="never">
          <el-form :model="requestForm" label-width="90px">
            <el-form-item label="请求方法" style="width: 300px">
              <el-select v-model="requestForm.method" style="width: 100%">
                <el-option v-for="m in ['GET', 'POST', 'PUT', 'DELETE', 'HEAD']" :key="m" :label="m" :value="m" />
              </el-select>
            </el-form-item>
            <el-form-item label="URL"><el-input v-model="requestForm.url" placeholder="https://example.com/health" /></el-form-item>
            <el-form-item label="请求头">
              <el-input v-model="requestHeaders" type="textarea" :rows="3" placeholder='JSON 格式，如 {"X-Trace": "1"}' />
            </el-form-item>
            <el-form-item label="请求体"><el-input v-model="requestForm.body" type="textarea" :rows="3" /></el-form-item>
            <el-form-item><el-button type="primary" :loading="requestLoading" @click="handleDiagnose">发起诊断</el-button></el-form-item>
          </el-form>
          <div v-if="requestResult">
            <el-descriptions :column="4" border size="small">
              <el-descriptions-item label="状态">{{ requestResult.status || requestResult.error || '-' }}</el-descriptions-item>
              <el-descriptions-item label="DNS">{{ requestResult.timings?.dnsMs ?? '-' }} ms</el-descriptions-item>
              <el-descriptions-item label="连接">{{ requestResult.timings?.connectMs ?? '-' }} ms</el-descriptions-item>
              <el-descriptions-item label="TTFB">{{ requestResult.timings?.ttfbMs ?? '-' }} ms</el-descriptions-item>
              <el-descriptions-item label="TLS">{{ requestResult.timings?.tlsMs ?? '-' }} ms</el-descriptions-item>
              <el-descriptions-item label="总耗时">{{ requestResult.timings?.totalMs ?? '-' }} ms</el-descriptions-item>
              <el-descriptions-item label="协议">{{ requestResult.protocol || '-' }}</el-descriptions-item>
              <el-descriptions-item label="内容类型">{{ requestResult.contentType || '-' }}</el-descriptions-item>
            </el-descriptions>
            <pre class="code-block">{{ requestResult.bodySnippet || '' }}</pre>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- 解析/端口 -->
      <el-tab-pane label="DNS / 端口" name="network">
        <div class="grid grid-cols-1 xl:grid-cols-2 gap-4">
          <el-card shadow="never">
            <template #header><span class="card-title">DNS 解析</span></template>
            <div class="flex gap-2">
              <el-input v-model="dnsDomain" placeholder="example.com" />
              <el-button type="primary" :loading="dnsLoading" @click="handleDNS">解析</el-button>
            </div>
            <el-table :data="dnsResult?.records || []" size="small" class="mt-3">
              <el-table-column prop="type" label="类型" width="100" />
              <el-table-column prop="value" label="记录值" min-width="260" show-overflow-tooltip />
            </el-table>
            <el-alert v-if="dnsResult && dnsResult.ok === false" :title="dnsResult.error" type="error" :closable="false" class="mt-2" />
          </el-card>
          <el-card shadow="never">
            <template #header><span class="card-title">端口检测</span></template>
            <div class="flex gap-2">
              <el-input v-model="portForm.host" placeholder="主机/IP" />
              <el-input-number v-model="portForm.port" :min="1" :max="65535" controls-position="right" style="width: 140px" />
              <el-button type="primary" :loading="portLoading" @click="handlePort">检测</el-button>
            </div>
            <el-alert
              v-if="portResult"
              :title="portResult.ok ? `端口开放，耗时 ${portResult.costMs} ms` : `端口不可达：${portResult.error}`"
              :type="portResult.ok ? 'success' : 'error'"
              :closable="false"
              show-icon
              class="mt-3"
            />
          </el-card>
        </div>
      </el-tab-pane>

      <!-- 性能测试 -->
      <el-tab-pane label="性能测试" name="benchmark">
        <el-card shadow="never">
          <el-form :model="benchForm" label-width="90px" style="max-width: 760px">
            <el-form-item label="目标 URL"><el-input v-model="benchForm.url" placeholder="https://example.com" /></el-form-item>
            <el-form-item label="并发数"><el-input-number v-model="benchForm.concurrency" :min="1" :max="50" /></el-form-item>
            <el-form-item label="请求总数"><el-input-number v-model="benchForm.requests" :min="1" :max="1000" :step="50" /></el-form-item>
            <el-form-item><el-button type="primary" :loading="benchLoading" @click="handleBenchmark">开始压测</el-button></el-form-item>
          </el-form>
          <div v-if="benchResult" class="grid grid-cols-2 lg:grid-cols-5 gap-3">
            <div class="metric-box"><div class="metric-name">RPS</div><div class="metric-num">{{ benchResult.rps }}</div></div>
            <div class="metric-box"><div class="metric-name">成功</div><div class="metric-num">{{ benchResult.success }}</div></div>
            <div class="metric-box"><div class="metric-name">错误</div><div class="metric-num text-red-500">{{ benchResult.errors }}</div></div>
            <div class="metric-box"><div class="metric-name">P50</div><div class="metric-num">{{ benchResult.latency?.p50 }}ms</div></div>
            <div class="metric-box"><div class="metric-name">P99</div><div class="metric-num">{{ benchResult.latency?.p99 }}ms</div></div>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- 故障排除 -->
      <el-tab-pane label="故障排除" name="troubleshoot">
        <el-card shadow="never">
          <div class="flex gap-2">
            <el-input v-model="troubleshootURL" placeholder="https://example.com" />
            <el-button type="primary" :loading="troubleshootLoading" @click="handleTroubleshoot">开始诊断</el-button>
          </div>
          <div v-if="troubleshootResult" class="mt-4">
            <el-timeline>
              <el-timeline-item
                v-for="(step, idx) in troubleshootResult.steps || []"
                :key="idx"
                :type="step.ok ? 'success' : 'danger'"
                :timestamp="step.step"
              >
                {{ step.ok ? '正常' : '异常' }}
              </el-timeline-item>
            </el-timeline>
            <el-alert
              v-for="(s, i) in troubleshootResult.suggestions || []"
              :key="i"
              :title="s"
              type="warning"
              :closable="false"
              show-icon
              class="mb-2"
            />
          </div>
        </el-card>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
  import { reactive, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import {
    purgeCache, analyzeLog, diagnoseRequest, lookupDNS, checkPort, runBenchmark, troubleshoot
  } from '@/api/ops/toolbox'

  defineOptions({ name: 'OpsToolbox' })

  const activeTab = ref('cdn')

  // CDN
  const cdnForm = reactive({ provider: 'cloudflare', zone: 'example.com', everything: true })
  const cdnURLs = ref('')
  const cdnLoading = ref(false)
  const cdnResult = ref('')
  const cdnMmock = ref(false)

  const handlePurge = async () => {
    cdnLoading.value = true
    try {
      const urls = cdnURLs.value.split('\n').map((i) => i.trim()).filter(Boolean)
      const res = await purgeCache({ ...cdnForm, urls })
      if (res.code === 0) {
        cdnResult.value = res.data.message
        cdnMmock.value = res.data.mock
      } else {
        ElMessage.error(res.msg)
      }
    } finally {
      cdnLoading.value = false
    }
  }

  // 日志
  const logContent = ref('')
  const logLoading = ref(false)
  const logResult = ref(null)

  const handleAnalyzeLog = async () => {
    if (!logContent.value.trim()) return ElMessage.warning('请粘贴日志内容')
    logLoading.value = true
    try {
      const res = await analyzeLog(logContent.value)
      if (res.code === 0) logResult.value = res.data
      else ElMessage.error(res.msg)
    } finally {
      logLoading.value = false
    }
  }

  // 请求诊断
  const requestForm = reactive({ method: 'GET', url: 'https://example.com', body: '' })
  const requestHeaders = ref('')
  const requestLoading = ref(false)
  const requestResult = ref(null)

  const handleDiagnose = async () => {
    requestLoading.value = true
    try {
      let headers = {}
      if (requestHeaders.value.trim()) {
        try {
          headers = JSON.parse(requestHeaders.value)
        } catch (e) {
          return ElMessage.error('请求头不是合法的 JSON')
        }
      }
      const res = await diagnoseRequest({ ...requestForm, headers })
      if (res.code === 0) requestResult.value = res.data
      else ElMessage.error(res.msg)
    } finally {
      requestLoading.value = false
    }
  }

  // DNS / 端口
  const dnsDomain = ref('example.com')
  const dnsLoading = ref(false)
  const dnsResult = ref(null)
  const portForm = reactive({ host: '127.0.0.1', port: 3306 })
  const portLoading = ref(false)
  const portResult = ref(null)

  const handleDNS = async () => {
    dnsLoading.value = true
    try {
      const res = await lookupDNS(dnsDomain.value)
      if (res.code === 0) dnsResult.value = res.data
      else ElMessage.error(res.msg)
    } finally {
      dnsLoading.value = false
    }
  }

  const handlePort = async () => {
    portLoading.value = true
    try {
      const res = await checkPort(portForm)
      if (res.code === 0) portResult.value = res.data
      else ElMessage.error(res.msg)
    } finally {
      portLoading.value = false
    }
  }

  // 压测
  const benchForm = reactive({ url: 'https://example.com', concurrency: 10, requests: 100 })
  const benchLoading = ref(false)
  const benchResult = ref(null)

  const handleBenchmark = async () => {
    benchLoading.value = true
    try {
      const res = await runBenchmark(benchForm)
      if (res.code === 0) benchResult.value = res.data
      else ElMessage.error(res.msg)
    } finally {
      benchLoading.value = false
    }
  }

  // 故障排除
  const troubleshootURL = ref('https://example.com')
  const troubleshootLoading = ref(false)
  const troubleshootResult = ref(null)

  const handleTroubleshoot = async () => {
    troubleshootLoading.value = true
    try {
      const res = await troubleshoot(troubleshootURL.value)
      if (res.code === 0) troubleshootResult.value = res.data
      else ElMessage.error(res.msg)
    } finally {
      troubleshootLoading.value = false
    }
  }
</script>

<style scoped>
  .ops-page { padding: 16px; height: 100%; overflow: auto; background: #f6f8fb; }
  .ops-header { margin-bottom: 12px; }
  .ops-title { font-size: 20px; font-weight: 600; margin: 0; color: #1f2d3d; }
  .ops-subtitle { font-size: 12px; color: #8a94a6; margin: 4px 0 0; }
  .card-title { font-weight: 600; font-size: 14px; color: #1f2d3d; }
  .code-block { background: #0f172a; color: #d1e0ff; padding: 12px; border-radius: 8px; font-size: 12px; max-height: 260px; overflow: auto; white-space: pre-wrap; }
  .metric-box { background: #f7f9fc; border: 1px solid #eef1f6; border-radius: 8px; padding: 14px; }
  .metric-name { font-size: 12px; color: #8a94a6; }
  .metric-num { font-size: 20px; font-weight: 600; color: #1f2d3d; margin-top: 4px; }
</style>
