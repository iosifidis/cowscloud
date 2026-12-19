import { apiFetch } from './client';
import type { HistoricalReport, ProjectedReport } from '../types';

export function fetchHistoricalAnalytics(): Promise<HistoricalReport> {
  return apiFetch<HistoricalReport>('/api/v1/analytics/historical');
}

export function fetchProjectedAnalytics(asOf?: string): Promise<ProjectedReport> {
  const qs = asOf ? `?as_of=${encodeURIComponent(asOf)}` : '';
  return apiFetch<ProjectedReport>(`/api/v1/analytics/projected${qs}`);
}
