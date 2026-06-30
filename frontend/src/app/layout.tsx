import type { Metadata } from 'next'
import '../styles/_tokens.scss'
import './globals.scss'
import { Providers } from './providers'

export const metadata: Metadata = {
  title: 'JobMatch — Recrutamento Técnico Inteligente',
  description: 'Plataforma open-source de recrutamento que elimina a fadiga do candidato.',
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="pt-BR">
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  )
}
