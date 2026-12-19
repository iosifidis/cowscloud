import { apiFetch } from './client';
import type {
  Calving,
  Cow,
  CowDetail,
  Insemination,
  Lactation,
  NoteEntry,
  PaginatedCows,
  PedigreeEntry,
  PregnancyResult,
} from '../types';

export interface CowPayload {
  ear_tag: string;
  name?: string | null;
  breed_code?: number | null;
  birth_date: string;
  status?: 'active' | 'dry' | 'archived';
  sire_code?: string | null;
  sire_name?: string | null;
  dam_code?: string | null;
  dam_name?: string | null;
}

export function fetchCows(params: {
  search?: string;
  status?: string;
  page?: number;
  limit?: number;
}): Promise<PaginatedCows> {
  const q = new URLSearchParams();
  if (params.search) q.set('search', params.search);
  if (params.status) q.set('status', params.status);
  if (params.page) q.set('page', String(params.page));
  if (params.limit) q.set('limit', String(params.limit));
  return apiFetch<PaginatedCows>(`/api/v1/cows?${q.toString()}`);
}

export function fetchCowDetail(id: number): Promise<CowDetail> {
  return apiFetch<CowDetail>(`/api/v1/cows/${id}`);
}

export function createCow(payload: CowPayload): Promise<Cow> {
  return apiFetch<Cow>('/api/v1/cows', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function updateCow(id: number, payload: CowPayload): Promise<Cow> {
  return apiFetch<Cow>(`/api/v1/cows/${id}`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
}

export function archiveCow(id: number): Promise<Cow> {
  return apiFetch<Cow>(`/api/v1/cows/${id}/archive`, {
    method: 'POST',
  });
}

export function upsertPedigree(cowId: number, items: PedigreeEntry[]): Promise<{ items: PedigreeEntry[] }> {
  return apiFetch<{ items: PedigreeEntry[] }>(`/api/v1/cows/${cowId}/pedigree`, {
    method: 'PUT',
    body: JSON.stringify({ items }),
  });
}

export function createNote(cowId: number, payload: { content: string; note_date?: string }): Promise<NoteEntry> {
  return apiFetch<NoteEntry>(`/api/v1/cows/${cowId}/notes`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function createCalving(
  cowId: number,
  payload: {
    cycle_number: number;
    calving_date: string;
    multiplicity?: number;
    male_calf_1_code?: string | null;
    male_calf_2_code?: string | null;
    female_calf_1_code?: string | null;
    female_calf_2_code?: string | null;
  },
): Promise<Calving> {
  return apiFetch<Calving>(`/api/v1/cows/${cowId}/calvings`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function createInsemination(
  cowId: number,
  payload: {
    cycle_number: number;
    ai_date: string;
    bull_code?: string | null;
    bull_name?: string | null;
    pregnancy_result?: PregnancyResult;
  },
): Promise<Insemination> {
  return apiFetch<Insemination>(`/api/v1/cows/${cowId}/inseminations`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function updateInsemination(
  id: number,
  payload: {
    ai_date?: string;
    bull_code?: string | null;
    bull_name?: string | null;
    pregnancy_result?: PregnancyResult;
  },
): Promise<Insemination> {
  return apiFetch<Insemination>(`/api/v1/inseminations/${id}`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
}

export function upsertLactation(
  cowId: number,
  payload: Omit<Lactation, 'id' | 'cow_id'>,
): Promise<Lactation> {
  return apiFetch<Lactation>(`/api/v1/cows/${cowId}/lactations`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function getCowsCsvUrl(status: string): string {
  const q = new URLSearchParams();
  if (status) q.set('status', status);
  return `/api/v1/exports/cows.csv?${q.toString()}`;
}
