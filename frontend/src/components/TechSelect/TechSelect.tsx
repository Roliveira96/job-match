'use client'

import { useState, useMemo, useRef, useEffect } from 'react'
import styles from './TechSelect.module.scss'

interface TechSelectProps {
  selected: string[]
  onChange: (selected: string[]) => void
}

const AVAILABLE_TECHS = [
  'Go',
  'React',
  'Next.js',
  'TypeScript',
  'PostgreSQL',
  'Redis',
  'NATS',
  'Docker',
  'Python',
  'Node.js'
]

export default function TechSelect({ selected, onChange }: TechSelectProps) {
  const [search, setSearch] = useState('')
  const [isOpen, setIsOpen] = useState(false)
  const containerRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    function handleClickOutside(event: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setIsOpen(false)
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [])

  const filteredOptions = useMemo(() => {
    const term = search.toLowerCase()
    return AVAILABLE_TECHS.filter(
      tech => tech.toLowerCase().includes(term) && !selected.includes(tech)
    )
  }, [search, selected])

  function handleSelect(tech: string) {
    onChange([...selected, tech])
    setSearch('')
    setIsOpen(false)
  }

  function handleRemove(tech: string) {
    onChange(selected.filter(item => item !== tech))
  }

  return (
    <div className={styles.container} ref={containerRef}>
      <div className={styles.inputArea} onClick={() => setIsOpen(true)}>
        <div className={styles.selectedTags}>
          {selected.map(tech => (
            <span key={tech} className={styles.tag}>
              {tech}
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation()
                  handleRemove(tech)
                }}
                className={styles.removeBtn}
              >
                &times;
              </button>
            </span>
          ))}
          <input
            type="text"
            placeholder={selected.length === 0 ? "Buscar stacks..." : ""}
            value={search}
            onChange={(e) => {
              setSearch(e.target.value)
              setIsOpen(true)
            }}
            className={styles.input}
          />
        </div>
      </div>

      {isOpen && filteredOptions.length > 0 && (
        <ul className={styles.dropdown}>
          {filteredOptions.map(tech => (
            <li
              key={tech}
              onClick={(e) => {
                e.stopPropagation()
                handleSelect(tech)
              }}
              className={styles.option}
            >
              {tech}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
