import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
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
