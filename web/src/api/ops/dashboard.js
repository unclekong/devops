import service from '@/utils/request'

export const getDashboardOverview = () => {
  return service({ url: '/ops/dashboard/overview', method: 'get' })
}
