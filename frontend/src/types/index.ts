export type Role = 'admin' | 'farmer' | 'worker' | 'vet';

export interface User {
  id: number;
  username: string;
  full_name: string;
  role: Role;
}

export interface LoginResponse {
  user: User;
  token: string;
}

export interface ApiErrorPayload {
  error?: string;
}

export const ROLE_LABELS_EL: Record<Role, string> = {
  admin: 'Διαχειριστής',
  farmer: 'Κτηνοτρόφος',
  worker: 'Εργάτης',
  vet: 'Κτηνίατρος',
};
