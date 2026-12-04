import service from '@/utils/request'

export const getCostOverview = (month) => service({ url: '/ops/cost/overview', method: 'get', params: { month } })
export const getCostList = (data) => service({ url: '/ops/cost/list', method: 'post', data })
export const calculateCost = (month) => service({ url: '/ops/cost/calculate', method: 'post', data: { month } })
export const getDepartments = () => service({ url: '/ops/departments', method: 'get' })
export const createDepartment = (data) => service({ url: '/ops/departments', method: 'post', data })
export const updateDepartment = (data) => service({ url: '/ops/departments', method: 'put', data })
