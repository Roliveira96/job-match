'use client'

import { useState, useEffect } from 'react'
import Link from 'next/link'
import styles from './MatchSimulator.module.scss'

export interface SimulatorSkill {
  name: string
  requiredMonths: number
}

interface MockJob {
  id: string
  company: string
  title: string
  salary: string
  model: string
  requirements: SimulatorSkill[]
}

// Fictional candidate profile for the simulator comparison
const CANDIDATE_SKILLS: Record<string, number> = {
  'Go': 18,
  'React': 14,
  'TypeScript': 15,
  'PostgreSQL': 12,
  'Docker': 8,
  'Redis': 6,
  'NATS': 4,
  'Next.js': 8,
  'Python': 0,
  'Node.js': 10
}

const MOCK_JOBS_20: MockJob[] = [
  {
    id: 'sjob-1',
    company: 'TechCorp',
    title: 'Senior Go Developer',
    salary: 'R$ 14.000 - R$ 18.000',
    model: 'Remoto',
    requirements: [
      { name: 'Go', requiredMonths: 12 },
      { name: 'Docker', requiredMonths: 6 },
      { name: 'PostgreSQL', requiredMonths: 12 }
    ] // MATCH #1
  },
  {
    id: 'sjob-2',
    company: 'DesignStudio',
    title: 'Frontend Engineer (React)',
    salary: 'R$ 10.000 - R$ 13.000',
    model: 'Híbrido (SP)',
    requirements: [
      { name: 'React', requiredMonths: 24 },
      { name: 'TypeScript', requiredMonths: 12 },
      { name: 'Next.js', requiredMonths: 6 }
    ]
  },
  {
    id: 'sjob-3',
    company: 'FintechOne',
    title: 'Engenheiro Fullstack Core',
    salary: 'R$ 13.000 - R$ 16.000',
    model: 'Remoto',
    requirements: [
      { name: 'Go', requiredMonths: 12 },
      { name: 'React', requiredMonths: 6 },
      { name: 'PostgreSQL', requiredMonths: 12 }
    ] // MATCH #2
  },
  {
    id: 'sjob-4',
    company: 'CloudScale',
    title: 'Cloud DevOps Engineer',
    salary: 'R$ 15.000 - R$ 19.000',
    model: 'Remoto',
    requirements: [
      { name: 'Docker', requiredMonths: 24 },
      { name: 'NATS', requiredMonths: 6 }
    ]
  },
  {
    id: 'sjob-5',
    company: 'AppBuilders',
    title: 'Node.js Developer',
    salary: 'R$ 9.000 - R$ 12.000',
    model: 'Híbrido',
    requirements: [
      { name: 'Node.js', requiredMonths: 24 },
      { name: 'TypeScript', requiredMonths: 12 }
    ]
  },
  {
    id: 'sjob-6',
    company: 'DataFlow',
    title: 'Python Analyst',
    salary: 'R$ 10.000 - R$ 14.000',
    model: 'Remoto',
    requirements: [
      { name: 'Python', requiredMonths: 12 },
      { name: 'PostgreSQL', requiredMonths: 6 }
    ]
  },
  {
    id: 'sjob-7',
    company: 'PaySecure',
    title: 'Go Cryptography Engineer',
    salary: 'R$ 16.000 - R$ 20.000',
    model: 'Remoto',
    requirements: [
      { name: 'Go', requiredMonths: 24 },
      { name: 'Redis', requiredMonths: 6 }
    ]
  },
  {
    id: 'sjob-8',
    company: 'WebSolutions',
    title: 'React Intern',
    salary: 'R$ 3.000 - R$ 4.000',
    model: 'Presencial',
    requirements: [
      { name: 'React', requiredMonths: 24 }
    ]
  },
  {
    id: 'sjob-9',
    company: 'LogisticsIO',
    title: 'Backend Engineer (Go/Redis)',
    salary: 'R$ 11.000 - R$ 14.000',
    model: 'Remoto',
    requirements: [
      { name: 'Go', requiredMonths: 6 },
      { name: 'Redis', requiredMonths: 12 }
    ]
  },
  {
    id: 'sjob-10',
    company: 'MedTech',
    title: 'Next.js Frontend Lead',
    salary: 'R$ 14.000 - R$ 18.000',
    model: 'Híbrido',
    requirements: [
      { name: 'Next.js', requiredMonths: 12 },
      { name: 'React', requiredMonths: 12 },
      { name: 'TypeScript', requiredMonths: 12 }
    ]
  },
  {
    id: 'sjob-11',
    company: 'SafeVault',
    title: 'Database Architect',
    salary: 'R$ 15.000 - R$ 19.000',
    model: 'Remoto',
    requirements: [
      { name: 'PostgreSQL', requiredMonths: 24 }
    ]
  },
  {
    id: 'sjob-12',
    company: 'StreamingApp',
    title: 'Go Performance Dev',
    salary: 'R$ 14.000 - R$ 17.000',
    model: 'Remoto',
    requirements: [
      { name: 'Go', requiredMonths: 24 },
      { name: 'Docker', requiredMonths: 6 }
    ]
  },
  {
    id: 'sjob-13',
    company: 'SaaSFactory',
    title: 'TypeScript Fullstack Dev',
    salary: 'R$ 12.000 - R$ 15.000',
    model: 'Remoto',
    requirements: [
      { name: 'TypeScript', requiredMonths: 24 },
      { name: 'Node.js', requiredMonths: 6 }
    ]
  },
  {
    id: 'sjob-14',
    company: 'EduLearn',
    title: 'React Native Mobile Developer',
    salary: 'R$ 11.000 - R$ 14.000',
    model: 'Híbrido',
    requirements: [
      { name: 'React', requiredMonths: 24 },
      { name: 'TypeScript', requiredMonths: 12 }
    ]
  },
  {
    id: 'sjob-15',
    company: 'NATSInfrastructure',
    title: 'Messaging Systems Engineer',
    salary: 'R$ 17.000 - R$ 22.000',
    model: 'Remoto',
    requirements: [
      { name: 'NATS', requiredMonths: 12 },
      { name: 'Docker', requiredMonths: 12 }
    ]
  },
  {
    id: 'sjob-16',
    company: 'RetailHub',
    title: 'Database Dev (Postgres/Redis)',
    salary: 'R$ 9.000 - R$ 12.000',
    model: 'Híbrido',
    requirements: [
      { name: 'PostgreSQL', requiredMonths: 6 },
      { name: 'Redis', requiredMonths: 12 }
    ]
  },
  {
    id: 'sjob-17',
    company: 'FastDelivery',
    title: 'Go Platform Engineer',
    salary: 'R$ 13.000 - R$ 16.000',
    model: 'Remoto',
    requirements: [
      { name: 'Go', requiredMonths: 12 },
      { name: 'Docker', requiredMonths: 12 }
    ]
  },
  {
    id: 'sjob-18',
    company: 'WebDevCo',
    title: 'React & TS Creator',
    salary: 'R$ 8.000 - R$ 11.000',
    model: 'Remoto',
    requirements: [
      { name: 'React', requiredMonths: 12 },
      { name: 'TypeScript', requiredMonths: 24 }
    ]
  },
  {
    id: 'sjob-19',
    company: 'CyberSecurityInc',
    title: 'SecOps Infrastructure Dev',
    salary: 'R$ 16.000 - R$ 21.000',
    model: 'Remoto',
    requirements: [
      { name: 'Docker', requiredMonths: 12 },
      { name: 'Go', requiredMonths: 12 }
    ]
  },
  {
    id: 'sjob-20',
    company: 'SmartFinance',
    title: 'Go Backend Developer',
    salary: 'R$ 6.500 - R$ 8.500',
    model: 'Híbrido',
    requirements: [
      { name: 'Go', requiredMonths: 12 }
    ] // MATCH #3
  }
]

