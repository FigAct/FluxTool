<script lang="ts" setup>
import { ref } from 'vue';
import HelloWorld from './components/HelloWorld.vue';

const mousePosition = ref({ x: 0, y: 0 });

const handleMouseMove = (e: MouseEvent) => {
  mousePosition.value = {
    x: (e.clientX / window.innerWidth - 0.5) * 20,
    y: (e.clientY / window.innerHeight - 0.5) * 20
  };
};
</script>

<template>
  <div class="gradient-bg" @mousemove="handleMouseMove">
    <div class="card" :style="{
      transform: `perspective(1000px) rotateX(${-mousePosition.y}deg) rotateY(${mousePosition.x}deg)`
    }">
      <div class="card-header">
        <img 
          src="@/assets/images/logo-universal.png" 
          alt="Logo" 
          class="logo-animated"
        />
      </div>
      <div class="card-body">
        <HelloWorld />
      </div>
    </div>
  </div>
</template>

<style>
.gradient-bg {
  width: 100vw;
  height: 100vh;
  background: linear-gradient(-45deg, #ee7752, #e73c7e, #23a6d5, #23d5ab);
  background-size: 400% 400%;
  animation: gradient 15s ease infinite;
  display: flex;
  align-items: center;
  justify-content: center;
  perspective: 1000px;
}

@keyframes gradient {
  0% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
  100% { background-position: 0% 50%; }
}

.card {
  background: rgba(255, 255, 255, 0.95);
  border-radius: 20px;
  padding: 3rem;
  box-shadow: 
    0 25px 50px -12px rgba(0, 0, 0, 0.25),
    0 0 0 1px rgba(255, 255, 255, 0.1) inset;
  max-width: 480px;
  width: 90%;
  transition: transform 0.1s ease-out;
  transform-style: preserve-3d;
}

.card-header {
  text-align: center;
  margin-bottom: 2rem;
}

.logo-animated {
  width: 100px;
  height: 100px;
  object-fit: contain;
  animation: bounce 2s infinite;
}

@keyframes bounce {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-20px); }
}

.card-body {
  color: #1f2937;
  font-family: system-ui, -apple-system, sans-serif;
}
</style>
