'use client'

import { useEffect, useState } from 'react'
import { useParams, useRouter } from 'next/navigation'
import Link from 'next/link'
import { useAuth } from '@/context/AuthContext'
import AppHeader from '@/components/AppHeader/AppHeader'
import TinderJob from '@/components/TinderJob/TinderJob'
import {
  CandidateCard,
  Funnel,
  Job,
  decideCandidate,
  getJob,
  getJobFunnel,
  getJobQueue,
} from '@/services/company'
import styles from './funnel.module.scss'

type Tab = 'tinder' | 'funnel'

const STAGE_LABELS: { key: keyof Funnel; label: string; hint: string }[] = [
  { key: 'screening', label: 'Triagem (Prematch)', hint: 'Aprovados na varredura automática' },
  { key: 'liked', label: 'Interesse da Empresa', hint: 'Aguardando o candidato' },
  { key: 'matched', label: 'Match Mútuo', hint: 'Fila ativa de recrutamento' },
  { key: 'rejected', label: 'Descartados', hint: 'Fora do processo' },
]

export default function JobFunnelPage() {
  const { user, loading: authLoading } = useAuth()
  const router = useRouter()
  const params = useParams<{ id: string }>()
  const jobId = params.id

  const [loading, setLoading] = useState(true)
  const [job, setJob] = useState<Job | null>(null)
  const [queue, setQueue] = useState<CandidateCard[]>([])
  const [funnel, setFunnel] = useState<Funnel | null>(null)
  const [tab, setTab] = useState<Tab>('tinder')
  const [matchName, setMatchName] = useState<string | null>(null)

  useEffect(() => {
    if (!authLoading && !user) {
      router.push('/auth/login')
    }
  }, [user, authLoading, router])

  useEffect(() => {
    if (user && jobId) {
      loadAll()
    }
  }, [user, jobId])

  async function loadAll() {
    try {
      setLoading(true)
      const [jobData, queueData, funnelData] = await Promise.all([
        getJob(jobId),
        getJobQueue(jobId),
        getJobFunnel(jobId),
      ])
      setJob(jobData)
      setQueue(queueData)
      setFunnel(funnelData)
    } catch (err) {
      console.error('Failed to load funnel:', err)
    } finally {
      setLoading(false)
    }
  }

  async function handleDecision(card: CandidateCard, action: 'liked' | 'skipped') {
    const result = await decideCandidate(jobId, card.user_id, action)
    if (result.matched) {
      setMatchName(`${card.first_name} ${card.last_name}`)
    }
    // Atualiza o funil em segundo plano sem travar a animação do swipe
    getJobFunnel(jobId).then(setFunnel).catch(() => {})
  }

  if (authLoading || loading) {
    return (
      <div className={styles.loadingContainer}>
        <div className={styles.spinner}></div>
        <p>Montando o funil da vaga...</p>
      </div>
    )
  }

  if (!user) return null

  if (!job) {
    return (
      <div className={styles.layout}>
        <AppHeader />
        <main className={styles.main}>
          <div className={styles.emptyState}>
            <h3>Vaga não encontrada</h3>
            <Link href="/app/company/jobs" className={styles.backLink}>← Voltar ao painel</Link>
          </div>
        </main>
      </div>
    )
  }

  return (
    <div className={styles.layout}>
      <AppHeader />

      <main className={styles.main}>
        <Link href="/app/company/jobs" className={styles.backLink}>← Painel de Vagas</Link>

        <div className={styles.pageTitleArea}>
          <h1 className={styles.pageTitle}>{job.title}</h1>
          <p className={styles.pageSubtitle}>
            Avalie os perfis pré-selecionados pela triagem e acompanhe o funil até o match mútuo.
          </p>
        </div>

        <div className={styles.tabs}>
          <button
            className={tab === 'tinder' ? styles.tabActive : styles.tab}
            onClick={() => setTab('tinder')}
          >
            TinderJob ({queue.length})
          </button>
          <button
            className={tab === 'funnel' ? styles.tabActive : styles.tab}
            onClick={() => setTab('funnel')}
          >
            Funil Completo
          </button>
        </div>

        {tab === 'tinder' && (
          <TinderJob cards={queue} onDecide={handleDecision} />
        )}

        {tab === 'funnel' && funnel && (
          <div className={styles.funnelGrid}>
            {STAGE_LABELS.map(stage => {
              const cards = funnel[stage.key]
              return (
                <div key={stage.key} className={styles.funnelColumn}>
                  <div className={styles.columnHeader}>
                    <h3 className={styles.columnTitle}>{stage.label}</h3>
                    <span className={styles.columnCount}>{cards.length}</span>
                  </div>
                  <p className={styles.columnHint}>{stage.hint}</p>

                  <div className={styles.columnCards}>
                    {cards.length === 0 ? (
                      <p className={styles.columnEmpty}>Nenhum perfil aqui.</p>
                    ) : (
                      cards.map(card => (
                        <div key={card.user_id} className={styles.miniCard}>
                          {card.avatar_url ? (
                            <img src={card.avatar_url} alt="avatar" className={styles.miniAvatar} />
                          ) : (
                            <div className={styles.miniAvatarPlaceholder}>
                              {card.first_name?.[0] || '?'}
                            </div>
                          )}
                          <div className={styles.miniInfo}>
                            <span className={styles.miniName}>
                              {card.first_name} {card.last_name}
                            </span>
                            {card.title && <span className={styles.miniTitle}>{card.title}</span>}
                          </div>
                          <span className={styles.miniScore}>{card.score}%</span>
                        </div>
                      ))
                    )}
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </main>

      {matchName && (
        <div className={styles.modalOverlay}>
          <div className={styles.modal}>
            <div className={styles.matchBadge}>Match! 🤝</div>
            <h2 className={styles.modalTitle}>Interesse Mútuo!</h2>
            <p className={styles.modalText}>
              <strong>{matchName}</strong> também demonstrou interesse na vaga{' '}
              <strong>{job.title}</strong>. O candidato entrou na fila ativa de recrutamento.
            </p>
            <button className={styles.modalButton} onClick={() => setMatchName(null)}>
              Continuar Avaliando
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
