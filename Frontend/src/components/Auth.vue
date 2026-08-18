<template>
  <section class="auth-page">
    <div class="auth-card">
      <div class="auth-header">
        <svg
          class="lock-icon"
          viewBox="0 0 24 24"
          width="40"
          height="40"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path
            d="M6 10V8a6 6 0 1112 0v2h1a1 1 0 011 1v9a2 2 0 01-2 2H6a2 2 0 01-2-2v-9a1 1 0 011-1h1zm2 0h8V8a4 4 0 10-8 0v2z"
            fill="#6f42c1"
          />
        </svg>

        <h1 class="auth-title">Welcome</h1>
        <p class="auth-subtitle">
          {{ isSignUp ? 'Create an account to continue' : 'Sign in to continue' }}
        </p>
      </div>

      <div class="auth-tabs">
        <button
          type="button"
          :class="{ active: !isSignUp }"
          @click="selectSignIn"
        >
          Sign In
        </button>

        <button
          type="button"
          :class="{ active: isSignUp }"
          @click="selectSignUp"
        >
          Sign Up
        </button>
      </div>

      <form @submit.prevent="submit">
        <div class="field">
          <label for="email">Email</label>
          <input
            id="email"
            v-model.trim="email"
            type="email"
            placeholder="you@example.com"
            autocomplete="email"
            required
          >
        </div>

        <div class="field">
          <label for="password">Password</label>
          <input
            id="password"
            v-model="password"
            type="password"
            placeholder="At least 6 characters"
            :autocomplete="isSignUp ? 'new-password' : 'current-password'"
            minlength="6"
            required
          >
        </div>

        <div v-if="error" class="error-message">
          {{ error }}
        </div>

        <button
          class="submit-button"
          type="submit"
          :disabled="loading"
        >
          {{ loading ? 'Please wait...' : (isSignUp ? 'Create Account' : 'Sign In') }}
        </button>
      </form>

      <button
        v-if="!isSignUp"
        type="button"
        class="forgot-button"
        @click="resetPassword"
      >
        Forgot password?
      </button>
    </div>
  </section>
</template>

<script>
import firebase from '../helpers/firebase'

export default {
  name: 'Auth',

  data () {
    return {
      isSignUp: false,
      email: '',
      password: '',
      loading: false,
      error: ''
    }
  },

  methods: {
    selectSignIn () {
      this.isSignUp = false
      this.error = ''
    },

    selectSignUp () {
      this.isSignUp = true
      this.error = ''
    },

    async submit () {
      this.error = ''

      if (!this.email || !this.password) {
        this.error = 'Please enter your email and password.'
        return
      }

      if (this.password.length < 6) {
        this.error = 'Password must contain at least 6 characters.'
        return
      }

      this.loading = true

      try {
        if (this.isSignUp) {
          await firebase.auth().createUserWithEmailAndPassword(
            this.email,
            this.password
          )
        } else {
          await firebase.auth().signInWithEmailAndPassword(
            this.email,
            this.password
          )
        }

        this.$router.push('/')
      } catch (error) {
        this.error = this.getFirebaseError(error)
      } finally {
        this.loading = false
      }
    },

    async resetPassword () {
      this.error = ''

      if (!this.email) {
        this.error = 'Enter your email address first.'
        return
      }

      try {
        await firebase.auth().sendPasswordResetEmail(this.email)
        this.error = 'Password-reset instructions were sent to your email.'
      } catch (error) {
        this.error = this.getFirebaseError(error)
      }
    },

    getFirebaseError (error) {
      const messages = {
        'auth/email-already-in-use': 'This email is already registered. Please sign in.',
        'auth/invalid-email': 'Please enter a valid email address.',
        'auth/user-not-found': 'No account was found with this email.',
        'auth/wrong-password': 'The password is incorrect.',
        'auth/invalid-credential': 'The email or password is incorrect.',
        'auth/weak-password': 'The password must contain at least 6 characters.',
        'auth/too-many-requests': 'Too many attempts. Please try again later.'
      }

      return messages[error.code] || error.message || 'Authentication failed.'
    }
  }
}
</script>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f5f7fa 0%, #e9edf2 100%);
  padding: 24px;
}

.auth-card {
  background: #ffffff;
  border-radius: 12px;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.08);
  padding: 40px 36px;
  width: 100%;
  max-width: 400px;
}

.auth-header {
  text-align: center;
  margin-bottom: 24px;
}

.lock-icon {
  margin-bottom: 8px;
}

.auth-title {
  font-size: 1.75rem;
  font-weight: 700;
  margin: 0 0 4px;
  color: #1a1a1a;
}

.auth-subtitle {
  font-size: 0.9rem;
  color: #7a7a7a;
  margin: 0;
}

.auth-tabs {
  display: flex;
  border-bottom: 1px solid #ddd;
  margin-bottom: 24px;
}

.auth-tabs button {
  flex: 1;
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
  color: #777;
  cursor: pointer;
  font-size: 0.95rem;
  padding: 10px;
}

.auth-tabs button.active {
  border-bottom-color: #6f42c1;
  color: #6f42c1;
  font-weight: 700;
}

.field {
  margin-bottom: 18px;
}

.field label {
  color: #555;
  display: block;
  font-size: 0.85rem;
  margin-bottom: 6px;
}

.field input {
  border: 1px solid #ccc;
  border-radius: 5px;
  box-sizing: border-box;
  font-size: 1rem;
  padding: 11px 12px;
  width: 100%;
}

.field input:focus {
  border-color: #6f42c1;
  outline: none;
}

.error-message {
  background: #fff1f1;
  border: 1px solid #f0b5b5;
  border-radius: 5px;
  color: #b42318;
  font-size: 0.85rem;
  margin-bottom: 16px;
  padding: 10px;
}

.submit-button {
  background: #6f42c1;
  border: 0;
  border-radius: 5px;
  color: #fff;
  cursor: pointer;
  font-size: 1rem;
  padding: 12px;
  width: 100%;
}

.submit-button:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

.forgot-button {
  background: transparent;
  border: 0;
  color: #6f42c1;
  cursor: pointer;
  display: block;
  margin: 18px auto 0;
}
</style>
