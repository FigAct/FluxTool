import { createRouter, createWebHistory } from 'vue-router';
import Home from '@/views/home/Home.vue';
import Profile from '@/views/profile/Profile.vue';
import Settings from '@/views/setting/Settings.vue';
import Hollow from '@/views/hollow/hollow.vue';
import HashTool from '@/views/tools/HashTool.vue';

const routes = [
  {
    path: '/',
    redirect: '/home'
  },
  {
    path: '/home',
    name: 'Home',
    component: Home
  },
  {
    path: '/profile',
    name: 'Profile',
    component: Profile
  },
  {
    path: '/settings',
    name: 'Settings',
    component: Settings
  },
  {
    path: '/hollow',
    name: 'Hollow',
    component: Hollow
  },
  {
    path: '/tool/hash',
    name: 'HashTool',
    component: HashTool
  }
];

const router = createRouter({
  history: createWebHistory(),
  routes
});

export default router;
