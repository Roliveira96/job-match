import axios from 'axios'

export const api = axios.create({
  baseURL: '/api/v1',
  withCredentials: true,
})

export interface RegisterPayload {
  first_name: string
  last_name: string
  email: string
  password: string
  avatar?: File
}

export interface RegisterResponse {
  id: string
  email: string
  email_verified: boolean
  avatar_url: string
}

export interface LoginPayload {
  email: string
  password: string
}

export interface UserProfile {
  id: string
  first_name: string
  last_name: string
  email: string
  avatar_url: string
  email_verified: boolean
}

export async function registerUser(payload: RegisterPayload): Promise<RegisterResponse> {
  const form = new FormData()
  form.append('first_name', payload.first_name)
  form.append('last_name', payload.last_name)
  form.append('email', payload.email)
  form.append('password', payload.password)
  if (payload.avatar) {
    form.append('avatar', payload.avatar)
  }

  const { data } = await api.post<RegisterResponse>('/auth/register', form)
  return data
}

export async function loginUser(payload: LoginPayload): Promise<UserProfile> {
  const { data } = await api.post<UserProfile>('/auth/login', payload)
  return data
}

export async function logoutUser(): Promise<void> {
  await api.post('/auth/logout')
}

export async function getMe(): Promise<UserProfile> {
  const { data } = await api.get<UserProfile>('/auth/me')
  return data
}

export interface MessageResponse {
  message: string
}

export async function verifyEmail(token: string): Promise<MessageResponse> {
  const { data } = await api.post<MessageResponse>('/auth/verify-email', { token })
  return data
}

export async function resendVerificationEmail(email: string): Promise<MessageResponse> {
  const { data } = await api.post<MessageResponse>('/auth/verify-email/resend', { email })
  return data
}

