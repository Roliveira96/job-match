'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import { useAuth } from '@/context/AuthContext'
import { getProfile, updateProfile, ProfileResponse, ExperiencePayload } from '@/services/profile'
import TechSelect from '@/components/TechSelect/TechSelect'
import styles from './settings.module.scss'

interface ExperienceFormItem {
  id: string // temporary client-side id for React keys
  company: string
  role: string
  start_date: string
  end_date: string
  isCurrent: boolean
  technologies: string[]
}

export default function SettingsPage() {
  const { user, loading: authLoading, logout } = useAuth()
  const router = useRouter()

  // Page states
  const [loadingProfile, setLoadingProfile] = useState(true)
  const [isSaving, setIsSaving] = useState(false)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)

  // Form states
  const [title, setTitle] = useState('')
  const [bio, setBio] = useState('')
  const [githubUrl, setGithubUrl] = useState('')
  const [linkedinUrl, setLinkedinUrl] = useState('')
  const [portfolioUrl, setPortfolioUrl] = useState('')
  const [experiences, setExperiences] = useState<ExperienceFormItem[]>([])
  const [liquidExperiences, setLiquidExperiences] = useState<Record<string, number>>({})

  // Redirect if not authenticated
  useEffect(() => {
    if (!authLoading && !user) {
      router.push('/auth/login')
    }
  }, [user, authLoading, router])

  // Load profile data
  useEffect(() => {
    if (user) {
      loadProfileData()
    }
  }, [user])

  async function loadProfileData() {
    try {
      setLoadingProfile(true)
      const data = await getProfile()
      
      if (data.profile) {
        setTitle(data.profile.title || '')
        setBio(data.profile.bio || '')
        setGithubUrl(data.profile.github_url || '')
        setLinkedinUrl(data.profile.linkedin_url || '')
        setPortfolioUrl(data.profile.portfolio_url || '')
      }

      if (data.experiences && data.experiences.length > 0) {
        const mapped = data.experiences.map((exp, index) => ({
          id: exp.id || `idx-${index}`,
          company: exp.company,
          role: exp.role,
          start_date: exp.start_date ? exp.start_date.substring(0, 10) : '',
          end_date: exp.end_date ? exp.end_date.substring(0, 10) : '',
          isCurrent: !exp.end_date,
          technologies: exp.technologies ? exp.technologies.map(t => t.name) : [],
        }))
        setExperiences(mapped)
      } else {
        setExperiences([])
      }

      setLiquidExperiences(data.liquid_experiences || {})
    } catch (err: any) {
      console.error('Failed to load profile:', err)
      setErrorMsg('Erro ao carregar dados do perfil.')
    } finally {
      setLoadingProfile(false)
    }
  }

  function handleAddExperience() {
    const newItem: ExperienceFormItem = {
      id: `new-${Date.now()}-${Math.random()}`,
      company: '',
      role: '',
      start_date: '',
      end_date: '',
      isCurrent: false,
      technologies: [],
    }
    setExperiences([newItem, ...experiences])
  }

  function handleRemoveExperience(id: string) {
    setExperiences(experiences.filter(exp => exp.id !== id))
  }

  function handleExpChange(id: string, field: keyof ExperienceFormItem, value: any) {
    setExperiences(
      experiences.map(exp => {
        if (exp.id !== id) return exp
        
        const updated = { ...exp, [field]: value }
        
        // If set to current, clear the end date value
        if (field === 'isCurrent' && value === true) {
          updated.end_date = ''
        }
        
        return updated
      })
    )
  }

  async function handleSave(e: React.FormEvent) {
    e.preventDefault()
    setIsSaving(true)
    setSuccessMsg(null)
    setErrorMsg(null)

    // Form validations
    if (!title.trim()) {
      setErrorMsg('Título profissional é obrigatório.')
      setIsSaving(false)
      return
    }

    // Experience validations
    for (const exp of experiences) {
      if (!exp.company.trim() || !exp.role.trim()) {
        setErrorMsg('Preencha a Empresa e o Cargo de todas as experiências.')
        setIsSaving(false)
        return
      }
      if (!exp.start_date) {
        setErrorMsg('Preencha a Data de Início de todas as experiências.')
        setIsSaving(false)
        return
      }
      if (!exp.isCurrent && !exp.end_date) {
        setErrorMsg('Selecione a Data de Término ou marque como "Trabalho atual".')
        setIsSaving(false)
        return
      }
      if (!exp.isCurrent && exp.end_date && new Date(exp.end_date) < new Date(exp.start_date)) {
        setErrorMsg(`Na empresa ${exp.company}, a data de término não pode ser anterior à data de início.`)
        setIsSaving(false)
        return
      }
      if (exp.technologies.length === 0) {
        setErrorMsg(`Selecione ao menos uma tecnologia para a experiência na empresa ${exp.company}.`)
        setIsSaving(false)
        return
      }
    }

    try {
      const payloadExperiences: ExperiencePayload[] = experiences.map(exp => ({
        company: exp.company,
        role: exp.role,
        start_date: `${exp.start_date}T00:00:00Z`,
        end_date: exp.isCurrent ? null : `${exp.end_date}T00:00:00Z`,
        technologies: exp.technologies,
      }))

      const response = await updateProfile({
        bio,
        title,
        github_url: githubUrl,
        linkedin_url: linkedinUrl,
        portfolio_url: portfolioUrl,
        experiences: payloadExperiences,
      })

      setSuccessMsg('Perfil atualizado com sucesso!')
      
      // Update local states with response
      setLiquidExperiences(response.liquid_experiences || {})
      
      // Reload mappings to ensure IDs align
      if (response.experiences) {
        const mapped = response.experiences.map((exp, index) => ({
          id: exp.id || `idx-${index}`,
          company: exp.company,
          role: exp.role,
          start_date: exp.start_date ? exp.start_date.substring(0, 10) : '',
          end_date: exp.end_date ? exp.end_date.substring(0, 10) : '',
          isCurrent: !exp.end_date,
          technologies: exp.technologies ? exp.technologies.map(t => t.name) : [],
        }))
        setExperiences(mapped)
      }
    } catch (err: any) {
      console.error('Failed to save profile:', err)
      setErrorMsg(err.response?.data?.detail ?? 'Falha ao salvar as alterações do perfil.')
    } finally {
      setIsSaving(false)
    }
  }

  // Format liquid months to string
  function formatExperience(months: number): string {
    const years = Math.floor(months / 12)
    const remainingMonths = Math.round(months % 12)
    
    const parts = []
    if (years > 0) {
      parts.push(`${years} ${years === 1 ? 'ano' : 'anos'}`)
    }
    if (remainingMonths > 0 || years === 0) {
      parts.push(`${remainingMonths} ${remainingMonths === 1 ? 'mês' : 'meses'}`)
    }
    
    return parts.join(' e ')
  }

  if (authLoading || loadingProfile) {
    return (
      <div className={styles.loadingContainer}>
        <div className={styles.spinner}></div>
        <p>Carregando perfil...</p>
      </div>
    )
  }

  if (!user) return null

  return (
    <div className={styles.layout}>
      {/* Top Header Bar */}
      <header className={styles.header}>
        <div className={styles.headerContainer}>
          <div className={styles.userInfo}>
            {user.avatar_url ? (
              <img src={user.avatar_url} alt="avatar" className={styles.avatar} />
            ) : (
              <div className={styles.avatarPlaceholder}>{user.first_name[0]}</div>
            )}
            <div>
              <h2 className={styles.userName}>{user.first_name} {user.last_name}</h2>
              <p className={styles.userEmail}>{user.email}</p>
            </div>
          </div>

          <nav className={styles.nav}>
            <Link href="/app/profile/settings" className={styles.navLinkActive}>Meu Perfil</Link>
            <Link href="/app/jobs" className={styles.navLink}>Vagas & Matches</Link>
            <Link href="/app/company" className={styles.navLink}>Minha Empresa</Link>
          </nav>

          <button className={styles.logoutBtn} onClick={logout}>
            Sair da Conta
          </button>
        </div>
      </header>

      {/* Main Content Area */}
      <main className={styles.main}>
        <div className={styles.pageTitleArea}>
          <h1 className={styles.pageTitle}>Configurações de Perfil</h1>
          <p className={styles.pageSubtitle}>Gerencie suas informações profissionais e histórico de carreira</p>
        </div>

        {successMsg && <div className={styles.successBanner}>{successMsg}</div>}
        {errorMsg && <div className={styles.errorBanner}>{errorMsg}</div>}

        <form onSubmit={handleSave} className={styles.grid}>
          {/* Left Column: General Info & Liquid Experience */}
          <div className={styles.leftCol}>
            <div className={styles.sectionCard}>
              <h3 className={styles.sectionTitle}>Sobre Você</h3>
              
              <div className={styles.field}>
                <label>Título Profissional</label>
                <input
                  type="text"
                  placeholder="Ex: Engenheiro de Software Senior / Tech Lead"
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                />
              </div>

              <div className={styles.field}>
                <label>Biografia (Bio)</label>
                <textarea
                  rows={5}
                  placeholder="Conte um pouco sobre sua carreira, foco técnico e realizações..."
                  value={bio}
                  onChange={(e) => setBio(e.target.value)}
                />
              </div>
            </div>

            <div className={styles.sectionCard}>
              <h3 className={styles.sectionTitle}>Links Profissionais</h3>
              
              <div className={styles.field}>
                <label>GitHub URL</label>
                <input
                  type="url"
                  placeholder="https://github.com/usuario"
                  value={githubUrl}
                  onChange={(e) => setGithubUrl(e.target.value)}
                />
              </div>

              <div className={styles.field}>
                <label>LinkedIn URL</label>
                <input
                  type="url"
                  placeholder="https://linkedin.com/in/usuario"
                  value={linkedinUrl}
                  onChange={(e) => setLinkedinUrl(e.target.value)}
                />
              </div>

              <div className={styles.field}>
                <label>Portfolio Pessoal</label>
                <input
                  type="url"
                  placeholder="https://meusite.com"
                  value={portfolioUrl}
                  onChange={(e) => setPortfolioUrl(e.target.value)}
                />
              </div>
            </div>

            {/* Liquid Experience Panel */}
            {Object.keys(liquidExperiences).length > 0 && (
              <div className={styles.sectionCard}>
                <h3 className={styles.sectionTitle}>Tempo Líquido de Experiência</h3>
                <p className={styles.helperText}>
                  Tempo total real de dedicação de cada stack, deduplicando overlaps de datas automaticamente.
                </p>
                <div className={styles.techStats}>
                  {Object.entries(liquidExperiences).map(([tech, months]) => (
                    <div key={tech} className={styles.statRow}>
                      <span className={styles.techBadge}>{tech}</span>
                      <span className={styles.techDuration}>{formatExperience(months)}</span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>

          {/* Right Column: Experience History */}
          <div className={styles.rightCol}>
            <div className={styles.experienceHeader}>
              <h3 className={styles.sectionTitle}>Histórico Profissional</h3>
              <button
                type="button"
                className={styles.addExpBtn}
                onClick={handleAddExperience}
              >
                + Adicionar Experiência
              </button>
            </div>

            {experiences.length === 0 ? (
              <div className={styles.emptyState}>
                <p>Nenhuma experiência profissional cadastrada.</p>
                <p className={styles.helperText}>Adicione suas experiências para calcular seu tempo de stack.</p>
              </div>
            ) : (
              <div className={styles.experienceList}>
                {experiences.map((exp) => (
                  <div key={exp.id} className={styles.expCard}>
                    <div className={styles.expCardHeader}>
                      <h4>Dados da Experiência</h4>
                      <button
                        type="button"
                        className={styles.removeExpBtn}
                        onClick={() => handleRemoveExperience(exp.id)}
                      >
                        Remover
                      </button>
                    </div>

                    <div className={styles.expGrid}>
                      <div className={styles.field}>
                        <label>Empresa</label>
                        <input
                          type="text"
                          placeholder="Ex: Google"
                          value={exp.company}
                          onChange={(e) => handleExpChange(exp.id, 'company', e.target.value)}
                        />
                      </div>

                      <div className={styles.field}>
                        <label>Cargo</label>
                        <input
                          type="text"
                          placeholder="Ex: Desenvolvedor Go"
                          value={exp.role}
                          onChange={(e) => handleExpChange(exp.id, 'role', e.target.value)}
                        />
                      </div>

                      <div className={styles.field}>
                        <label>Data de Início</label>
                        <input
                          type="date"
                          value={exp.start_date}
                          onChange={(e) => handleExpChange(exp.id, 'start_date', e.target.value)}
                        />
                      </div>

                      <div className={styles.field}>
                        <label>Data de Término</label>
                        <input
                          type="date"
                          value={exp.end_date}
                          disabled={exp.isCurrent}
                          onChange={(e) => handleExpChange(exp.id, 'end_date', e.target.value)}
                        />
                        <div className={styles.checkboxField}>
                          <input
                            type="checkbox"
                            id={`current-${exp.id}`}
                            checked={exp.isCurrent}
                            onChange={(e) => handleExpChange(exp.id, 'isCurrent', e.target.checked)}
                          />
                          <label htmlFor={`current-${exp.id}`}>Trabalho atual</label>
                        </div>
                      </div>
                    </div>

                    <div className={styles.field} style={{ marginTop: 'var(--space-2)' }}>
                      <label>Tecnologias Utilizadas</label>
                      <TechSelect
                        selected={exp.technologies}
                        onChange={(selected) => handleExpChange(exp.id, 'technologies', selected)}
                      />
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </form>

        {/* Global Save Action Bar */}
        <div className={styles.actionBar}>
          <button
            type="submit"
            onClick={handleSave}
            className={styles.saveBtn}
            disabled={isSaving}
          >
            {isSaving ? 'Salvando...' : 'Salvar Alterações'}
          </button>
        </div>
      </main>
    </div>
  )
}
