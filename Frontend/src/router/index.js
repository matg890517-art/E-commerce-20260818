import Vue from 'vue'
import Router from 'vue-router'
import Home from '../components/Home.vue'
import Auth from '../components/Auth.vue'

Vue.use(Router)

const router = new Router({
  routes: [
    {
      path: '/',
      name: 'Home',
      component: Home
    },
    {
      path: '/auth',
      name: 'Auth',
      component: Auth
    }
  ]
})

export default router
