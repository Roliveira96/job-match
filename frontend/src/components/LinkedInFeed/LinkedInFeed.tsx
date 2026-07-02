'use client'

import { useState } from 'react'
import Link from 'next/link'
import { useAuth } from '@/context/AuthContext'
import styles from './LinkedInFeed.module.scss'

interface Comment {
  authorName: string
  avatarUrl: string | null
  text: string
}

interface Post {
  id: string
  authorName: string
  authorTitle: string
  avatarUrl: string | null
  content: string
  timeAgo: string
  likesCount: number
  likedByUser: boolean
  comments: Comment[]
  jobDetails?: {
    title: string
    company: string
    salary: string
    model: string
    matchPct: number
  }
}

const INITIAL_POSTS: Post[] = [
  {
    id: 'post-1',
    authorName: 'FintechOne (Recrutamento)',
    authorTitle: 'Empresa verificada no JobMatch',
    avatarUrl: null,
    content: 'Olá comunidade dev! Estamos abrindo uma vaga espetacular de Senior Go Developer para atuação 100% remota. Nosso funil utiliza o algoritmo de cálculo de stack líquida síncrona, eliminando triagens chatas. Venha dar match!',
    timeAgo: '2h',
    likesCount: 24,
    likedByUser: false,
    comments: [
      { authorName: 'Carlos Mendonça', avatarUrl: null, text: 'Já mandei meu match! Tomara que dê certo.' }
    ],
    jobDetails: {
      title: 'Senior Go Developer',
      company: 'FintechOne',
      salary: 'R$ 14.000 - R$ 18.000',
      model: 'Remoto',
      matchPct: 96
    }
  },
  {
    id: 'post-2',
    authorName: 'Ana Souza',
    authorTitle: 'Software Engineer | Candidate',
    avatarUrl: null,
    content: 'Impressionada com a tecnologia do JobMatch! O algoritmo de cálculo de experiência líquida descontou perfeitamente o período que tirei de intercâmbio e consolidou minhas stacks de React e Go sem sobreposição. Já consegui 2 matches essa semana! 🚀🚀',
    timeAgo: '5h',
    likesCount: 42,
    likedByUser: false,
    comments: []
  },
  {
    id: 'post-3',
    authorName: 'JobMatch Protocol',
    authorTitle: 'Canal Oficial do Projeto',
    avatarUrl: null,
    content: 'Seja bem-vindo ao JobMatch! Aqui você preenche seu histórico profissional uma única vez. Chega de preencher formulários infinitos e repetitivos. Fique de olho no feed para vagas recomendadas em tempo real! 💼✨',
    timeAgo: '1d',
    likesCount: 156,
    likedByUser: true,
    comments: [
      { authorName: 'Juliana Torres', avatarUrl: null, text: 'Finalmente uma plataforma de recrutamento moderna!' },
      { authorName: 'Marcos Silva', avatarUrl: null, text: 'Parabéns pela iniciativa open-source!' }
    ]
  }
]

