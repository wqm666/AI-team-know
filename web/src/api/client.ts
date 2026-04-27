import axios from 'axios';
import type { Repo, Layers, MCPStatsSummary, PendingListResponse } from '../types';
import { API_TIMEOUT } from '../constants';

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || '',
  timeout: API_TIMEOUT,
});

api.interceptors.response.use(
  (response) => {
    if (response.data === undefined) {
      return Promise.reject(new Error('Empty response from server'));
    }
    return response;
  },
);

// Repos
export const listRepos = (domain?: string) =>
  api.get<Repo[]>('/api/repos', { params: domain ? { domain } : {} }).then(r => r.data);

export const getRepo = (repoURL: string) =>
  api.get<Repo>(`/api/repos/${encodeURIComponent(repoURL)}`).then(r => r.data);

export const deleteRepo = (repoURL: string) =>
  api.delete(`/api/repos/${encodeURIComponent(repoURL)}`).then(r => r.data);

export const updateRepoLayers = (repoURL: string, layers: Partial<Layers>, mode: 'full' | 'merge' = 'merge') =>
  api.put<Repo>(`/api/repos/${encodeURIComponent(repoURL)}/layers`, { layers, mode }).then(r => r.data);

export const deleteKnowledgeItem = (repoURL: string, itemID: string) =>
  api.delete(`/api/repos/${encodeURIComponent(repoURL)}/knowledge/${encodeURIComponent(itemID)}`).then(r => r.data);

// Repos - domain
export const updateRepoDomain = (repoURL: string, domain: string) =>
  api.post('/api/repos/update-domain', { repo_url: repoURL, domain }).then(r => r.data);

// Domains
export const listDomains = () =>
  api.get<string[]>('/api/domains').then(r => r.data);

export const createDomain = (domain: string) =>
  api.post('/api/domains', { domain }).then(r => r.data);

// Global
export const getGlobal = () =>
  api.get<Layers>('/api/global').then(r => r.data);

export const saveGlobal = (layers: Partial<Layers>) =>
  api.put('/api/global', layers).then(r => r.data);

// Domain layers
export const getDomain = (domain: string) =>
  api.get<Layers>(`/api/domains/${encodeURIComponent(domain)}`).then(r => r.data);

export const saveDomain = (domain: string, layers: Partial<Layers>) =>
  api.put(`/api/domains/${encodeURIComponent(domain)}`, layers).then(r => r.data);

// Review
export const listKnowledge = (params: { status?: string; limit?: number; offset?: number } = {}) =>
  api.get<PendingListResponse>('/api/review/pending', { params }).then(r => r.data);

export const approveKnowledge = (itemID: string, reviewedBy?: string) =>
  api.post(`/api/review/${encodeURIComponent(itemID)}/approve`, { reviewed_by: reviewedBy }).then(r => r.data);

export const rejectKnowledge = (itemID: string, reviewedBy?: string) =>
  api.post(`/api/review/${encodeURIComponent(itemID)}/reject`, { reviewed_by: reviewedBy }).then(r => r.data);

export const editAndApprove = (itemID: string, data: { title: string; content: string; tags: string[]; reviewed_by?: string }) =>
  api.put(`/api/review/${encodeURIComponent(itemID)}`, data).then(r => r.data);

export const revokeKnowledge = (itemID: string, reviewedBy?: string) =>
  api.post(`/api/review/${encodeURIComponent(itemID)}/revoke`, { reviewed_by: reviewedBy }).then(r => r.data);

export const deleteKnowledgeById = (itemID: string) =>
  api.delete(`/api/review/${encodeURIComponent(itemID)}`).then(r => r.data);

// MCP Stats
export const getMCPStats = (hours: number = 24) =>
  api.get<MCPStatsSummary>('/api/mcp-stats', { params: { hours } }).then(r => r.data);
