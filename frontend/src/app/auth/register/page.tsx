'use client'

import { useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useMutation } from '@tanstack/react-query'
import { registerUser } from '@/services/auth'
import { useAuth } from '@/context/AuthContext'
import { useRouter } from 'next/navigation'
import styles from './register.module.scss'

const schema = z.object({
  first_name: z.string().min(2, 'Mínimo 2 caracteres'),
  last_name:  z.string().min(2, 'Mínimo 2 caracteres'),
  email:      z.string().email('E-mail inválido'),
  password:   z.string().min(8, 'Mínimo 8 caracteres'),
})

type FormData = z.infer<typeof schema>

export default function RegisterPage() {
  const [avatar, setAvatar] = useState<File | null>(null)
  const [avatarPreview, setAvatarPreview] = useState<string | null>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const { login } = useAuth()
  const router = useRouter()

  const { register, handleSubmit, formState: { errors } } = useForm<FormData>({
    resolver: zodResolver(schema),
  })

  const mutation = useMutation({
    mutationFn: async (data: FormData) => {
      await registerUser({ ...data, avatar: avatar ?? undefined })
      await login({ email: data.email, password: data.password })
    },
    onSuccess: () => {
      router.push('/app/profile/settings')
    }
  })

  function handleAvatarChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    if (!file) return
    setAvatar(file)
    setAvatarPreview(URL.createObjectURL(file))
  }

  function handleDrop(e: React.DragEvent<HTMLDivElement>) {
    e.preventDefault()
    const file = e.dataTransfer.files?.[0]
    if (!file) return
    setAvatar(file)
    setAvatarPreview(URL.createObjectURL(file))
  }

  return (
    <main className={styles.page}>
      <div className={styles.card}>
        <h1 className={styles.title}>Criar conta</h1>

        <form onSubmit={handleSubmit((data) => mutation.mutate(data))} noValidate>
          {/* Avatar */}
          <div
            className={styles.avatarZone}
            onDrop={handleDrop}
            onDragOver={(e) => e.preventDefault()}
            onClick={() => fileInputRef.current?.click()}
          >
            {avatarPreview ? (
              <img src={avatarPreview} alt="preview" className={styles.avatarPreview} />
            ) : (
              <span className={styles.avatarPlaceholder}>Arraste ou clique para adicionar foto</span>
            )}
            <input
              ref={fileInputRef}
              type="file"
              accept="image/*"
              hidden
              onChange={handleAvatarChange}
            />
          </div>

          {/* Campos */}
          <div className={styles.row}>
            <div className={styles.field}>
              <label>Nome</label>
              <input {...register('first_name')} placeholder="João" />
              {errors.first_name && <span className={styles.error}>{errors.first_name.message}</span>}
            </div>
            <div className={styles.field}>
              <label>Sobrenome</label>
              <input {...register('last_name')} placeholder="Silva" />
              {errors.last_name && <span className={styles.error}>{errors.last_name.message}</span>}
            </div>
          </div>

          <div className={styles.field}>
            <label>E-mail</label>
            <input type="email" {...register('email')} placeholder="joao@email.com" />
            {errors.email && <span className={styles.error}>{errors.email.message}</span>}
          </div>

          <div className={styles.field}>
            <label>Senha</label>
            <input type="password" {...register('password')} placeholder="••••••••" />
            {errors.password && <span className={styles.error}>{errors.password.message}</span>}
          </div>

          {mutation.isError && (
            <p className={styles.error}>
              {(mutation.error as Error).message ?? 'Erro ao criar conta'}
            </p>
          )}

          {mutation.isSuccess && (
            <p className={styles.success}>
              Conta criada! Redirecionando...
            </p>
          )}

          <button
            type="submit"
            className={styles.submit}
            disabled={mutation.isPending}
          >
            {mutation.isPending ? 'Criando...' : 'Criar conta'}
          </button>
        </form>
      </div>
    </main>
  )
}