interface SwiperCardProps {
  job: MockJob
  actionState: 'idle' | 'liked' | 'disliked'
  getMatchPercentage: (job: MockJob) => number
  checkSkill: (name: string, requiredMonths: number) => { met: boolean; candidateMonths: number }
  handleLike: () => void
  handleDislike: () => void
}

function SwiperCard({ job, actionState, getMatchPercentage, checkSkill, handleLike, handleDislike }: SwiperCardProps) {
  const [active, setActive] = useState(false)

  // Trigger standard transition animation immediately after mount
  useEffect(() => {
    const timer = setTimeout(() => {
      setActive(true)
    }, 20)
    return () => clearTimeout(timer)
  }, [])

  const matchPercentage = getMatchPercentage(job)

  return (
    <div 
      className={`${styles.swiperCard} ${active ? styles.active : ''} ${actionState !== 'idle' ? styles[actionState] : ''}`}
    >
      {/* Match Score Capsule */}
      <div className={`${styles.matchScore} ${matchPercentage === 100 ? styles.scoreHigh : styles.scoreLow}`}>
        {matchPercentage}% Compatível
      </div>

      <div className={styles.cardHeader}>
        <div className={styles.companyBadge}>{job.company[0]}</div>
        <div>
          <span className={styles.companyName}>{job.company}</span>
          <h3 className={styles.jobTitle}>{job.title}</h3>
        </div>
      </div>

      <div className={styles.jobDetails}>
        <span className={styles.detailBadge}>{job.model}</span>
        <span className={styles.detailBadge}>{job.salary}</span>
      </div>

      {/* Stacks comparison */}
      <div className={styles.stacksSection}>
        <h4>Requisitos de Stack vs. Suas Competências</h4>
        <div className={styles.stackList}>
          {job.requirements.map(req => {
            const check = checkSkill(req.name, req.requiredMonths)
            return (
              <div key={req.name} className={styles.stackRow}>
                <span className={styles.stackName}>{req.name}</span>
                <div className={styles.stackComparison}>
                  <span className={styles.durationLabel}>
                    Exigido: {req.requiredMonths}m | Você tem: {check.candidateMonths}m
                  </span>
                  <span className={check.met ? styles.metIcon : styles.unmetIcon}>
                    {check.met ? '✔ Adequado' : '✘ Insuficiente'}
                  </span>
                </div>
              </div>
            )
          })}
        </div>
      </div>

      {/* Swiper Controls */}
      {actionState === 'idle' && (
        <div className={styles.controls}>
          <button
            type="button"
            className={styles.dislikeButton}
            onClick={handleDislike}
            title="Ignorar vaga"
          >
            ✕
          </button>
          <button
            type="button"
            className={styles.likeButton}
            onClick={handleLike}
            title="Demonstrar interesse"
          >
            ❤️
          </button>
        </div>
      )}
    </div>
  )
}

