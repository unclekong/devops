import service from '@/utils/request'

export const getMonitorOverview = () => service({ url: '/ops/monitor/overview', method: 'get' })
export const getMonitorSeries = (metric, minutes = 60) =>
  service({ url: '/ops/monitor/series', method: 'get', params: { metric, minutes } })
export const getTargets = (data) => service({ url: '/ops/monitor/target/list', method: 'post', data })
export const createTarget = (data) => service({ url: '/ops/monitor/target/create', method: 'post', data })
export const updateTarget = (data) => service({ url: '/ops/monitor/target/update', method: 'put', data })
export const deleteTarget = (id) => service({ url: '/ops/monitor/target/delete', method: 'delete', params: { id } })
export const checkTarget = (id) => service({ url: '/ops/monitor/target/check', method: 'post', params: { id } })
export const checkAllTargets = () => service({ url: '/ops/monitor/checkAll', method: 'post' })
export const getAlerts = (status) => service({ url: '/ops/monitor/alerts', method: 'get', params: { status } })
export const ackAlert = (id) => service({ url: '/ops/monitor/alert/ack', method: 'post', params: { id } })
