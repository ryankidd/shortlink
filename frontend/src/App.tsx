import { useState } from 'react'
import { LinkForm } from './LinkForm'
import { LinkList } from './LinkList'
import { loadTrackedCodes, saveTrackedCodes } from './storage'
import type { Link } from './api'

function App() {
  const [codes, setCodes] = useState<string[]>(() => loadTrackedCodes())

  function handleCreated(link: Link) {
    setCodes((prev) => {
      if (prev.includes(link.code)) return prev
      const next = [link.code, ...prev]
      saveTrackedCodes(next)
      return next
    })
  }

  function handleRemove(code: string) {
    setCodes((prev) => {
      const next = prev.filter((c) => c !== code)
      saveTrackedCodes(next)
      return next
    })
  }

  return (
    <>
      <h1>shortlink</h1>
      <LinkForm onCreated={handleCreated} />
      <LinkList codes={codes} onRemove={handleRemove} />
    </>
  )
}

export default App
