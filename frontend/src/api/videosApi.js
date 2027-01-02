import { api } from './client'

export async function uploadVideo(form, { signal, onProgress }) {
  const response = await api.post('/v1/videos', form, {
    timeout: 610_000,
    signal,
    onUploadProgress: (event) => {
      if (event.total) onProgress(Math.min(100, Math.round((event.loaded / event.total) * 100)))
    },
  })
  return response.data
}
