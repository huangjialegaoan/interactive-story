import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      redirect: '/play',
    },
    {
      path: '/admin',
      children: [
        {
          path: '',
          redirect: '/admin/stories',
        },
        {
          path: 'login',
          component: () => import('@/views/admin/Login.vue'),
        },
        {
          path: 'stories',
          component: () => import('@/views/admin/StoryList.vue'),
          meta: { requiresAuth: true, requiresAdmin: true },
        },
        {
          path: 'stories/:id/edit',
          component: () => import('@/views/admin/StoryEdit.vue'),
          meta: { requiresAuth: true, requiresAdmin: true },
        },
      ],
    },
    {
      path: '/play',
      children: [
        {
          path: '',
          component: () => import('@/views/reader/Library.vue'),
        },
        {
          path: ':storyId',
          component: () => import('@/views/reader/Play.vue'),
        },
        {
          path: ':storyId/comic/:sessionId',
          component: () => import('@/views/reader/ComicView.vue'),
        },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  if (!to.meta.requiresAuth) return true

  const token = localStorage.getItem('auth_token')
  if (!token) {
    return { path: '/admin/login', query: { redirect: to.fullPath } }
  }

  // For admin routes, verify role
  if (to.meta.requiresAdmin) {
    const { useAuthStore } = await import('@/stores/auth')
    const auth = useAuthStore()
    if (!auth.user) {
      await auth.fetchMe()
    }
    if (!auth.isAdmin) {
      return { path: '/admin/login' }
    }
  }

  return true
})

export default router
