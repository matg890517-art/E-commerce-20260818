<template>
  <section class="section">
    <div class="container">
      <router-view />
    </div>
  </section>
</template>

<script>
import firebase from './helpers/firebase'

export default {
  name: 'App',

  created () {
    firebase.auth().onAuthStateChanged(user => {
      if (user && this.$route.path === '/auth') {
        this.$router.push('/')
      }
    })
  }
}
</script>
