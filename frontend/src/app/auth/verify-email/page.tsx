'use client'

import { Suspense, useEffect, useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import Link from 'next/link'
import { useSearchParams } from 'next/navigation'
import { verifyEmail, resendVerificationEmail } from '@/services/auth'
import styles from './verify-email.module.scss'

const resendSchema = z.object({
  email: z.string().email('E-mail inválido'),
})

type ResendFormData = z.infer<typeof resendSchema>

type VerifyStatus = 'loading' | 'success' | 'error'

function VerifyEmailContent() {
  const searchParams = useSearchParams()
  const token = searchParams.get('token')

  const [status, setStatus] = useState<VerifyStatus>(token ? 'loading' : 'error')
  const [resendMsg, setResendMsg] = useState<string | null>(null)
  const [resendError, setResendError] = useState<string | null>(null)
  const [isResending, setIsResending] = useState(false)
  const requested = useRef(false)

  const { register, handleSubmit, formState: { errors } } = useForm<ResendFormData>({
    resolver: zodResolver(resendSchema),
  })

  useEffect(() => {
    if (!token || requested.current) return
    requested.current = true

    verifyEmail(token)
      .then(() => setStatus('success'))
      .catch(() => setStatus('error'))
  }, [token])

  async function onResend(data: ResendFormData) {
    setIsResending(true)
    setResendMsg(null)
    setResendError(null)
    try {
      const res = await resendVerificationEmail(data.email)
      setResendMsg(res.message)
    } catch (err: any) {
      setResendError(err.response?.data?.detail ?? 'Não foi possível reenviar o e-mail.')
    } finally {
      setIsResending(false)
    }
  }

  return (
    <main className={styles.page}>
      <div className={styles.card}>
        {status === 'loading' && (
          <div className={styles.centered}>
            <div className={styles.spinner} aria-label="Verificando e-mail" />
            <h1 className={styles.title}>Verificando seu e-mail...</h1>
            <p className={styles.text}>Aguarde um instante enquanto ativamos sua conta.</p>
          </div>
        )}

        {status === 'success' && (
          <div className={styles.centered}>
            <div className={`${styles.iconCircle} ${styles.iconSuccess}`}>✓</div>
            <h1 className={styles.title}>E-mail verificado com sucesso!</h1>
            <p className={styles.text}>
              Sua conta está ativa. Agora você já pode acessar todas as vagas e matches da plataforma.
            </p>
            <Link href="/auth/login" className={styles.primaryButton}>
              Ir para o login
            </Link>
          </div>
        )}

        {status === 'error' && (
          <div className={styles.centered}>
            <div className={`${styles.iconCircle} ${styles.iconError}`}>✕</div>
            <h1 className={styles.title}>Token inválido ou expirado</h1>
            <p className={styles.text}>
              Este link de ativação não é mais válido. Informe seu e-mail abaixo para receber um novo link.
            </p>

            <form className={styles.resendForm} onSubmit={handleSubmit(onResend)} noValidate>
              <div className={styles.field}>
                <label htmlFor="resend-email">E-mail</label>
                <input
                  id="resend-email"
                  type="email"
                  placeholder="seu@email.com"
                  {...register('email')}
                />
                {errors.email && <span className={styles.fieldError}>{errors.email.message}</span>}
              </div>

              {resendMsg && <div className={styles.apiSuccess}>{resendMsg}</div>}
              {resendError && <div className={styles.apiError}>{resendError}</div>}

              <button type="submit" className={styles.primaryButton} disabled={isResending}>
                {isResending ? 'Enviando...' : 'Reenviar e-mail de verificação'}
              </button>
            </form>

            <p className={styles.footerLink}>
              <Link href="/auth/login">Voltar para o login</Link>
            </p>
          </div>
        )}
      </div>
    </main>
  )
}

export default function VerifyEmailPage() {
  return (
    <Suspense fallback={null}>
      <VerifyEmailContent />
    </Suspense>
  )
}
