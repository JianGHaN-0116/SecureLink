import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/auth/LoginView.vue'),
      meta: { guest: true },
    },
    {
      path: '/register',
      name: 'Register',
      component: () => import('@/views/auth/RegisterView.vue'),
      meta: { guest: true },
    },
    {
      path: '/',
      component: () => import('@/views/chat/ChatLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          name: 'Chat',
          component: () => import('@/views/chat/ChatView.vue'),
        },
        {
          path: 'chat/:type/:id',
          name: 'ChatDetail',
          component: () => import('@/views/chat/ChatDetailView.vue'),
        },
        {
          path: 'friends',
          name: 'Friends',
          component: () => import('@/views/friends/FriendsView.vue'),
        },
        {
          path: 'groups',
          name: 'Groups',
          component: () => import('@/views/groups/GroupsView.vue'),
        },
        {
          path: 'files',
          name: 'Files',
          component: () => import('@/views/files/FilesView.vue'),
        },
        {
          path: 'settings',
          name: 'Settings',
          component: () => import('@/views/settings/SettingsView.vue'),
        },
        {
          path: 'verify',
          name: 'Verify',
          component: () => import('@/views/verify/VerifyView.vue'),
        },
        {
          path: 'audit',
          name: 'Audit',
          meta: { requiresAdmin: true },
          component: () => import('@/views/audit/AuditView.vue'),
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
})

router.beforeEach((to, _from, next) => {
  const authStore = useAuthStore()
  authStore.restoreSession()

  // Check requiresAuth on any matched route
  const requiresAuth = to.matched.some(r => r.meta.requiresAuth)
  const isGuest = to.meta.guest
  const requiresAdmin = to.matched.some(r => r.meta.requiresAdmin)

  if (requiresAuth && !authStore.isAuthenticated) {
    next('/login')
  } else if (isGuest && authStore.isAuthenticated) {
    next('/')
  } else if (requiresAdmin && authStore.user?.role !== 'admin') {
    next('/')
  } else {
    next()
  }
})

export default router