export default function LinkedInFeed() {
  const { user, logout } = useAuth()
  const [posts, setPosts] = useState<Post[]>(INITIAL_POSTS)
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [newPostText, setNewPostText] = useState('')
  const [commentInputs, setCommentInputs] = useState<Record<string, string>>({})
  const [activeCommentsPostId, setActiveCommentsPostId] = useState<string | null>(null)

  // Default avatar image generator using initials
  const getInitials = (firstName: string, lastName: string) => {
    return `${firstName?.[0] ?? ''}${lastName?.[0] ?? ''}`.toUpperCase()
  }

  const handleCreatePost = () => {
    if (!newPostText.trim()) return

    const newPost: Post = {
      id: `custom-post-${Date.now()}`,
      authorName: user ? `${user.first_name} ${user.last_name}` : 'Você',
      authorTitle: 'Candidate | JobMatch User',
      avatarUrl: user?.avatar_url ?? null,
      content: newPostText,
      timeAgo: 'Agora',
      likesCount: 0,
      likedByUser: false,
      comments: []
    }

    setPosts([newPost, ...posts])
    setNewPostText('')
    setIsModalOpen(false)
  }

  const toggleLike = (postId: string) => {
    setPosts(prevPosts =>
      prevPosts.map(post => {
        if (post.id === postId) {
          const liked = !post.likedByUser
          return {
            ...post,
            likedByUser: liked,
            likesCount: liked ? post.likesCount + 1 : post.likesCount - 1
          }
        }
        return post
      })
    )
  }

  const handleAddComment = (postId: string) => {
    const text = commentInputs[postId]
    if (!text || !text.trim()) return

    setPosts(prevPosts =>
      prevPosts.map(post => {
        if (post.id === postId) {
          const newComment: Comment = {
            authorName: user ? `${user.first_name} ${user.last_name}` : 'Você',
            avatarUrl: user?.avatar_url ?? null,
            text: text
          }
          return {
            ...post,
            comments: [...post.comments, newComment]
          }
        }
        return post
      })
    )

    setCommentInputs(prev => ({ ...prev, [postId]: '' }))
  }

  return (
    <div className={styles.feedWrapper}>
      <div className={styles.glow1}></div>
      <div className={styles.glow2}></div>

      {/* Floating Navbar */}
      <header className={styles.navbar}>
        <div className={styles.navContainer}>
          <Link href="/" className={styles.logo}>
            <div className={styles.logoCircle}></div>
            <span>💼 JobMatch</span>
          </Link>

          <div className={styles.navSearch}>
            <span className={styles.searchIcon}>🔍</span>
            <input type="text" placeholder="Pesquisar vagas, pessoas, artigos..." />
          </div>

          <div className={styles.navActions}>
            <nav className={styles.navLinks}>
              <Link href="/">🏠 Início</Link>
              <Link href="/app/jobs">🔥 Matches</Link>
              <Link href="/app/profile/settings">👤 Perfil</Link>
            </nav>
            <button className={styles.logoutBtn} onClick={logout}>
              Sair
            </button>
          </div>
        </div>
      </header>

      <div className={styles.feedContainer}>
        {/* Left Column: User Profile Card */}
        <aside className={`${styles.glassCard} ${styles.profileSidebar}`}>
          <div className={styles.cover}></div>
          <div className={styles.avatarWrapper}>
            {user?.avatar_url ? (
              <img src={user.avatar_url} alt="avatar" className={styles.avatar} />
            ) : (
              <div className={`${styles.avatar} flex items-center justify-center font-bold text-lg text-white`}>
                {user ? getInitials(user.first_name, user.last_name) : 'JM'}
              </div>
            )}
          </div>
          
          <div className={styles.info}>
            <h3>{user ? `${user.first_name} ${user.last_name}` : 'Recrutador / Candidato'}</h3>
            <p>{user?.email ?? 'carregando...'}</p>
          </div>

          <div className={styles.stats}>
            <div className={styles.statRow}>
              <span>Visualizações do Perfil</span>
              <span>142</span>
            </div>
            <div className={styles.statRow}>
              <span>Matches Ativos</span>
              <span>3</span>
            </div>
          </div>

          <div className={styles.shortcutLinks}>
            <Link href="/app/profile/settings">
              <span>⚙️</span> Configurar Perfil
            </Link>
            <Link href="/app/jobs">
              <span>🔥</span> Tinder de Vagas (Matches)
            </Link>
          </div>
        </aside>

        {/* Center Column: Post Composer & Posts Feed */}
        <main className={styles.mainContent}>
          {/* Post Composer */}
          <div className={`${styles.glassCard} ${styles.composer}`}>
            <div className={styles.topRow}>
              {user?.avatar_url ? (
                <img src={user.avatar_url} alt="user avatar" className={styles.userAvatar} />
              ) : (
                <div className={`${styles.userAvatar} flex items-center justify-center bg-blue-600 font-bold text-white text-sm`}>
                  {user ? getInitials(user.first_name, user.last_name) : 'JM'}
                </div>
              )}
              <button className={styles.inputBtn} onClick={() => setIsModalOpen(true)}>
                Começar uma publicação...
              </button>
            </div>

            <div className={styles.postOptions}>
              <button onClick={() => setIsModalOpen(true)}>
                <span>📷</span> Foto
              </button>
              <button onClick={() => setIsModalOpen(true)}>
                <span>🎥</span> Vídeo
              </button>
              <button onClick={() => setIsModalOpen(true)}>
                <span>✍️</span> Escrever artigo
              </button>
            </div>
          </div>

          {/* Posts Feed */}
          {posts.map(post => (
            <article key={post.id} className={`${styles.glassCard} ${styles.post}`}>
              <div className={styles.postHeader}>
                {post.avatarUrl ? (
                  <img src={post.avatarUrl} alt="avatar" className={styles.authorAvatar} />
                ) : (
                  <div className={`${styles.authorAvatar} flex items-center justify-center bg-purple-600 font-bold text-white`}>
                    {post.authorName[0]}
                  </div>
                )}
                <div className={styles.authorInfo}>
                  <h4>{post.authorName}</h4>
                  <p>{post.authorTitle} • {post.timeAgo}</p>
                </div>
              </div>

              <div className={styles.postContent}>
                {post.content}
              </div>

              {/* If post has inline job details */}
              {post.jobDetails && (
                <div className={styles.inlineJobCard}>
                  <div className={styles.jobDetails}>
                    <h5>{post.jobDetails.title}</h5>
                    <p>{post.jobDetails.company} • {post.jobDetails.model} • {post.jobDetails.salary}</p>
                  </div>
                  <div className="flex items-center gap-4">
                    <span className={styles.matchBadge}>{post.jobDetails.matchPct}% Match</span>
                    <Link href="/app/jobs" className={styles.feedMatchBtn}>
                      Fazer Match
                    </Link>
                  </div>
                </div>
              )}

              {/* Post Stats */}
              <div className={styles.postStats}>
                <span className={styles.likes}>👍 ❤️ {post.likesCount} curtidas</span>
                <span>{post.comments.length} comentários</span>
              </div>

              {/* Post Actions */}
              <div className={styles.postActions}>
                <button 
                  className={post.likedByUser ? styles.liked : ''} 
                  onClick={() => toggleLike(post.id)}
                >
                  <span>👍</span> Gostei
                </button>
                <button 
                  onClick={() => setActiveCommentsPostId(activeCommentsPostId === post.id ? null : post.id)}
                >
                  <span>💬</span> Comentar
                </button>
                <button>
                  <span>↩️</span> Compartilhar
                </button>
              </div>

              {/* Comments Section */}
              {activeCommentsPostId === post.id && (
                <div className={styles.commentsSection}>
                  <div className={styles.commentForm}>
                    <input 
                      type="text" 
                      placeholder="Adicione um comentário..." 
                      value={commentInputs[post.id] ?? ''}
                      onChange={(e) => setCommentInputs(prev => ({ ...prev, [post.id]: e.target.value }))}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                          handleAddComment(post.id)
                        }
                      }}
                    />
                    <button onClick={() => handleAddComment(post.id)}>Comentar</button>
                  </div>

                  <div className={styles.commentsList}>
                    {post.comments.map((comment, cIdx) => (
                      <div key={cIdx} className={styles.commentItem}>
                        {comment.avatarUrl ? (
                          <img src={comment.avatarUrl} alt="avatar" className={styles.commentAvatar} />
                        ) : (
                          <div className={`${styles.commentAvatar} flex items-center justify-center bg-blue-500 font-bold text-white text-xs`}>
                            {comment.authorName[0]}
                          </div>
                        )}
                        <div className={styles.commentBubble}>
                          <h5>{comment.authorName}</h5>
                          <p>{comment.text}</p>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </article>
          ))}
        </main>

        {/* Right Column: Suggested Jobs Widget */}
        <aside className={`${styles.glassCard} ${styles.rightSidebar}`}>
          <h3 className={styles.sectionTitle}>Recomendado para você</h3>
          <div className={styles.jobsList}>
            <div className={styles.jobItem}>
              <div className={styles.jobLogo}>F</div>
              <div className={styles.jobInfo}>
                <h4>Senior Go Developer</h4>
                <p>FintechOne • Remoto</p>
              </div>
              <span className={styles.matchPct}>96%</span>
            </div>
            
            <div className={styles.jobItem}>
              <div className={styles.jobLogo}>D</div>
              <div className={styles.jobInfo}>
                <h4>Frontend Engineer</h4>
                <p>DesignStudio • SP</p>
              </div>
              <span className={styles.matchPct}>88%</span>
            </div>

            <div className={styles.jobItem}>
              <div className={styles.jobLogo}>C</div>
              <div className={styles.jobInfo}>
                <h4>DevOps Cloud</h4>
                <p>CloudScale • Remoto</p>
              </div>
              <span className={styles.matchPct}>92%</span>
            </div>
          </div>
        </aside>
      </div>

      {/* Modal Overlay for posting */}
      {isModalOpen && (
        <div className={styles.modalOverlay} onClick={() => setIsModalOpen(false)}>
          <div className={styles.modalContent} onClick={(e) => e.stopPropagation()}>
            <h3>Criar publicação</h3>
            <textarea
              placeholder="Sobre o que você quer falar hoje?"
              value={newPostText}
              onChange={(e) => setNewPostText(e.target.value)}
            />
            <div className={styles.modalActions}>
              <button className={styles.cancelBtn} onClick={() => setIsModalOpen(false)}>
                Cancelar
              </button>
              <button 
                className={styles.submitBtn} 
                onClick={handleCreatePost}
                disabled={!newPostText.trim()}
              >
                Publicar
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
