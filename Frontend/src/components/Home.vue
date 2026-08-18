<template>
  <section class="section">
    <div class="container">
      <h1 v-if="authenticated" class="title">
        {{ message }}
      </h1>

      <h1 v-else class="title">
        Unauthorized
      </h1>

      <button
        v-if="authenticated"
        class="button is-primary"
        @click="logout"
      >
        Logout
      </button>

      <router-link
        v-else
        class="button is-primary"
        to="/auth"
      >
        Register/Login
      </router-link>
    </div>
  </section>
</template>

<script>
import firebase from '../helpers/firebase'

export default {
  name: 'Home',

  data () {
    return {
      authenticated: false,
      message: '',
      unsubscribe: null
    }
  },

  created () {
    this.unsubscribe = firebase.auth().onAuthStateChanged(async user => {
      if (!user) {
        this.authenticated = false
        this.message = ''
        return
      }

      try {
        const token = await user.getIdToken()

        const response = await this.$http.get('/hello/world', {
          headers: {
            Authorization: `Bearer ${token}`
          }
        })

        const body = await response.json()

        this.authenticated = true
        this.message = body.message || `Hello ${user.displayName || user.email}`
      } catch (error) {
        console.error('Backend request failed:', error)
        this.authenticated = true
        this.message = `Hello ${user.displayName || user.email}`
      }
    })
  },

  beforeDestroy () {
    if (this.unsubscribe) {
      this.unsubscribe()
    }
  },

  methods: {
    async logout () {
      try {
        await firebase.auth().signOut()

        this.authenticated = false
        this.message = ''
      } catch (error) {
        console.error('Logout failed:', error)
      }
    }
  }
}
</script>
