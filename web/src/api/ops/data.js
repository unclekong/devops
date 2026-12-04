import service from '@/utils/request'

export const getDatasets = () => service({ url: '/ops/data/datasets', method: 'get' })
export const getExportTasks = () => service({ url: '/ops/data/tasks', method: 'get' })

export const exportData = (params) => {
  return service({
    url: '/ops/data/export',
    method: 'get',
    params,
    responseType: 'blob'
  })
}
