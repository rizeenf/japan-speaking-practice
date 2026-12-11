import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'

import { IconCheck, IconChevron } from './icons'

export type SelectOption<T> = { value: T; label: string; hint?: string }

type Props<T> = {
  label: string
  value: T
  options: SelectOption<T>[]
  onChange: (value: T) => void
  disabled?: boolean
}

const MOBILE = '(max-width: 767px)'

/**
 * Dropdown kustom pengganti <select>. Desktop: popover di bawah tombol.
 * Mobile: bottom sheet dengan pilihan besar (diatur lewat CSS).
 * Keyboard mengikuti pola ARIA listbox: panah atas/bawah, Home/End,
 * Enter/Spasi memilih, Escape menutup.
 */
export function Select<T extends string | number>({ label, value, options, onChange, disabled = false }: Props<T>) {
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(0)
  const rootRef = useRef<HTMLDivElement>(null)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const optionRefs = useRef<(HTMLLIElement | null)[]>([])
  const id = useId()

  // Tombol dinonaktifkan selagi menu terbuka → menu ikut tertutup.
  const isOpen = open && !disabled
  const selectedIndex = Math.max(0, options.findIndex((o) => o.value === value))

  // Fokus mengikuti pilihan yang sedang disorot.
  useEffect(() => {
    if (isOpen) optionRefs.current[active]?.focus()
  }, [isOpen, active])

  useEffect(() => {
    if (!isOpen) return
    const onPointerDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false)
    }
    document.addEventListener('pointerdown', onPointerDown)
    // Bottom sheet: halaman di belakangnya jangan ikut ter-scroll.
    const lock = window.matchMedia(MOBILE).matches
    const prevOverflow = document.body.style.overflow
    if (lock) document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      if (lock) document.body.style.overflow = prevOverflow
    }
  }, [isOpen])

  function show() {
    setActive(selectedIndex)
    setOpen(true)
  }

  function hide() {
    setOpen(false)
    triggerRef.current?.focus()
  }

  function choose(i: number) {
    hide()
    const next = options[i].value
    if (next !== value) onChange(next)
  }

  function onTriggerKeyDown(e: KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      show()
    }
  }

  function onListKeyDown(e: KeyboardEvent) {
    const last = options.length - 1
    switch (e.key) {
      case 'ArrowDown':
        setActive((a) => Math.min(last, a + 1))
        break
      case 'ArrowUp':
        setActive((a) => Math.max(0, a - 1))
        break
      case 'Home':
        setActive(0)
        break
      case 'End':
        setActive(last)
        break
      case 'Enter':
      case ' ':
        choose(active)
        break
      case 'Escape':
        hide()
        break
      case 'Tab':
        hide() // fokus kembali ke tombol, lalu Tab bawaan pindah ke elemen berikutnya
        return
      default:
        return
    }
    e.preventDefault()
  }

  return (
    <div className={`select${isOpen ? ' is-open' : ''}`} ref={rootRef}>
      <button
        ref={triggerRef}
        type="button"
        className="select-trigger"
        aria-haspopup="listbox"
        aria-expanded={isOpen}
        aria-controls={isOpen ? `${id}-list` : undefined}
        disabled={disabled}
        onClick={() => (isOpen ? hide() : show())}
        onKeyDown={onTriggerKeyDown}
      >
        <span className="select-label" id={`${id}-label`}>
          {label}
        </span>
        <span className="select-value">{options[selectedIndex]?.label}</span>
        <IconChevron />
      </button>

      {isOpen && (
        <>
          <div className="select-backdrop" onClick={hide} aria-hidden />
          <div className="select-menu">
            <p className="select-title" aria-hidden>
              {label}
            </p>
            <ul role="listbox" id={`${id}-list`} aria-labelledby={`${id}-label`} onKeyDown={onListKeyDown}>
              {options.map((o, i) => (
                <li
                  key={String(o.value)}
                  ref={(el) => {
                    optionRefs.current[i] = el
                  }}
                  role="option"
                  aria-selected={i === selectedIndex}
                  tabIndex={-1}
                  className={`select-option${i === active ? ' is-active' : ''}`}
                  onClick={() => choose(i)}
                  onPointerMove={() => setActive(i)}
                >
                  <span>
                    {o.label}
                    {o.hint && <small className="muted">{o.hint}</small>}
                  </span>
                  {i === selectedIndex && <IconCheck />}
                </li>
              ))}
            </ul>
          </div>
        </>
      )}
    </div>
  )
}
