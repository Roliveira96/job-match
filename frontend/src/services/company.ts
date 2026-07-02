import { api } from './auth'

export interface CompanyPayload {
  name: string
  description: string
  website_url: string
  logo_url?: string
}

export interface Company {
  id: string
  owner_user_id: string
  name: string
  description: string
  website_url: string
  logo_url: string
  created_at: string
  updated_at: string
}

export type WorkModel = 'remote' | 'hybrid' | 'onsite'
export type JobStatus = 'draft' | 'published' | 'closed'

export interface JobRequirementPayload {
  technology: string
  min_months: number
}

export interface JobPayload {
  title: string
  description: string
  work_model: WorkModel
  salary_min: number
  salary_max: number
  requirements: JobRequirementPayload[]
}

export interface JobRequirement {
  job_id: string
  technology_id: string
  min_months: number
  technology: { id: string; name: string }
}

export interface Job {
  id: string
  company_id: string
  title: string
  description: string
  work_model: WorkModel
  salary_min: number
  salary_max: number
  status: JobStatus
  requirements: JobRequirement[]
  created_at: string
  updated_at: string
}

export interface RequirementCheck {
  technology: string
  min_months: number
  candidate_months: number
  met: boolean
}

// Perfil exibido no componente de swipe (TinderJob) e no funil.
export interface CandidateCard {
  user_id: string
  first_name: string
  last_name: string
  avatar_url: string
  title: string
  bio: string
  score: number
  status: string
  company_action: string
  candidate_action: string
  liquid_experiences: Record<string, number>
  requirements: RequirementCheck[]
}

export interface Funnel {
  screening: CandidateCard[]
  liked: CandidateCard[]
  matched: CandidateCard[]
  rejected: CandidateCard[]
}

export interface DecisionResult {
  match: {
    id: string
    job_id: string
    user_id: string
    score: number
    status: string
    company_action: string
    candidate_action: string
  }
  matched: boolean
}

// --- Empresa ---

export async function createCompany(payload: CompanyPayload): Promise<Company> {
  const { data } = await api.post<Company>('/company', payload)
  return data
}

export async function getMyCompany(): Promise<Company> {
  const { data } = await api.get<Company>('/company')
  return data
}

export async function updateCompany(payload: CompanyPayload): Promise<Company> {
  const { data } = await api.put<Company>('/company', payload)
  return data
}

// --- Vagas ---

export async function createJob(payload: JobPayload): Promise<Job> {
  const { data } = await api.post<Job>('/company/jobs', payload)
  return data
}

export async function listJobs(): Promise<Job[]> {
  const { data } = await api.get<Job[]>('/company/jobs')
  return data
}

export async function getJob(jobId: string): Promise<Job> {
  const { data } = await api.get<Job>(`/company/jobs/${jobId}`)
  return data
}

export async function updateJob(jobId: string, payload: JobPayload): Promise<Job> {
  const { data } = await api.put<Job>(`/company/jobs/${jobId}`, payload)
  return data
}

export async function publishJob(jobId: string): Promise<Job> {
  const { data } = await api.post<Job>(`/company/jobs/${jobId}/publish`)
  return data
}

export async function closeJob(jobId: string): Promise<Job> {
  const { data } = await api.post<Job>(`/company/jobs/${jobId}/close`)
  return data
}

// --- Funil / TinderJob ---

export async function getJobQueue(jobId: string): Promise<CandidateCard[]> {
  const { data } = await api.get<CandidateCard[]>(`/company/jobs/${jobId}/queue`)
  return data
}

export async function getJobFunnel(jobId: string): Promise<Funnel> {
  const { data } = await api.get<Funnel>(`/company/jobs/${jobId}/funnel`)
  return data
}

export async function decideCandidate(
  jobId: string,
  userId: string,
  action: 'liked' | 'skipped'
): Promise<DecisionResult> {
  const { data } = await api.post<DecisionResult>(
    `/company/jobs/${jobId}/candidates/${userId}/decision`,
    { action }
  )
  return data
}
