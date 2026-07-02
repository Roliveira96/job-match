'use client'

import { useState } from 'react'
import { CandidateCard } from '@/services/company'
import styles from './TinderJob.module.scss'

interface TinderJobProps {
  cards: CandidateCard[]
  onDecide: (card: CandidateCard, action: 'liked' | 'skipped') => Promise<void>
}

// Componente de avaliação estilo Tinder: a empresa desliza pelos perfis
// pré-selecionados na triagem, do mais compatível para o menos compatível.
export default function TinderJob({ cards, onDecide }: TinderJobProps) {
  const [index, setIndex] = useState(0)
  const [exiting, setExiting] = useState<'left' | 'right' | null>(null)
  const [busy, setBusy] = useState(false)

  const current = cards[index]
  const remaining = cards.length - index

  async function decide(action: 'liked' | 'skipped') {
    if (!current || busy) return
    setBusy(true)
    setExiting(action === 'liked' ? 'right' : 'left')

    try {
      await onDecide(current, action)
    } catch (err) {
      console.error('Decision failed:', err)
    }

    // Aguarda a animação de saída antes de trocar o card
    setTimeout(() => {
      setIndex(i => i + 1)
      setExiting(null)
      setBusy(false)
    }, 300)
  }

  function formatMonths(months: number): string {
    if (!months) return '—'
    const years = Math.floor(months / 12)
    const rest = Math.round(months % 12)
    const parts = []
    if (years > 0) parts.push(`${years}a`)
    if (rest > 0 || years === 0) parts.push(`${rest}m`)
    return parts.join(' ')
  }

  if (!current) {
    return (
      <div className={styles.emptyState}>
        <div className={styles.emptyIcon}>✅</div>
        <h3>Fila de triagem zerada!</h3>
        <p>
          Você avaliou todos os perfis compatíveis com esta vaga.
          Novos candidatos aparecerão aqui automaticamente quando passarem na triagem.
        </p>
      </div>
    )
  }

  const scoreClass =
    current.score >= 80 ? styles.scoreHigh :
    current.score >= 50 ? styles.scoreMedium : styles.scoreLow

  return (
    <div className={styles.container}>
      <p className={styles.counter}>
        {remaining} {remaining === 1 ? 'perfil na fila' : 'perfis na fila'}
      </p>

      <div className={styles.stack}>
        {/* Card fantasma atrás para dar profundidade à pilha */}
        {remaining > 1 && <div className={styles.ghostCard} />}

        <div
          className={`${styles.card} ${
            exiting === 'right' ? styles.exitRight : exiting === 'left' ? styles.exitLeft : ''
          }`}
        >
          <div className={`${styles.scoreBadge} ${scoreClass}`}>
            {current.score}% compatível
          </div>

          <div className={styles.cardHeader}>
            {current.avatar_url ? (
              <img src={current.avatar_url} alt="avatar" className={styles.avatar} />
            ) : (
              <div className={styles.avatarPlaceholder}>
                {current.first_name?.[0] || '?'}
              </div>
            )}
            <div>
              <h3 className={styles.candidateName}>
                {current.first_name} {current.last_name}
              </h3>
              {current.title && <p className={styles.candidateTitle}>{current.title}</p>}
            </div>
          </div>

          {current.bio && <p className={styles.bio}>{current.bio}</p>}

          <div className={styles.reqSection}>
            <h4 className={styles.reqSectionTitle}>Critérios da vaga × experiência líquida</h4>
            <div className={styles.reqList}>
              {current.requirements.map(req => (
                <div key={req.technology} className={styles.reqRow}>
                  <span className={styles.reqTech}>{req.technology}</span>
                  <span className={styles.reqCompare}>
                    exige {formatMonths(req.min_months)} · tem {formatMonths(req.candidate_months)}
                  </span>
                  <span className={req.met ? styles.reqMet : styles.reqUnmet}>
                    {req.met ? '✔' : '✘'}
                  </span>
                </div>
              ))}
            </div>
          </div>

          {Object.keys(current.liquid_experiences).length > 0 && (
            <div className={styles.stacksSection}>
              <h4 className={styles.reqSectionTitle}>Outras stacks do candidato</h4>
              <div className={styles.stackTags}>
                {Object.entries(current.liquid_experiences)
                  .sort(([, a], [, b]) => b - a)
                  .map(([tech, months]) => (
                    <span key={tech} className={styles.stackTag}>
                      {tech} · {formatMonths(months)}
                    </span>
                  ))}
              </div>
            </div>
          )}
        </div>
      </div>

      <div className={styles.actions}>
        <button
          type="button"
          className={styles.skipBtn}
          onClick={() => decide('skipped')}
          disabled={busy}
          aria-label="Descartar perfil"
        >
          ✘ Descartar
        </button>
        <button
          type="button"
          className={styles.likeBtn}
          onClick={() => decide('liked')}
          disabled={busy}
          aria-label="Curtir perfil"
        >
          ♥ Tenho Interesse
        </button>
      </div>
    </div>
  )
}
