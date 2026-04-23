import axios from 'axios';
import type { Repo, Layers } from '../types';

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || '',
  timeout: 30000,
});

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

// Domains
export const listDomains = () =>
  api.get<string[]>('/api/domains').then(r => r.data);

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
