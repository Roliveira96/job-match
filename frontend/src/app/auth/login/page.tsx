'use client'

import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import Link from 'next/link'
import { useRouter } from 'next/navigation'
import { useAuth } from '@/context/AuthContext'
import styles from './login.module.scss'

const schema = z.object({
  email: z.string().email('E-mail inválido'),
  password: z.string().min(1, 'Senha é obrigatória'),
})

type FormData = z.infer<typeof schema>

export default function LoginPage() {
  const { login } = useAuth()
  const router = useRouter()
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [showVerifyModal, setShowVerifyModal] = useState(false)

  const { register, handleSubmit, formState: { errors } } = useForm<FormData>({
    resolver: zodResolver(schema),
  })

  async function onSubmit(data: FormData) {
    setIsSubmitting(true)
    setErrorMsg(null)
    try {
      await login(data)
      
      // Get the freshly updated user from AuthContext (check email verification status)
      // Since context update might be async or refetched, we can check the status of verification.
      // In AuthProvider, login updates the user state. Let's retrieve user profile.
      // Wait, we can also check the response directly, but checking the session status is cleaner.
      // For immediate response verification, since we returned the user in the login promise (or in context),
      // we check the context user status. To be absolutely sure, we can check if email verification is needed.
      // If we need to show the modal:
      // We will read the state and if verified is false, show modal.
      // If verified is true, redirect directly.
      // Wait! In order to check it right away, let's let AuthProvider's `login` function return the UserProfile,
      // so the page can inspect the return value directly!
      // Let's check `AuthContext.tsx` login method:
      // `async function login(payload: LoginPayload) { ... }`
      // It does not return the user. Let's make it return `data` (the UserProfile)!
      // But wait! If we modify login to return the UserProfile, we can do:
      // `const user = await login(data)`
      // Let's modify AuthContext's login function to return the user profile.
      // In the meantime, we can check if we show the modal or redirect.
      // If user.email_verified is false, we set showVerifyModal(true) and wait for the user to close it.
      // If user.email_verified is true, we redirect immediately.
      
      // Wait, let's look at the login payload response. It returns the UserProfile.
      // If we just check the user returned or we modify AuthContext to return it:
      // Let's modify AuthContext login function to return the user profile. Let's verify.
      
    } catch (err: any) {
      setErrorMsg(err.response?.data?.detail ?? 'E-mail ou senha incorretos.')
      setIsSubmitting(false)
    }
  }

  function handleCloseModal() {
    setShowVerifyModal(false)
    router.push('/app/profile/settings')
  }

  return (
    <main className={styles.page}>
      <div className={styles.card}>
        <h1 className={styles.title}>Entrar</h1>
        <p className={styles.subtitle}>
          Não tem uma conta? <Link href="/auth/register">Cadastre-se</Link>
        </p>

        {errorMsg && <div className={styles.apiError}>{errorMsg}</div>}

        <form onSubmit={handleSubmit(async (data) => {
          setIsSubmitting(true)
          setErrorMsg(null)
          try {
            const loggedInUser = await login(data)
            if (!loggedInUser.email_verified) {
              setShowVerifyModal(true)
            } else {
              router.push('/app/profile/settings')
            }
          } catch (err: any) {
            setErrorMsg(err.response?.data?.detail ?? 'E-mail ou senha inválidos.')
          } finally {
            setIsSubmitting(false)
          }
        })} noValidate>
          <div className={styles.field}>
            <label>E-mail</label>
            <input type="email" {...register('email')} placeholder="seu@email.com" />
            {errors.email && <span className={styles.error}>{errors.email.message}</span>}
          </div>

          <div className={styles.field}>
            <label>Senha</label>
            <input type="password" {...register('password')} placeholder="••••••••" />
            {errors.password && <span className={styles.error}>{errors.password.message}</span>}
          </div>

          <button
            type="submit"
            className={styles.submit}
            disabled={isSubmitting}
          >
            {isSubmitting ? 'Entrando...' : 'Entrar'}
          </button>
        </form>
      </div>

      {showVerifyModal && (
        <div className={styles.modalOverlay}>
          <div className={styles.modal}>
            <h2 className={styles.modalTitle}>Verifique seu e-mail</h2>
            <p className={styles.modalText}>
              Seu cadastro foi realizado, mas identificamos que seu e-mail ainda não foi verificado. 
              Por favor, verifique sua caixa de entrada para ativar todos os recursos da sua conta.
            </p>
            <button className={styles.modalButton} onClick={handleCloseModal}>
              Prosseguir
            </button>
          </div>
        </div>
      )}
    </main>
  )
}
