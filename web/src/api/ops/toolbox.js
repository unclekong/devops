import service from '@/utils/request'

export const purgeCache = (data) => service({ url: '/ops/tools/cdn/purge', method: 'post', data })
export const analyzeLog = (content) => service({ url: '/ops/tools/log/analyze', method: 'post', data: { content } })
export const diagnoseRequest = (data) => service({ url: '/ops/tools/diagnose/request', method: 'post', data })
export const lookupDNS = (domain) => service({ url: '/ops/tools/diagnose/dns', method: 'post', data: { domain } })
export const checkPort = (data) => service({ url: '/ops/tools/diagnose/port', method: 'post', data })
export const runBenchmark = (data) => service({ url: '/ops/tools/benchmark', method: 'post', data })
export const troubleshoot = (url) => service({ url: '/ops/tools/troubleshoot', method: 'post', data: { url } })
