import { api } from './auth'
import { DecisionResult, RequirementCheck, WorkModel } from './company'

// Vaga exibida no feed do candidato (lado dele do funil).
export interface JobCard {
  job_id: string
  title: string
  description: string
  company_name: string
  work_model: WorkModel
  salary_min: number
  salary_max: number
  score: number
  status: string
  requirements: RequirementCheck[]
}

export async function getCandidateFeed(): Promise<JobCard[]> {
  const { data } = await api.get<JobCard[]>('/matches/feed')
  return data
}

export async function getCandidateMatches(): Promise<JobCard[]> {
  const { data } = await api.get<JobCard[]>('/matches')
  return data
}

export async function decideJob(
  jobId: string,
  action: 'liked' | 'skipped'
): Promise<DecisionResult> {
  const { data } = await api.post<DecisionResult>(`/matches/${jobId}/decision`, { action })
  return data
}
