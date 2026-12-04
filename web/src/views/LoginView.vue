<template>
  <div class="lg-page">
    <div class="lg-bg" aria-hidden="true">
      <span class="glow g1"></span>
      <span class="glow g2"></span>
      <span class="grid"></span>
    </div>

    <div class="lg-card">
      <aside class="lg-brand">
        <div class="lg-logo"><span class="mark">O</span><span>OPS</span></div>
        <h1>{{ $t('auth.platformTitle') }}</h1>
        <p class="lg-tagline">{{ $t('auth.tagline') }}</p>
        <ul class="lg-points">
          <li>
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="5" width="18" height="16" rx="2" /><path d="M8 3v4M16 3v4M3 10h18" /></svg>
            {{ $t('auth.point1') }}
          </li>
          <li>
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M9 11l2 2 4-4" /><path d="M21 12a9 9 0 1 1-4.2-7.6" /></svg>
            {{ $t('auth.point2') }}
          </li>
          <li>
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19V9M10 19V5M16 19v-7M22 19H2" /></svg>
            {{ $t('auth.point3') }}
          </li>
        </ul>
        <div class="lg-brand-foot">Operations Management System</div>
      </aside>

      <main class="lg-main">
        <div class="lg-head">
          <h2>{{ $t('auth.title') }}</h2>
          <p>{{ $t('auth.subtitle') }}</p>
        </div>

        <form class="lg-form" @submit.prevent="submit">
          <label class="lg-field">
            <span class="lg-label">{{ $t('auth.accountLabel') }}</span>
            <span class="lg-input-wrap">
              <svg class="lg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="3.5" /><path d="M5 20a7 7 0 0 1 14 0" /></svg>
              <input
                v-model="form.account"
                class="lg-input"
                autocomplete="username"
                :placeholder="$t('auth.accountPlaceholder')"
                autofocus
              />
            </span>
          </label>

          <label class="lg-field">
            <span class="lg-label">{{ $t('auth.passwordLabel') }}</span>
            <span class="lg-input-wrap">
              <svg class="lg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="10" width="16" height="10" rx="2" /><path d="M8 10V7a4 4 0 0 1 8 0v3" /></svg>
              <input
                v-model="form.password"
                class="lg-input"
                :type="showPwd ? 'text' : 'password'"
                autocomplete="current-password"
                :placeholder="$t('auth.passwordPlaceholder')"
              />
              <button
                type="button"
                class="lg-eye"
                :title="showPwd ? $t('auth.hidePassword') : $t('auth.showPassword')"
                @click="showPwd = !showPwd"
              >
                <svg v-if="!showPwd" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.6-6.5 10-6.5S22 12 22 12s-3.6 6.5-10 6.5S2 12 2 12z" /><circle cx="12" cy="12" r="2.6" /></svg>
                <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M3 3l18 18M10.6 6.7A10.6 10.6 0 0 1 12 5.5c6.4 0 10 6.5 10 6.5a18 18 0 0 1-3.2 3.8M6.3 8.2A17.7 17.7 0 0 0 2 12s3.6 6.5 10 6.5c1 0 2-.2 2.8-.5" /></svg>
              </button>
            </span>
          </label>

          <div class="lg-err">{{ error }}</div>
          <button class="lg-submit" type="submit" :disabled="loading">{{ loading ? $t('auth.loggingIn') : $t('auth.login') }}</button>
        </form>

        <p class="lg-help">{{ $t('auth.forgotPassword') }}</p>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const loading = ref(false)
const showPwd = ref(false)
const error = ref('')
const form = reactive({ account: '', password: '' })

