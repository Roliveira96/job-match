'use client'

import { useState } from 'react'
import Link from 'next/link'
import MatchSimulator from '@/components/MatchSimulator/MatchSimulator'
import { useAuth } from '@/context/AuthContext'
import LinkedInFeed from '@/components/LinkedInFeed/LinkedInFeed'
import styles from './landing.module.scss'

interface FeaturedJob {
  title: string
  company: string
  salary: string
  model: string
  techs: string[]
  matchMock: number
  logoInitials: string
}

const FEATURED_JOBS: FeaturedJob[] = [
  {
    title: 'Senior Go Developer',
    company: 'FintechOne',
    salary: 'R$ 14.000 - R$ 18.000',
    model: 'Remoto',
    techs: ['Go', 'Redis', 'PostgreSQL'],
    matchMock: 96,
    logoInitials: 'F'
  },
  {
    title: 'Frontend Engineer (React/Next)',
    company: 'DesignStudio',
    salary: 'R$ 10.000 - R$ 13.000',
    model: 'Híbrido (SP)',
    techs: ['React', 'Next.js', 'TypeScript'],
    matchMock: 88,
    logoInitials: 'D'
  },
  {
    title: 'Cloud DevOps Engineer',
    company: 'CloudScale',
    salary: 'R$ 15.000 - R$ 19.000',
    model: 'Remoto',
    techs: ['Docker', 'NATS', 'Go'],
    matchMock: 92,
    logoInitials: 'C'
  }
]

