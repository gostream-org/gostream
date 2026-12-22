import { useEffect, useState } from 'react'
import { currentUser, signOut } from '../../api/authApi'

export function useSession() {
  const [profile, setProfile] = useState()
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    let active = true
    currentUser().then(
      (user) => {
        if (active) setProfile(user)
      },
      () => {
        if (active) setFailed(true)
      },
    )
    return () => {
      active = false
    }
  }, [])

  async function logout() {
    try {
      await signOut()
      setProfile(null)
      setFailed(false)
    } catch {
      setFailed(true)
    }
  }

  return { profile, failed, logout, setProfile }
}
