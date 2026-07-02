import { api } from './auth'

export interface ExperiencePayload {
  company: string
  role: string
  start_date: string
  end_date?: string | null
  technologies: string[]
}

export interface ProfilePayload {
  bio: string
  title: string
  github_url: string
  linkedin_url: string
  portfolio_url: string
  experiences: ExperiencePayload[]
}

export interface Technology {
  id: string
  name: string
}

export interface ExperienceResponse {
  id: string
  user_id: string
  company: string
  role: string
  start_date: string
  end_date: string | null
  technologies: Technology[]
  created_at: string
  updated_at: string
}

export interface ProfileData {
  id: string
  user_id: string
  bio: string
  title: string
  github_url: string
  linkedin_url: string
  portfolio_url: string
  created_at: string
  updated_at: string
}

export interface ProfileResponse {
  profile: ProfileData | null
  experiences: ExperienceResponse[]
  liquid_experiences: Record<string, number>
}

export async function getProfile(): Promise<ProfileResponse> {
  const { data } = await api.get<ProfileResponse>('/profile')
  return data
}

export async function updateProfile(payload: ProfilePayload): Promise<ProfileResponse> {
  const { data } = await api.put<ProfileResponse>('/profile', payload)
  return data
}
