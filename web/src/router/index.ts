import { createRouter, createWebHistory } from 'vue-router'
import Dashboard from '../views/Dashboard.vue'
import Containers from '../views/Containers.vue'
import Logs from '../views/Logs.vue'
import Images from '../views/Images.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'dashboard', component: Dashboard },
    { path: '/containers', name: 'containers', component: Containers },
    {
      path: '/containers/:id',
      name: 'ContainerDetail',
      component: () => import('../views/ContainerDetail.vue')
    },
    { path: '/logs', name: 'logs', component: Logs },
    { path: '/images', name: 'images', component: Images },
    {
      path: '/alerts',
      name: 'Alerts',
      component: () => import('../views/Alerts.vue')
    }
  ]
})

export default router