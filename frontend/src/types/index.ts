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

export type CowStatus = 'active' | 'dry' | 'archived';

export const COW_STATUS_LABELS_EL: Record<CowStatus, string> = {
  active: 'Ενεργή',
  dry: 'Ξηρά Περίοδος',
  archived: 'Αρχειοθετημένη',
};

export interface Cow {
  id: number;
  ear_tag: string;
  name: string | null;
  breed_code: number | null;
  birth_date: string;
  status: CowStatus;
  sire_code: string | null;
  sire_name: string | null;
  dam_code: string | null;
  dam_name: string | null;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface PaginatedCows {
  items: Cow[];
  total: number;
  page: number;
  limit: number;
}

export type PedigreeRelation =
  | 'sire'
  | 'paternal_grandsire'
  | 'paternal_granddam'
  | 'dam'
  | 'maternal_grandsire'
  | 'maternal_granddam';

export const PEDIGREE_RELATION_LABELS_EL: Record<PedigreeRelation, string> = {
  sire: 'Πατέρας',
  paternal_grandsire: 'Παππούς (από πατέρα)',
  paternal_granddam: 'Γιαγιά (από πατέρα)',
  dam: 'Μητέρα',
  maternal_grandsire: 'Παππούς (από μητέρα)',
  maternal_granddam: 'Γιαγιά (από μητέρα)',
};

export interface PedigreeEntry {
  id?: number;
  cow_id?: number;
  relation: PedigreeRelation;
  code: string | null;
  name: string | null;
  breed_code: number | null;
  birth_date: string | null;
  genetic_index: number | null;
}

export interface Calving {
  id: number;
  cow_id: number;
  cycle_number: number;
  calving_date: string;
  multiplicity: number;
  male_calf_1_code: string | null;
  male_calf_2_code: string | null;
  female_calf_1_code: string | null;
  female_calf_2_code: string | null;
  created_at: string;
}

export type PregnancyResult = 'pending' | 'confirmed' | 'negative';

export const PREGNANCY_RESULT_LABELS_EL: Record<PregnancyResult, string> = {
  pending: 'Εκκρεμεί',
  confirmed: 'Έγκυος',
  negative: 'Αρνητικό',
};

export interface Insemination {
  id: number;
  cow_id: number;
  cycle_number: number;
  ai_date: string;
  bull_code: string | null;
  bull_name: string | null;
  pregnancy_result: PregnancyResult;
  recorded_by: number | null;
  created_at: string;
}

export interface Lactation {
  id: number;
  cow_id: number;
  lactation_number: number;
  milk_305_kg: number | null;
  fat_305_kg: number | null;
  fat_305_pct: number | null;
  protein_305_kg: number | null;
  protein_305_pct: number | null;
  actual_days: number | null;
  actual_milk_kg: number | null;
  actual_fat_kg: number | null;
  actual_fat_pct: number | null;
  actual_protein_kg: number | null;
  actual_protein_pct: number | null;
}

export interface NoteEntry {
  id: number;
  cow_id: number;
  author_id: number | null;
  author_name: string | null;
  content: string;
  note_date: string;
  created_at: string;
}

export interface CowDetail {
  cow: Cow;
  pedigree: PedigreeEntry[];
  calvings: Calving[];
  inseminations: Insemination[];
  lactations: Lactation[];
  notes: NoteEntry[];
}

export type AlertSeverity = 'info' | 'warning' | 'danger';

export interface AlertItem {
  cow_id: number;
  ear_tag: string;
  name?: string | null;
  days: number;
  reference_date: string;
  detail: string;
}

export interface AlertCategory {
  key: string;
  title: string;
  severity: AlertSeverity;
  count: number;
  items: AlertItem[];
}

export interface AlertsResponse {
  as_of: string;
  total_alerts: number;
  categories: AlertCategory[];
}

export interface LostDays {
  lost_mdtsp: number | null;
  lost_sps: number | null;
  lost_mdts: number | null;
  lost_total: number | null;
}

export interface HistoricalReport {
  eligible_cows: number;
  mdtsp: number | null;
  sps: number | null;
  mdts: number | null;
  ci: number | null;
  lost_days: LostDays;
}

export interface SIBucket {
  label: string;
  count: number;
  pct: number | null;
  benchmark_pct: number;
}

export interface SIDistribution {
  total_intervals: number;
  buckets: SIBucket[];
}

export interface ProjectedReport {
  as_of: string;
  eligible_cows: number;
  mdtsp: number | null;
  sps: number | null;
  mdts: number | null;
  ci: number | null;
  lost_days: LostDays;
  first_calving_age_months: number | null;
  conception_rate_pct: number | null;
  si_distribution: SIDistribution;
}

export interface UserItem {
  id: number;
  username: string;
  full_name: string;
  role: Role;
  is_active: boolean;
  created_at: string;
}

