import { apiFetch } from './client';
import type { AlertsResponse } from '../types';

export function fetchAlerts(asOf?: string, category?: string): Promise<AlertsResponse> {
  const params = new URLSearchParams();
  if (asOf) params.set('as_of', asOf);
  if (category) params.set('category', category);
  const qs = params.toString();
  return apiFetch<AlertsResponse>(`/api/v1/alerts${qs ? `?${qs}` : ''}`);
}

export function getAlertsCsvUrl(asOf?: string, category?: string): string {
  const params = new URLSearchParams();
  if (asOf) params.set('as_of', asOf);
  if (category) params.set('category', category);
  const qs = params.toString();
  return `/api/v1/exports/alerts.csv${qs ? `?${qs}` : ''}`;
}
