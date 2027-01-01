import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { session, signedIn } from './auth/session'
import ChangePasswordView from './views/auth/ChangePasswordView.vue'
import LoginView from './views/auth/LoginView.vue'
import MfaRecoveryView from './views/auth/MfaRecoveryView.vue'
import MfaSetupView from './views/auth/MfaSetupView.vue'
import MfaVerifyView from './views/auth/MfaVerifyView.vue'
import RecoveryCodesView from './views/auth/RecoveryCodesView.vue'

declare module 'vue-router' {
  interface RouteMeta {
    public?: boolean
    /** Who sees the screen: administrators, or administrators and unit heads. */
    access?: 'admin' | 'services'
  }
}

const routes: RouteRecordRaw[] = [
  { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
  { path: '/change-password', name: 'change-password', component: ChangePasswordView, meta: { public: true } },
  { path: '/mfa/setup', name: 'mfa-setup', component: MfaSetupView, meta: { public: true } },
  { path: '/mfa/codes', name: 'mfa-codes', component: RecoveryCodesView, meta: { public: true } },
  { path: '/mfa/verify', name: 'mfa-verify', component: MfaVerifyView, meta: { public: true } },
  { path: '/mfa/recovery', name: 'mfa-recovery', component: MfaRecoveryView, meta: { public: true } },
  { path: '/', name: 'home', redirect: '/requests' },
  { path: '/catalog', name: 'catalog', component: () => import('./views/CatalogView.vue') },
  { path: '/requests', name: 'requests', component: () => import('./views/MyRequestsView.vue') },
  { path: '/requests/new/:typeId', name: 'request-new', component: () => import('./views/RequestFormView.vue'), props: true },
  { path: '/requests/:id', name: 'request', component: () => import('./views/RequestDetailView.vue'), props: true },
  { path: '/requests/:id/edit', name: 'request-edit', component: () => import('./views/RequestFormView.vue'), props: true },
  { path: '/approvals', name: 'approvals', component: () => import('./views/ApprovalsView.vue') },
  { path: '/delegations', name: 'delegations', component: () => import('./views/DelegationsView.vue') },
  { path: '/queue', name: 'queue', component: () => import('./views/QueueView.vue') },
  { path: '/reports', name: 'reports', component: () => import('./views/ReportView.vue'), meta: { access: 'services' } },
  { path: '/admin/services', component: () => import('./views/admin/ServiceTypesView.vue'), meta: { access: 'services' } },
  { path: '/admin/services/:id/form', component: () => import('./views/admin/FormBuilderView.vue'), props: true, meta: { access: 'services' } },
  { path: '/admin/services/:id/workflow', component: () => import('./views/admin/WorkflowView.vue'), props: true, meta: { access: 'services' } },
  { path: '/admin/org', component: () => import('./views/admin/OrgView.vue'), meta: { access: 'admin' } },
  { path: '/admin/blocked', component: () => import('./views/admin/BlockedView.vue'), meta: { access: 'admin' } },
  { path: '/:rest(.*)*', redirect: '/' },
]

export const router = createRouter({ history: createWebHistory(), routes })

router.beforeEach((to) => {
  if (!to.meta.public) return signedIn.value ? true : { name: 'login', query: { next: to.fullPath } }
  if (signedIn.value && to.name === 'login') return { name: 'home' }
  // MFA screens only make sense mid sign-in; a reload drops that state.
  const needsChallenge = ['mfa-setup', 'mfa-verify', 'mfa-recovery'].includes(String(to.name))
  if (needsChallenge && !session.challengeToken) return { name: 'login' }
  if (to.name === 'mfa-codes' && !session.recoveryCodes.length) return { name: 'login' }
  return true
})
