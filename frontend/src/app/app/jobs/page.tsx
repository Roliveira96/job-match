'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import { useAuth } from '@/context/AuthContext'
import AppHeader from '@/components/AppHeader/AppHeader'
import { JobCard, decideJob, getCandidateFeed, getCandidateMatches } from '@/services/match'
import styles from './jobs.module.scss'

const WORK_MODEL_LABELS: Record<string, string> = {
  remote: 'Remoto',
  hybrid: 'Híbrido',
  onsite: 'Presencial',
}

export default function JobsPage() {
  const { user, loading: authLoading } = useAuth()
  const router = useRouter()
  const [feedLoading, setFeedLoading] = useState(true)
  const [feed, setFeed] = useState<JobCard[]>([])
  const [myMatches, setMyMatches] = useState<JobCard[]>([])
  const [deciding, setDeciding] = useState<string | null>(null)
  const [activeMatch, setActiveMatch] = useState<JobCard | null>(null)

  useEffect(() => {
    if (!authLoading && !user) {
      router.push('/auth/login')
    }
  }, [user, authLoading, router])

  useEffect(() => {
    if (user) {
      loadFeed()
    }
  }, [user])

  async function loadFeed() {
    try {
      setFeedLoading(true)
      const [feedData, matchesData] = await Promise.all([
        getCandidateFeed(),
        getCandidateMatches(),
      ])
      setFeed(feedData)
      setMyMatches(matchesData)
    } catch (err) {
      console.error('Failed to load matches feed:', err)
    } finally {
      setFeedLoading(false)
    }
  }

  async function handleDecision(job: JobCard, action: 'liked' | 'skipped') {
    try {
      setDeciding(job.job_id)
      const result = await decideJob(job.job_id, action)
      setFeed(feed.filter(item => item.job_id !== job.job_id))
      if (result.matched) {
        setActiveMatch(job)
        setMyMatches([...myMatches, { ...job, status: 'matched' }])
      }
    } catch (err) {
      console.error('Decision failed:', err)
    } finally {
      setDeciding(null)
    }
  }

  function formatMonths(months: number): string {
    if (!months) return 'nenhuma'
    const years = Math.floor(months / 12)
    const remaining = Math.round(months % 12)
    const parts = []
    if (years > 0) parts.push(`${years}a`)
    if (remaining > 0 || years === 0) parts.push(`${remaining}m`)
    return parts.join(' ')
  }

  function formatSalary(job: JobCard): string {
    if (!job.salary_min && !job.salary_max) return 'A combinar'
    const fmt = (v: number) => `R$ ${v.toLocaleString('pt-BR')}`
    if (job.salary_min && job.salary_max) return `${fmt(job.salary_min)} - ${fmt(job.salary_max)}`
    return fmt(job.salary_min || job.salary_max)
  }

  if (authLoading || feedLoading) {
    return (
      <div className={styles.loadingContainer}>
        <div className={styles.spinner}></div>
        <p>Calculando afinidades de vagas...</p>
      </div>
    )
  }

  if (!user) return null

  return (
    <div className={styles.layout}>
      <AppHeader />

      <main className={styles.main}>
        <div className={styles.pageTitleArea}>
          <h1 className={styles.pageTitle}>Portal de Matches</h1>
          <p className={styles.pageSubtitle}>
            Vagas em que você passou na triagem automatizada — a empresa já sabe que seu perfil é compatível
          </p>
        </div>

        {myMatches.length > 0 && (
          <div className={styles.matchesStrip}>
            <h3 className={styles.matchesStripTitle}>🤝 Seus matches ativos</h3>
            <div className={styles.matchesStripList}>
              {myMatches.map(match => (
                <div key={match.job_id} className={styles.matchChip}>
                  <strong>{match.title}</strong>
                  <span>{match.company_name}</span>
                </div>
              ))}
            </div>
          </div>
        )}

        {feed.length === 0 ? (
          <div className={styles.emptyState}>
            <div className={styles.emptyIcon}>🎉</div>
            <h3>Você já revisou todas as vagas!</h3>
            <p>Novas vagas são integradas continuamente na plataforma. Volte mais tarde ou altere suas competências no perfil.</p>
            <Link href="/app/profile/settings" className={styles.settingsBtn}>
              Ajustar Minhas Stacks
            </Link>
          </div>
        ) : (
          <div className={styles.jobsContainer}>
            {feed.map((job) => {
              let scoreColorClass = styles.scoreLow
              if (job.score >= 80) scoreColorClass = styles.scoreHigh
              else if (job.score >= 50) scoreColorClass = styles.scoreMedium

              return (
                <div key={job.job_id} className={styles.jobCard}>
                  <div className={`${styles.matchScore} ${scoreColorClass}`}>
                    {job.score}% Match
                  </div>

                  <div className={styles.jobInfo}>
                    <span className={styles.companyName}>{job.company_name}</span>
                    <h2 className={styles.jobTitle}>{job.title}</h2>

                    <div className={styles.jobMetadata}>
                      <span className={styles.metaBadge}>
                        {WORK_MODEL_LABELS[job.work_model] || job.work_model}
                      </span>
                      <span className={styles.metaSalary}>{formatSalary(job)}</span>
                    </div>

                    {job.description && <p className={styles.jobDesc}>{job.description}</p>}
                  </div>

                  <div className={styles.requirementsArea}>
                    <h3 className={styles.reqTitle}>Critérios de Triagem Líquida</h3>
                    <div className={styles.reqList}>
                      {job.requirements.map((req) => (
                        <div key={req.technology} className={styles.reqRow}>
                          <span className={styles.reqTech}>{req.technology}</span>
                          <div className={styles.reqDetails}>
                            <span className={styles.reqValues}>
                              Exigido: {formatMonths(req.min_months)} | Você tem: {formatMonths(req.candidate_months)}
                            </span>
                            <span className={req.met ? styles.metIcon : styles.unmetIcon}>
                              {req.met ? '✔ Adequado' : '✘ Insuficiente'}
                            </span>
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>

                  <div className={styles.actions}>
                    <button
                      type="button"
                      className={styles.dislikeBtn}
                      onClick={() => handleDecision(job, 'skipped')}
                      disabled={deciding === job.job_id}
                    >
                      Ignorar
                    </button>
                    <button
                      type="button"
                      className={styles.likeBtn}
                      onClick={() => handleDecision(job, 'liked')}
                      disabled={deciding === job.job_id}
                    >
                      Tenho Interesse
                    </button>
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </main>

      {activeMatch && (
        <div className={styles.modalOverlay}>
          <div className={styles.modal}>
            <div className={styles.matchBadge}>Match! 🤝</div>
            <h2 className={styles.modalTitle}>Interesse Mútuo!</h2>
            <p className={styles.modalText}>
              A empresa <strong>{activeMatch.company_name}</strong> também curtiu seu perfil para a vaga <strong>{activeMatch.title}</strong>!
            </p>
            <div className={styles.modalVisuals}>
              {user.avatar_url ? (
                <img src={user.avatar_url} alt="candidato" className={styles.modalAvatar} />
              ) : (
                <div className={styles.modalAvatarPlaceholder}>{user.first_name[0]}</div>
              )}
              <span className={styles.heartPulse}>❤️</span>
              <div className={styles.companyLogoPlaceholder}>
                {activeMatch.company_name?.[0] || '?'}
              </div>
            </div>
            <p className={styles.modalHelpText}>
              A equipe de recrutamento foi notificada e você entrou na fila ativa do processo seletivo.
            </p>
            <button className={styles.modalButton} onClick={() => setActiveMatch(null)}>
              Continuar Buscando
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