export default function LandingPage() {
  const [searchTerm, setSearchTerm] = useState('')
  const { user, loading } = useAuth()

  if (loading) {
    return (
      <div className="min-h-screen bg-[#05070C] flex items-center justify-center text-white">
        <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-blue-500"></div>
      </div>
    )
  }

  if (user) {
    return <LinkedInFeed />
  }

  const filteredJobs = FEATURED_JOBS.filter(job =>
    job.title.toLowerCase().includes(searchTerm.toLowerCase()) ||
    job.company.toLowerCase().includes(searchTerm.toLowerCase()) ||
    job.techs.some(t => t.toLowerCase().includes(searchTerm.toLowerCase()))
  )

  return (
    <div className={styles.wrapper}>
      {/* Glow Effects in Background */}
      <div className={styles.glowPurple}></div>
      <div className={styles.glowCyan}></div>
      <div className={styles.glowOrange}></div>

      {/* Navigation Header */}
      <header className={styles.navbar}>
        <div className={styles.navContainer}>
          <div className={styles.logo}>
            <div className={styles.logoCircle}></div>
            <span>💼 JobMatch</span>
          </div>

          <nav className={styles.navLinks}>
            <a href="#hero">Início</a>
            <a href="#como-funciona">Como Funciona</a>
            <a href="#vagas">Vagas em Destaque</a>
          </nav>

          <div className={styles.navActions}>
            <Link href="/auth/login" className={styles.loginBtn}>
              Entrar
            </Link>
            <Link href="/auth/register" className={styles.registerBtn}>
              Criar Conta
            </Link>
          </div>
        </div>
      </header>

      {/* Hero Section */}
      <section id="hero" className={styles.heroSection}>
        <div className={styles.heroContent}>
          <span className={styles.badge}>✨ A Evolução do Recrutamento</span>
          <h1 className={styles.heroTitle}>
            O Tinder de vagas de tecnologia com <span className={styles.gradient}>Experiência Líquida</span>
          </h1>
          <p className={styles.heroSubtitle}>
            Preencha seu histórico profissional uma única vez. Nosso algoritmo calcula o tempo real líquido de cada stack, deduplica overlaps de datas e te apresenta matches perfeitos.
          </p>

          <div className={styles.heroCTAs}>
            <Link href="/auth/register" className={styles.primaryCTA}>
              Começar Agora
            </Link>
            <a href="#como-funciona" className={styles.secondaryCTA}>
              Ver Como Funciona
            </a>
          </div>
        </div>

        {/* Reusable Interactive Match Simulator Component */}
        <MatchSimulator />
      </section>

      {/* Stats Section */}
      <section className={styles.statsSection}>
        <div className={styles.statsGrid}>
          <div className={styles.statCard}>
            <h2>70%</h2>
            <p>Redução no tempo de triagem</p>
          </div>
          <div className={styles.statCard}>
            <h2>24h</h2>
            <p>Média para primeiro match</p>
          </div>
          <div className={styles.statCard}>
            <h2>+50k</h2>
            <p>Matches realizados com sucesso</p>
          </div>
          <div className={styles.statCard}>
            <h2>100%</h2>
            <p>Deduplicação de hiato profissional</p>
          </div>
        </div>
      </section>

      {/* How it Works Section */}
      <section id="como-funciona" className={styles.featuresSection}>
        <div className={styles.sectionHeader}>
          <h2 className={styles.sectionTitle}>Como funciona o JobMatch?</h2>
          <p className={styles.sectionSubtitle}>Diga adeus ao envio caótico de PDFs e triagens manuais infinitas.</p>
        </div>

        <div className={styles.featuresGrid}>
          <div className={styles.featureCard}>
            <div className={styles.featureIconContainer}>
              <span className={styles.featureIcon}>⏱️</span>
            </div>
            <h3>Cálculo de Experiência Líquida</h3>
            <p>Calculamos apenas o tempo real de atuação com cada stack, ignorando hiatos e períodos concomitantes em múltiplos projetos.</p>
          </div>

          <div className={styles.featureCard}>
            <div className={styles.featureIconContainer}>
              <span className={styles.featureIcon}>⚡</span>
            </div>
            <h3>Filtro Síncrono Automatizado</h3>
            <p>O sistema cruza as vagas disponíveis no banco e determina em milissegundos quais atendem aos seus critérios de senioridade real.</p>
          </div>

          <div className={styles.featureCard}>
            <div className={styles.featureIconContainer}>
              <span className={styles.featureIcon}>🔥</span>
            </div>
            <h3>Interesse Mútuo Directo</h3>
            <p>Se houver interesse mútuo entre você e a empresa, o match é selado e um canal de comunicação direta é estabelecido imediatamente.</p>
          </div>
        </div>
      </section>

      {/* Featured Jobs Section */}
      <section id="vagas" className={styles.jobsSection}>
        <div className={styles.sectionHeader}>
          <h2 className={styles.sectionTitle}>Vagas em Destaque</h2>
          <p className={styles.sectionSubtitle}>Descubra algumas vagas disponíveis no protocolo.</p>
        </div>

        {/* Search Mockup */}
        <div className={styles.searchBar}>
          <div className={styles.searchIcon}>🔍</div>
          <input
            type="text"
            placeholder="Buscar por cargo, empresa ou stack (ex: Go, React...)"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
          />
        </div>

        <div className={styles.jobsGrid}>
          {filteredJobs.length === 0 ? (
            <div className={styles.noJobs}>Nenhuma vaga encontrada com esse termo.</div>
          ) : (
            filteredJobs.map((job, idx) => (
              <div key={idx} className={styles.jobCard}>
                <div className={styles.jobCardHeader}>
                  <div className={styles.companyLogo}>
                    {job.logoInitials}
                  </div>
                  <div className={styles.jobScore}>{job.matchMock}% Match</div>
                </div>

                <span className={styles.companyName}>{job.company}</span>
                <h3 className={styles.jobTitle}>{job.title}</h3>
                
                <div className={styles.jobMeta}>
                  <span className={styles.metaBadge}>{job.model}</span>
                  <span className={styles.metaSalary}>{job.salary}</span>
                </div>

                <div className={styles.techTags}>
                  {job.techs.map(t => (
                    <span key={t} className={styles.techBadge}>{t}</span>
                  ))}
                </div>

                <Link href="/auth/register" className={styles.applyBtn}>
                  Quero Fazer Match
                </Link>
              </div>
            ))
          )}
        </div>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerContainer}>
          <p>&copy; 2026 JobMatch. Todos os direitos reservados. Protocolo Open-Source.</p>
          <div className={styles.footerLinks}>
            <a href="#hero">Voltar ao topo</a>
            <a href="https://github.com" target="_blank" rel="noopener noreferrer">GitHub</a>
          </div>
        </div>
      </footer>
    </div>
  )
}
