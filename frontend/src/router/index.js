import { createRouter, createWebHistory } from 'vue-router'

import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/features/auth/views/LoginView.vue'),
    meta: { public: true },
  },
  {
    path: '/student/profile',
    name: 'student-profile',
    component: () => import('@/features/studentprofile/views/StudentProfileView.vue'),
    meta: { accountType: 'Student' },
  },
  {
    path: '/student/search',
    name: 'student-search',
    component: () => import('@/features/search/views/JobSearchView.vue'),
    meta: { accountType: 'Student' },
  },
  {
    path: '/student/jobs/:jobId',
    name: 'student-job-detail',
    component: () => import('@/features/search/views/JobDetailView.vue'),
    meta: { accountType: 'Student' },
    props: true,
  },
  {
    path: '/student/applications',
    name: 'student-applications',
    component: () => import('@/features/application/views/MyApplicationsView.vue'),
    meta: { accountType: 'Student' },
  },
  {
    path: '/student/notifications',
    name: 'student-notifications',
    component: () => import('@/features/notification/views/NotificationListView.vue'),
    meta: { accountType: 'Student' },
  },
  {
    path: '/company/profile',
    name: 'company-profile',
    component: () => import('@/features/companyjob/views/CompanyProfileView.vue'),
    meta: { accountType: 'Company' },
  },
  {
    path: '/company/jobs',
    name: 'company-jobs',
    component: () => import('@/features/companyjob/views/CompanyJobListView.vue'),
    meta: { accountType: 'Company' },
  },
  {
    path: '/company/jobs/new',
    name: 'company-job-new',
    component: () => import('@/features/companyjob/views/CompanyJobFormView.vue'),
    meta: { accountType: 'Company' },
  },
  {
    path: '/company/jobs/:jobId/edit',
    name: 'company-job-edit',
    component: () => import('@/features/companyjob/views/CompanyJobFormView.vue'),
    meta: { accountType: 'Company' },
    props: true,
  },
  {
    path: '/company/jobs/:jobId/applicants',
    name: 'company-applicants',
    component: () => import('@/features/application/views/ApplicantsView.vue'),
    meta: { accountType: 'Company' },
    props: true,
  },
  {
    path: '/',
    redirect: () => {
      const authStore = useAuthStore()
      if (!authStore.isAuthenticated) return { name: 'login' }
      return authStore.accountType === 'Company'
        ? { name: 'company-jobs' }
        : { name: 'student-search' }
    },
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

router.beforeEach((to) => {
  const authStore = useAuthStore()

  if (to.meta.public) {
    return true
  }

  if (!authStore.isAuthenticated) {
    return { name: 'login' }
  }

  if (to.meta.accountType && to.meta.accountType !== authStore.accountType) {
    return authStore.accountType === 'Company'
      ? { name: 'company-jobs' }
      : { name: 'student-search' }
  }

  return true
})

export default router
