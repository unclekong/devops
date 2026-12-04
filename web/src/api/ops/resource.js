import service from '@/utils/request'

export const getResourceList = (data) => service({ url: '/ops/resource/list', method: 'post', data })
export const getResourceDetail = (id) => service({ url: '/ops/resource/detail', method: 'get', params: { id } })
export const getResourceSummary = () => service({ url: '/ops/resource/summary', method: 'get' })
export const createResource = (data) => service({ url: '/ops/resource/create', method: 'post', data })
export const updateResource = (data) => service({ url: '/ops/resource/update', method: 'put', data })
export const deleteResource = (id) => service({ url: '/ops/resource/delete', method: 'delete', params: { id } })
export const syncResources = (provider) => service({ url: '/ops/resource/sync', method: 'post', data: { provider } })

export const getAccounts = () => service({ url: '/ops/resource/accounts', method: 'get' })
export const createAccount = (data) => service({ url: '/ops/resource/account/create', method: 'post', data })
export const updateAccount = (data) => service({ url: '/ops/resource/account/update', method: 'put', data })
export const deleteAccount = (id) => service({ url: '/ops/resource/account/delete', method: 'delete', params: { id } })
export const testAccount = (id) => service({ url: '/ops/resource/account/test', method: 'post', params: { id } })

export const getDNSList = (data) => service({ url: '/ops/dns/list', method: 'post', data })
export const createDNS = (data) => service({ url: '/ops/dns/create', method: 'post', data })
export const updateDNS = (data) => service({ url: '/ops/dns/update', method: 'put', data })
export const deleteDNS = (id) => service({ url: '/ops/dns/delete', method: 'delete', params: { id } })
export const getDNSZones = () => service({ url: '/ops/dns/zones', method: 'get' })
export const syncDNS = (resourceId) => service({ url: '/ops/dns/sync', method: 'post', data: { resourceId } })
export const traceDNS = (domain) => service({ url: '/ops/dns/trace', method: 'post', data: { domain } })
