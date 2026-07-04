import { api } from './client'

interface UploadGrant {
  upload_url: string // presigned PUT target (expires in 15 min)
  file_url: string   // stable URL to store in block properties
}

// Upload a file: ask the API for a presigned URL, then PUT the bytes straight
// to MinIO/S3 — the file never passes through our Go server.
export async function uploadFile(file: File): Promise<string> {
  const grant = await api.post<UploadGrant>('/uploads', { filename: file.name })

  const res = await fetch(grant.upload_url, {
    method: 'PUT',
    body: file,
    headers: { 'Content-Type': file.type },
  })
  if (!res.ok) throw new Error(`upload failed: ${res.status}`)

  return grant.file_url
}