export default function MatchSimulator() {
  const [currentIndex, setCurrentIndex] = useState(0)
  const [actionState, setActionState] = useState<'idle' | 'liked' | 'disliked'>('idle')
  const [showMatchOverlay, setShowMatchOverlay] = useState(false)
  const [matchCount, setMatchCount] = useState(0)

  const currentJob = MOCK_JOBS_20[currentIndex]
  const isFinished = currentIndex >= MOCK_JOBS_20.length

  // Calculate matching status for a skill
  function checkSkill(name: string, requiredMonths: number) {
    const candidateMonths = CANDIDATE_SKILLS[name] || 0
    return {
      met: candidateMonths >= requiredMonths,
      candidateMonths
    }
  }

  // Calculate match percentage
  function getMatchPercentage(job: MockJob): number {
    if (!job || job.requirements.length === 0) return 100
    let metCount = 0
    for (const req of job.requirements) {
      if (checkSkill(req.name, req.requiredMonths).met) {
        metCount++
      }
    }
    return Math.round((metCount / job.requirements.length) * 100)
  }

  function handleLike() {
    if (isFinished) return
    setActionState('liked')
    
    const percentage = getMatchPercentage(currentJob)
    if (percentage === 100) {
      setMatchCount(prev => prev + 1)
      setTimeout(() => {
        setShowMatchOverlay(true)
      }, 300)
    } else {
      setTimeout(() => {
        advanceToNext()
      }, 400)
    }
  }

  function handleDislike() {
    if (isFinished) return
    setActionState('disliked')
    setTimeout(() => {
      advanceToNext()
    }, 400)
  }

  function advanceToNext() {
    setActionState('idle')
    setShowMatchOverlay(false)
    setCurrentIndex(prev => prev + 1)
  }

  function resetSimulator() {
    setCurrentIndex(0)
    setActionState('idle')
    setShowMatchOverlay(false)
    setMatchCount(0)
  }

  return (
    <div className={styles.simulatorContainer}>
      {/* Disclaimer Header */}
      <div className={styles.disclaimerHeader}>
        <span className={styles.warningIcon}>💡</span>
        <div>
          <strong>Simulador Interativo ({currentIndex + 1}/20 Vagas)</strong>
          <p>Seus tempos de stack são fixados em: Go (18m), React (14m), TS (15m), Docker (8m)...</p>
        </div>
      </div>

      <div className={styles.cardFrame}>
        {!isFinished ? (
          <>
            {/* 1. Back Card (Next Job) - Pre-rendered underneath the active card */}
            {currentIndex + 1 < MOCK_JOBS_20.length && (
              <div className={`${styles.swiperCard} ${styles.backCard}`}>
                <div className={`${styles.matchScore} ${getMatchPercentage(MOCK_JOBS_20[currentIndex + 1]) === 100 ? styles.scoreHigh : styles.scoreLow}`}>
                  {getMatchPercentage(MOCK_JOBS_20[currentIndex + 1])}% Compatível
                </div>

                <div className={styles.cardHeader}>
                  <div className={styles.companyBadge}>{MOCK_JOBS_20[currentIndex + 1].company[0]}</div>
                  <div>
                    <span className={styles.companyName}>{MOCK_JOBS_20[currentIndex + 1].company}</span>
                    <h3 className={styles.jobTitle}>{MOCK_JOBS_20[currentIndex + 1].title}</h3>
                  </div>
                </div>

                <div className={styles.jobDetails}>
                  <span className={styles.detailBadge}>{MOCK_JOBS_20[currentIndex + 1].model}</span>
                  <span className={styles.detailBadge}>{MOCK_JOBS_20[currentIndex + 1].salary}</span>
                </div>

                <div className={styles.stacksSection}>
                  <h4>Requisitos de Stack vs. Suas Competências</h4>
                  <div className={styles.stackList}>
                    {MOCK_JOBS_20[currentIndex + 1].requirements.map(req => {
                      const check = checkSkill(req.name, req.requiredMonths)
                      return (
                        <div key={req.name} className={styles.stackRow}>
                          <span className={styles.stackName}>{req.name}</span>
                          <div className={styles.stackComparison}>
                            <span className={styles.durationLabel}>
                              Exigido: {req.requiredMonths}m | Você tem: {check.candidateMonths}m
                            </span>
                            <span className={check.met ? styles.metIcon : styles.unmetIcon}>
                              {check.met ? '✔ Adequado' : '✘ Insuficiente'}
                            </span>
                          </div>
                        </div>
                      )
                    })}
                  </div>
                </div>
              </div>
            )}

            {/* 2. Active Card - Top Card with Swiping Actions */}
            {currentJob && (
              <SwiperCard
                key={currentIndex}
                job={currentJob}
                actionState={actionState}
                getMatchPercentage={getMatchPercentage}
                checkSkill={checkSkill}
                handleLike={handleLike}
                handleDislike={handleDislike}
              />
            )}

            {/* Match Animation Overlay */}
            {showMatchOverlay && currentJob && (
              <div className={styles.matchOverlay}>
                {/* Confetti Explosion Particles */}
                <div className={`${styles.confetti} ${styles.c1}`}></div>
                <div className={`${styles.confetti} ${styles.c2}`}></div>
                <div className={`${styles.confetti} ${styles.c3}`}></div>
                <div className={`${styles.confetti} ${styles.c4}`}></div>
                <div className={`${styles.confetti} ${styles.c5}`}></div>
                <div className={`${styles.confetti} ${styles.c6}`}></div>
                <div className={`${styles.confetti} ${styles.c7}`}></div>
                <div className={`${styles.confetti} ${styles.c8}`}></div>

                <span className={styles.overlayClose} onClick={advanceToNext}>&times;</span>
                <div className={styles.successEmoji}>🤝</div>
                <h3 className={styles.matchTitle}>DEU MATCH!</h3>
                <p className={styles.matchDesc}>
                  A empresa <strong>{currentJob.company}</strong> deu compatibilidade com seu currículo para a vaga de <strong>{currentJob.title}</strong>!
                </p>
                
                <div className={styles.visualLink}>
                  <div className={styles.candidateAvatar}>L</div>
                  <span className={styles.pulseHeart}>❤️</span>
                  <div className={styles.companyAvatar}>{currentJob.company[0]}</div>
                </div>

                <p className={styles.modalFootnote}>
                  No ambiente real, isso abriria um canal de chat privado com o recrutador.
                </p>

                <button type="button" className={styles.resetButton} onClick={advanceToNext}>
                  Continuar Buscando
                </button>
              </div>
            )}
          </>
        ) : (
          /* Finished State Card */
          <div className={styles.finishedCard}>
            <div className={styles.finishedEmoji}>✨</div>
            <h3>Gostou da Experiência?</h3>
            <p className={styles.finishedText}>
              Você revisou as 20 vagas de demonstração e obteve <strong>{matchCount} matches</strong> bem-sucedidos!
            </p>
            <p className={styles.finishedSubText}>
              Crie sua conta agora mesmo para cadastrar suas próprias experiências de trabalho e ser avaliado de forma síncrona por centenas de empresas parceiras!
            </p>
            <div className={styles.finishedActions}>
              <Link href="/auth/register" className={styles.finishedRegisterBtn}>
                Criar Conta Grátis
              </Link>
              <button type="button" className={styles.finishedResetBtn} onClick={resetSimulator}>
                Reiniciar Simulação
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
