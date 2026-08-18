import Vue from 'vue'
import firebase from 'firebase/compat/app'
import 'firebase/compat/auth'
import VueFire from 'vuefire'
import { config } from '../config/firebase'

Vue.use(VueFire)

if (!firebase.apps.length) {
  firebase.initializeApp(config)
}

export default firebase
