'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import { isAxiosError } from 'axios'
import { useAuth } from '@/context/AuthContext'
import AppHeader from '@/components/AppHeader/AppHeader'
import {
  Company,
  CompanyPayload,
  createCompany,
  getMyCompany,
  updateCompany,
} from '@/services/company'
import styles from './company.module.scss'

const EMPTY_FORM: CompanyPayload = {
  name: '',
  description: '',
  website_url: '',
}

export default function CompanyPage() {
  const { user, loading: authLoading } = useAuth()
  const router = useRouter()

  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [company, setCompany] = useState<Company | null>(null)
  const [form, setForm] = useState<CompanyPayload>(EMPTY_FORM)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  useEffect(() => {
    if (!authLoading && !user) {
      router.push('/auth/login')
    }
  }, [user, authLoading, router])

  useEffect(() => {
    if (user) {
      loadCompany()
    }
  }, [user])

  async function loadCompany() {
    try {
      setLoading(true)
      const data = await getMyCompany()
      setCompany(data)
      setForm({
        name: data.name,
        description: data.description,
        website_url: data.website_url,
      })
    } catch (err) {
      // 404 significa que o usuário ainda não criou empresa — exibe o form vazio
      if (!isAxiosError(err) || err.response?.status !== 404) {
        console.error('Failed to load company:', err)
      }
    } finally {
      setLoading(false)
    }
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError('')
    setSuccess('')

    if (!form.name.trim()) {
      setError('O nome da empresa é obrigatório.')
      return
    }

    try {
      setSaving(true)
      const data = company
        ? await updateCompany(form)
        : await createCompany(form)
      setCompany(data)
      setSuccess(company ? 'Empresa atualizada com sucesso!' : 'Empresa criada com sucesso! Agora cadastre suas vagas.')
    } catch (err) {
      if (isAxiosError(err) && err.response?.data?.detail) {
        setError(err.response.data.detail)
      } else {
        setError('Não foi possível salvar a empresa. Tente novamente.')
      }
    } finally {
      setSaving(false)
    }
  }

  if (authLoading || loading) {
    return (
      <div className={styles.loadingContainer}>
        <div className={styles.spinner}></div>
        <p>Carregando dados da empresa...</p>
      </div>
    )
  }

  if (!user) return null

  return (
    <div className={styles.layout}>
      <AppHeader />

      <main className={styles.main}>
        <div className={styles.pageTitleArea}>
          <h1 className={styles.pageTitle}>
            {company ? 'Minha Empresa' : 'Criar Empresa'}
          </h1>
          <p className={styles.pageSubtitle}>
            {company
              ? 'Gerencie os dados públicos da sua empresa e acesse o painel de vagas.'
              : 'Crie sua empresa para publicar vagas e receber candidatos pré-selecionados pela triagem automatizada.'}
          </p>
        </div>

        {company && (
          <div className={styles.jobsBanner}>
            <div>
              <h3 className={styles.jobsBannerTitle}>Painel de Vagas</h3>
              <p className={styles.jobsBannerText}>
                Cadastre vagas com critérios de triagem e avalie os perfis compatíveis no funil.
              </p>
            </div>
            <Link href="/app/company/jobs" className={styles.jobsBannerBtn}>
              Gerenciar Vagas →
            </Link>
          </div>
        )}

        <form className={styles.card} onSubmit={handleSubmit}>
          <div className={styles.field}>
            <label className={styles.label} htmlFor="company-name">Nome da empresa *</label>
            <input
              id="company-name"
              type="text"
              className={styles.input}
              placeholder="Ex: TechCorp Ltda"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              disabled={saving}
            />
          </div>

          <div className={styles.field}>
            <label className={styles.label} htmlFor="company-desc">Descrição</label>
            <textarea
              id="company-desc"
              className={styles.textarea}
              rows={4}
              placeholder="Conte para os candidatos o que a empresa faz, cultura e diferenciais..."
              value={form.description}
              onChange={(e) => setForm({ ...form, description: e.target.value })}
              disabled={saving}
            />
          </div>

          <div className={styles.field}>
            <label className={styles.label} htmlFor="company-site">Website</label>
            <input
              id="company-site"
              type="url"
              className={styles.input}
              placeholder="https://suaempresa.com"
              value={form.website_url}
              onChange={(e) => setForm({ ...form, website_url: e.target.value })}
              disabled={saving}
            />
          </div>

          {error && <p className={styles.errorMsg}>{error}</p>}
          {success && <p className={styles.successMsg}>{success}</p>}

          <button type="submit" className={styles.submitBtn} disabled={saving}>
            {saving ? 'Salvando...' : company ? 'Salvar Alterações' : 'Criar Empresa'}
          </button>
        </form>
      </main>
    </div>
  )
}