async function submit() {
  error.value = ''
  if (!form.account.trim() || !form.password) {
    error.value = t('auth.errorRequired')
    return
  }
  loading.value = true
  try {
    await auth.login(form.account.trim(), form.password)
    ElMessage.success(t('auth.welcome', { name: auth.user?.name, role: auth.roleLabel }))
    // 仅允许站内路径回跳，防止 ?redirect= 指向外部站点
    const redirect = route.query.redirect
    const target =
      typeof redirect === 'string' && redirect.startsWith('/') && !redirect.startsWith('//')
        ? redirect
        : '/dashboard'
    router.push(target)
  } catch (e: any) {
    error.value = e?.message || t('auth.loginFailed')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.lg-page {
  position: relative;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  background: #f3f6fb;
  overflow: hidden;
}
.lg-bg { position: absolute; inset: 0; pointer-events: none; }
.lg-bg .grid {
  position: absolute; inset: 0;
  background-image: linear-gradient(#e7ecf5 1px, transparent 1px), linear-gradient(90deg, #e7ecf5 1px, transparent 1px);
  background-size: 46px 46px;
  -webkit-mask-image: radial-gradient(circle at 50% 42%, rgba(0, 0, 0, .5), transparent 72%);
  mask-image: radial-gradient(circle at 50% 42%, rgba(0, 0, 0, .5), transparent 72%);
}
.glow { position: absolute; border-radius: 50%; filter: blur(90px); }
.glow.g1 { width: 560px; height: 560px; top: -180px; left: -140px; background: #dbeafe; opacity: .8; }
.glow.g2 { width: 520px; height: 520px; bottom: -200px; right: -120px; background: #e0e7ff; opacity: .8; }

.lg-card {
  position: relative;
  display: grid;
  grid-template-columns: 400px minmax(0, 1fr);
  width: min(960px, 100%);
  background: #fff;
  border: 1px solid #e5e9f0;
  border-radius: 16px;
  box-shadow: 0 24px 64px rgba(15, 23, 42, .10);
  overflow: hidden;
}

.lg-brand {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 44px 40px;
  background: linear-gradient(155deg, #1e3a8a, #1d4ed8 55%, #2563eb);
  color: #dbeafe;
  overflow: hidden;
}
.lg-brand::after {
  content: '';
  position: absolute;
  width: 320px; height: 320px;
  right: -150px; bottom: -140px;
  border-radius: 50%;
  background: rgba(255, 255, 255, .07);
}
.lg-logo { display: flex; align-items: center; gap: 10px; font-size: 13px; font-weight: 600; letter-spacing: 2px; color: #fff; }
.lg-logo .mark {
  width: 34px; height: 34px; border-radius: 9px;
  display: grid; place-items: center;
  background: rgba(255, 255, 255, .16);
  border: 1px solid rgba(255, 255, 255, .26);
  font-size: 15px; letter-spacing: 0;
}
.lg-brand h1 { margin: 34px 0 12px; font-size: 26px; line-height: 1.42; font-weight: 600; color: #fff; letter-spacing: .3px; }
.lg-tagline { margin: 0; font-size: 12.5px; line-height: 1.9; color: #bfdbfe; }
.lg-points { list-style: none; margin: 34px 0 0; padding: 0; display: grid; gap: 15px; }
.lg-points li { display: flex; align-items: flex-start; gap: 10px; font-size: 12.5px; line-height: 1.7; color: #e0ecff; }
.lg-points svg { width: 16px; height: 16px; flex: 0 0 16px; margin-top: 3px; opacity: .85; }
.lg-brand-foot {
  margin-top: auto;
  padding-top: 36px;
  font-size: 10.5px;
  letter-spacing: 1.4px;
  text-transform: uppercase;
  color: rgba(191, 219, 254, .55);
}

.lg-main { display: flex; flex-direction: column; justify-content: center; padding: 56px 56px 48px; }
.lg-head h2 { margin: 0 0 8px; font-size: 24px; font-weight: 600; color: #0f172a; }
.lg-head p { margin: 0 0 30px; font-size: 12.5px; color: #94a3b8; }

.lg-field { display: block; margin-bottom: 18px; }
.lg-label { display: block; margin-bottom: 7px; font-size: 12px; font-weight: 500; color: #475569; }
.lg-input-wrap {
  display: flex;
  align-items: center;
  height: 42px;
  border: 1px solid #dbe2ec;
  border-radius: 8px;
  background: #fbfcfe;
  transition: border-color .15s, box-shadow .15s, background .15s;
}
.lg-input-wrap:focus-within { border-color: #2563eb; background: #fff; box-shadow: 0 0 0 3px rgba(37, 99, 235, .10); }
.lg-ico { width: 16px; height: 16px; flex: 0 0 16px; margin: 0 10px 0 13px; color: #94a3b8; }
.lg-input {
  flex: 1;
  min-width: 0;
  height: 100%;
  padding: 0;
  border: 0;
  outline: 0;
  background: transparent;
  font-size: 13.5px;
  color: #1f2937;
}
.lg-input::placeholder { color: #a8b3c2; }
.lg-eye {
  display: flex;
  align-items: center;
  height: 100%;
  padding: 0 12px;
  border: 0;
  background: transparent;
  color: #94a3b8;
  cursor: pointer;
}
.lg-eye:hover { color: #2563eb; }
.lg-eye svg { width: 16px; height: 16px; }

.lg-err { min-height: 18px; margin: -2px 0 10px; font-size: 12px; color: #b91c1c; }
.lg-submit {
  width: 100%;
  height: 42px;
  border: 0;
  border-radius: 8px;
  background: #2563eb;
  color: #fff;
  font-size: 14px;
  letter-spacing: 2px;
  cursor: pointer;
  transition: background .15s;
}
.lg-submit:hover { background: #1d4ed8; }
.lg-submit:active { transform: translateY(1px); }
.lg-submit[disabled] { opacity: .65; cursor: not-allowed; }
.lg-help { margin: 18px 0 0; text-align: center; font-size: 12px; color: #94a3b8; }

@media (max-width: 880px) {
  .lg-page { padding: 24px 16px; }
  .lg-card { grid-template-columns: minmax(0, 1fr); }
  .lg-brand { padding: 28px 26px; }
  .lg-brand h1 { margin: 22px 0 8px; font-size: 20px; }
  .lg-points, .lg-brand-foot { display: none; }
  .lg-main { padding: 32px 26px 36px; }
}
</style>
