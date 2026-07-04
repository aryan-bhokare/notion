import { api } from './client'
import type { Block, Page, Workspace } from '../types'

export const listWorkspaces  = ()                      => api.get<Workspace[]>('/workspaces')
export const createWorkspace = (name: string)          => api.post<Workspace>('/workspaces', { name })
export const listPages       = (workspaceId: string)   => api.get<Page[]>(`/workspaces/${workspaceId}/pages`)
export const createPage      = (workspaceId: string, title: string) =>
  api.post<Page>(`/workspaces/${workspaceId}/pages`, { title })

export interface PageWithBlocks { page: Page; blocks: Block[] }
export const getPage         = (pageId: string)        => api.get<PageWithBlocks>(`/pages/${pageId}`)
export const deletePage      = (pageId: string)        => api.delete<void>(`/pages/${pageId}`)
