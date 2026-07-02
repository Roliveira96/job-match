'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import { isAxiosError } from 'axios'
import { useAuth } from '@/context/AuthContext'
import AppHeader from '@/components/AppHeader/AppHeader'
import TechSelect from '@/components/TechSelect/TechSelect'
import {
  Job,
  JobPayload,
  WorkModel,
  createJob,
  listJobs,
  publishJob,
  closeJob,
} from '@/services/company'
import styles from './jobs.module.scss'

const WORK_MODEL_LABELS: Record<WorkModel, string> = {
  remote: 'Remoto',
  hybrid: 'Híbrido',
  onsite: 'Presencial',
}

const STATUS_LABELS: Record<string, string> = {
  draft: 'Rascunho',
  published: 'Publicada',
  closed: 'Encerrada',
}

interface JobForm {
  title: string
  description: string
  work_model: WorkModel
  salary_min: string
  salary_max: string
  technologies: string[]
  minMonths: Record<string, number>
}

const EMPTY_FORM: JobForm = {
  title: '',
  description: '',
  work_model: 'remote',
  salary_min: '',
  salary_max: '',
  technologies: [],
  minMonths: {},
}

export default function CompanyJobsPage() {
  const { user, loading: authLoading } = useAuth()
  const router = useRouter()

  const [loading, setLoading] = useState(true)
  const [hasCompany, setHasCompany] = useState(true)
  const [jobs, setJobs] = useState<Job[]>([])
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState<JobForm>(EMPTY_FORM)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [actioningJob, setActioningJob] = useState<string | null>(null)

  useEffect(() => {
    if (!authLoading && !user) {
      router.push('/auth/login')
    }
  }, [user, authLoading, router])

  useEffect(() => {
    if (user) {
      loadJobs()
    }
  }, [user])

  async function loadJobs() {
    try {
      setLoading(true)
      const data = await listJobs()
      setJobs(data)
      setHasCompany(true)
    } catch (err) {
      if (isAxiosError(err) && err.response?.status === 404) {
        setHasCompany(false)
      } else {
        console.error('Failed to load jobs:', err)
      }
    } finally {
      setLoading(false)
    }
  }

  function buildPayload(): JobPayload {
    return {
      title: form.title,
      description: form.description,
      work_model: form.work_model,
      salary_min: parseInt(form.salary_min, 10) || 0,
      salary_max: parseInt(form.salary_max, 10) || 0,
      requirements: form.technologies.map(tech => ({
        technology: tech,
        min_months: form.minMonths[tech] || 0,
      })),
    }
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError('')

    if (!form.title.trim()) {
      setError('O título da vaga é obrigatório.')
      return
    }
    if (form.technologies.length === 0) {
      setError('Adicione pelo menos uma tecnologia como critério de triagem.')
      return
    }

    try {
      setSaving(true)
      const created = await createJob(buildPayload())
      setJobs([created, ...jobs])
      setForm(EMPTY_FORM)
      setShowForm(false)
    } catch (err) {
      if (isAxiosError(err) && err.response?.data?.detail) {
        setError(err.response.data.detail)
      } else {
        setError('Não foi possível criar a vaga. Tente novamente.')
      }
    } finally {
      setSaving(false)
    }
  }

  async function handlePublish(jobId: string) {
    try {
      setActioningJob(jobId)
      const updated = await publishJob(jobId)
      setJobs(jobs.map(j => (j.id === jobId ? updated : j)))
    } catch (err) {
      console.error('Failed to publish job:', err)
    } finally {
      setActioningJob(null)
    }
  }

  async function handleClose(jobId: string) {
    try {
      setActioningJob(jobId)
      const updated = await closeJob(jobId)
      setJobs(jobs.map(j => (j.id === jobId ? updated : j)))
    } catch (err) {
      console.error('Failed to close job:', err)
    } finally {
      setActioningJob(null)
    }
  }

  function formatSalary(job: Job): string {
    if (!job.salary_min && !job.salary_max) return 'A combinar'
    const fmt = (v: number) => `R$ ${v.toLocaleString('pt-BR')}`
    if (job.salary_min && job.salary_max) return `${fmt(job.salary_min)} - ${fmt(job.salary_max)}`
    return fmt(job.salary_min || job.salary_max)
  }

  if (authLoading || loading) {
    return (
      <div className={styles.loadingContainer}>
        <div className={styles.spinner}></div>
        <p>Carregando vagas...</p>
      </div>
    )
  }

  if (!user) return null

  if (!hasCompany) {
    return (
      <div className={styles.layout}>
        <AppHeader />
        <main className={styles.main}>
          <div className={styles.emptyState}>
            <div className={styles.emptyIcon}>🏢</div>
            <h3>Você ainda não tem uma empresa</h3>
            <p>Crie sua empresa para começar a publicar vagas e receber candidatos pré-selecionados.</p>
            <Link href="/app/company" className={styles.primaryBtn}>
              Criar Minha Empresa
            </Link>
          </div>
        </main>
      </div>
    )
  }

  return (
    <div className={styles.layout}>
      <AppHeader />

      <main className={styles.main}>
        <div className={styles.pageHeader}>
          <div>
            <h1 className={styles.pageTitle}>Painel de Vagas</h1>
            <p className={styles.pageSubtitle}>
              Vagas publicadas passam pela triagem automatizada em lote (fase 1 do funil).
            </p>
          </div>
          <button
            className={styles.primaryBtn}
            onClick={() => {
              setShowForm(!showForm)
              setError('')
            }}
          >
            {showForm ? 'Cancelar' : '+ Nova Vaga'}
          </button>
        </div>

        {showForm && (
          <form className={styles.formCard} onSubmit={handleSubmit}>
            <h2 className={styles.formTitle}>Nova Vaga</h2>

            <div className={styles.field}>
              <label className={styles.label} htmlFor="job-title">Título da vaga *</label>
              <input
                id="job-title"
                type="text"
                className={styles.input}
                placeholder="Ex: Desenvolvedor Backend Go Sênior"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                disabled={saving}
              />
            </div>

            <div className={styles.field}>
              <label className={styles.label} htmlFor="job-desc">Descrição</label>
              <textarea
                id="job-desc"
                className={styles.textarea}
                rows={3}
                placeholder="Descreva as responsabilidades e o contexto do time..."
                value={form.description}
                onChange={(e) => setForm({ ...form, description: e.target.value })}
                disabled={saving}
              />
            </div>

            <div className={styles.fieldRow}>
              <div className={styles.field}>
                <label className={styles.label} htmlFor="job-model">Modelo de trabalho</label>
                <select
                  id="job-model"
                  className={styles.input}
                  value={form.work_model}
                  onChange={(e) => setForm({ ...form, work_model: e.target.value as WorkModel })}
                  disabled={saving}
                >
                  <option value="remote">Remoto</option>
                  <option value="hybrid">Híbrido</option>
                  <option value="onsite">Presencial</option>
                </select>
              </div>

              <div className={styles.field}>
                <label className={styles.label} htmlFor="job-salary-min">Salário mínimo (R$)</label>
                <input
                  id="job-salary-min"
                  type="number"
                  min={0}
                  className={styles.input}
                  placeholder="8000"
                  value={form.salary_min}
                  onChange={(e) => setForm({ ...form, salary_min: e.target.value })}
                  disabled={saving}
                />
              </div>

              <div className={styles.field}>
                <label className={styles.label} htmlFor="job-salary-max">Salário máximo (R$)</label>
                <input
                  id="job-salary-max"
                  type="number"
                  min={0}
                  className={styles.input}
                  placeholder="12000"
                  value={form.salary_max}
                  onChange={(e) => setForm({ ...form, salary_max: e.target.value })}
                  disabled={saving}
                />
              </div>
            </div>

            <div className={styles.field}>
              <label className={styles.label}>Critérios de triagem (tecnologias exigidas) *</label>
              <TechSelect
                selected={form.technologies}
                onChange={(technologies) => setForm({ ...form, technologies })}
              />
            </div>

            {form.technologies.length > 0 && (
              <div className={styles.requirementsGrid}>
                {form.technologies.map(tech => (
                  <div key={tech} className={styles.requirementRow}>
                    <span className={styles.reqTechName}>{tech}</span>
                    <div className={styles.reqMonthsInput}>
                      <input
                        type="number"
                        min={0}
                        className={styles.input}
                        placeholder="0"
                        value={form.minMonths[tech] ?? ''}
                        onChange={(e) =>
                          setForm({
                            ...form,
                            minMonths: {
                              ...form.minMonths,
                              [tech]: parseInt(e.target.value, 10) || 0,
                            },
                          })
                        }
                        disabled={saving}
                      />
                      <span className={styles.reqMonthsLabel}>meses líquidos mín.</span>
                    </div>
                  </div>
                ))}
              </div>
            )}

            {error && <p className={styles.errorMsg}>{error}</p>}

            <button type="submit" className={styles.primaryBtn} disabled={saving}>
              {saving ? 'Criando...' : 'Criar Vaga (rascunho)'}
            </button>
          </form>
        )}

        {jobs.length === 0 && !showForm ? (
          <div className={styles.emptyState}>
            <div className={styles.emptyIcon}>📋</div>
            <h3>Nenhuma vaga cadastrada</h3>
            <p>Crie sua primeira vaga com critérios de triagem para receber candidatos compatíveis.</p>
          </div>
        ) : (
          <div className={styles.jobsList}>
            {jobs.map(job => (
              <div key={job.id} className={styles.jobCard}>
                <div className={styles.jobCardHeader}>
                  <div>
                    <span className={`${styles.statusBadge} ${styles[`status_${job.status}`]}`}>
                      {STATUS_LABELS[job.status] || job.status}
                    </span>
                    <h2 className={styles.jobTitle}>{job.title}</h2>
                    <div className={styles.jobMeta}>
                      <span className={styles.metaBadge}>{WORK_MODEL_LABELS[job.work_model]}</span>
                      <span className={styles.metaSalary}>{formatSalary(job)}</span>
                    </div>
                  </div>
                </div>

                {job.description && <p className={styles.jobDesc}>{job.description}</p>}

                <div className={styles.reqTags}>
                  {job.requirements.map(req => (
                    <span key={req.technology_id} className={styles.reqTag}>
                      {req.technology.name} · {req.min_months}m
                    </span>
                  ))}
                </div>

                <div className={styles.jobActions}>
                  {job.status === 'draft' && (
                    <button
                      className={styles.primaryBtn}
                      onClick={() => handlePublish(job.id)}
                      disabled={actioningJob === job.id}
                    >
                      {actioningJob === job.id ? 'Publicando...' : 'Publicar & Triar'}
                    </button>
                  )}
                  {job.status === 'published' && (
                    <>
                      <Link href={`/app/company/jobs/${job.id}`} className={styles.funnelBtn}>
                        Ver Funil & TinderJob →
                      </Link>
                      <button
                        className={styles.secondaryBtn}
                        onClick={() => handleClose(job.id)}
                        disabled={actioningJob === job.id}
                      >
                        {actioningJob === job.id ? 'Encerrando...' : 'Encerrar Vaga'}
                      </button>
                    </>
                  )}
                  {job.status === 'closed' && (
                    <Link href={`/app/company/jobs/${job.id}`} className={styles.secondaryBtn}>
                      Ver Histórico do Funil
                    </Link>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </main>
    </div>
  )
}
