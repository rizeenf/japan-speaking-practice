import { useId } from 'react'

import type { SelectOption } from './Select'

type Props<T> = {
  label: string
  value: T
  options: SelectOption<T>[]
  onChange: (value: T) => void
  disabled?: boolean
}

/**
 * Pilihan bersebelahan (2–4 opsi), lebih cepat dari dropdown di HP.
 * Di dalamnya radio button asli (disembunyikan), jadi keyboard & screen
 * reader bekerja tanpa kode tambahan.
 */
export function Segmented<T extends string | number>({ label, value, options, onChange, disabled = false }: Props<T>) {
  const name = useId()
  return (
    <fieldset className="segmented" disabled={disabled}>
      <legend>{label}</legend>
      <div className="segmented-track">
        {options.map((o) => (
          <label key={String(o.value)} className="segmented-option">
            <input type="radio" name={name} checked={o.value === value} onChange={() => onChange(o.value)} />
            <span>
              {o.label}
              {o.hint && <small>{o.hint}</small>}
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  )
}
