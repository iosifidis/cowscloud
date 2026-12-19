import { apiFetch } from './client';
import type { Role, UserItem } from '../types';

export function fetchUsers(): Promise<{ users: UserItem[] }> {
  return apiFetch<{ users: UserItem[] }>('/api/v1/users');
}

export function createUser(payload: {
  username: string;
  password: string;
  full_name: string;
  role: Role;
}): Promise<UserItem> {
  return apiFetch<UserItem>('/api/v1/users', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function updateUser(
  id: number,
  payload: {
    full_name: string;
    role: Role;
    is_active: boolean;
    password?: string;
  },
): Promise<UserItem> {
  return apiFetch<UserItem>(`/api/v1/users/${id}`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
}

export function fetchSettings(): Promise<Record<string, string>> {
  return apiFetch<Record<string, string>>('/api/v1/settings');
}

export function updateSettings(payload: Record<string, string>): Promise<Record<string, string>> {
  return apiFetch<Record<string, string>>('/api/v1/settings', {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
}
