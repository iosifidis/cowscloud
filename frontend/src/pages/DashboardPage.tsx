import { useCallback, useEffect, useState } from 'react';
import {
  AlertCircle,
  AlertTriangle,
  Baby,
  Calendar,
  CheckCircle2,
  ChevronRight,
  Clock,
  Download,
  Droplets,
  HeartPulse,
  Loader2,
  Plus,
  Sparkles,
  Stethoscope,
  Syringe,
} from 'lucide-react';
import { fetchAlerts, getAlertsCsvUrl } from '../api/alerts';
import { ApiError } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { CowFormModal } from '../components/CowFormModal';
import type { AlertCategory, AlertSeverity, AlertsResponse } from '../types';

interface DashboardPageProps {
  onOpenCow: (cowId: number) => void;
}

const CATEGORY_ICONS: Record<string, typeof Sparkles> = {
  heifer_heat: Sparkles,
  post_calving_heat: HeartPulse,
  post_ai_heat: HeartPulse,
  first_ai_due: Syringe,
  first_ai_overdue: Clock,
  pregnancy_check: Stethoscope,
  abnormal_cycle: AlertTriangle,
  dry_off: Droplets,
  calving_due: Baby,
};

function severityStyles(severity: AlertSeverity, selected: boolean) {
  const ring = selected ? 'ring-2 ring-offset-2 dark:ring-offset-slate-950 ' : '';
  switch (severity) {
    case 'danger':
      return {
        card: `${ring}border-red-300 dark:border-red-800 bg-red-50/70 dark:bg-red-950/30 ${selected ? 'ring-red-600' : ''}`,
        badge: 'bg-red-600 text-white',
        icon: 'text-red-600 dark:text-red-400',
      };
    case 'warning':
      return {
        card: `${ring}border-amber-300 dark:border-amber-800 bg-amber-50/70 dark:bg-amber-950/30 ${selected ? 'ring-amber-500' : ''}`,
        badge: 'bg-amber-500 text-slate-950',
        icon: 'text-amber-600 dark:text-amber-400',
      };
    default:
      return {
        card: `${ring}border-blue-300 dark:border-blue-800 bg-blue-50/70 dark:bg-blue-950/30 ${selected ? 'ring-blue-600' : ''}`,
        badge: 'bg-blue-600 text-white',
        icon: 'text-blue-600 dark:text-blue-400',
      };
  }
}

export function DashboardPage({ onOpenCow }: DashboardPageProps) {
  const { hasRole } = useAuth();
  const canCreateCow = hasRole('admin', 'farmer');

  const todayISO = new Date().toISOString().slice(0, 10);
  const [asOf, setAsOf] = useState(todayISO);
  const [data, setData] = useState<AlertsResponse | null>(null);
  const [selectedKey, setSelectedKey] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showNewCowModal, setShowNewCowModal] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetchAlerts(asOf);
      setData(res);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα φόρτωσης ημερήσιων ειδοποιήσεων.');
    } finally {
      setLoading(false);
    }
  }, [asOf]);

  useEffect(() => {
    void load();
  }, [load]);

  const categories: AlertCategory[] = data?.categories ?? [];
  const activeCategories = selectedKey
    ? categories.filter((c) => c.key === selectedKey)
    : categories.filter((c) => c.count > 0);

  const flattenedItems = activeCategories.flatMap((cat) =>
    cat.items.map((item) => ({ ...item, categoryTitle: cat.title, severity: cat.severity })),
  );

  return (
    <div className="space-y-6">
      {/* Header & Controls */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Πίνακας Ελέγχου</h1>
          <p className="text-sm text-light-on-surface-variant dark:text-slate-400">
            Ημερήσιες ειδοποιήσεις και οδηγίες διαχείρισης κοπαδιού
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <div className="flex items-center gap-2 bg-light-surface dark:bg-slate-900 border border-light-outline-variant dark:border-slate-700 rounded-xl px-3 min-h-12">
            <Calendar className="w-4 h-4 text-light-on-surface-variant dark:text-slate-400" />
            <input
              type="date"
              aria-label="Ημερομηνία αναφοράς"
              value={asOf}
              onChange={(e) => setAsOf(e.target.value)}
              className="bg-transparent text-sm font-medium focus:outline-none"
            />
          </div>

          <a
            href={getAlertsCsvUrl(asOf, selectedKey ?? undefined)}
            className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 hover:bg-light-surface-subtle dark:hover:bg-slate-800 font-semibold text-sm flex items-center gap-2 transition-colors"
          >
            <Download className="w-4 h-4" />
            <span>Εξαγωγή CSV</span>
          </a>

          {canCreateCow && (
            <button
              type="button"
              onClick={() => setShowNewCowModal(true)}
              className="min-h-12 px-4 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold text-sm flex items-center gap-2 transition-colors"
            >
              <Plus className="w-5 h-5" />
              <span>Νέα Αγελάδα</span>
            </button>
          )}
        </div>
      </div>

      {error && (
        <div className="flex items-center justify-between gap-3 p-4 rounded-xl bg-light-error-container text-light-on-error-container dark:bg-red-950/60 dark:text-red-200 border border-light-error/40 text-sm">
          <div className="flex items-center gap-2.5">
            <AlertCircle className="w-5 h-5 shrink-0" />
            <span>{error}</span>
          </div>
          <button
            type="button"
            onClick={() => void load()}
            className="min-h-12 px-3 rounded-lg font-semibold underline"
          >
            Επανάληψη
          </button>
        </div>
      )}

      {loading ? (
        <div className="py-16 flex flex-col items-center justify-center gap-3 text-light-on-surface-variant dark:text-slate-400">
          <Loader2 className="w-8 h-8 animate-spin text-light-primary dark:text-emerald-400" />
          <p className="text-sm font-medium">Υπολογισμός ημερήσιων ειδοποιήσεων...</p>
        </div>
      ) : (
        <>
          {/* 9 Alert Cards Grid */}
          <div className="grid grid-cols-2 md:grid-cols-3 gap-3 sm:gap-4">
            {categories.map((cat) => {
              const selected = selectedKey === cat.key;
              const styles = severityStyles(cat.severity, selected);
              const Icon = CATEGORY_ICONS[cat.key] ?? AlertCircle;
              return (
                <button
                  key={cat.key}
                  type="button"
                  onClick={() => setSelectedKey(selected ? null : cat.key)}
                  className={`text-left p-4 rounded-2xl border transition-all min-h-[104px] flex flex-col justify-between gap-3 ${styles.card}`}
                >
                  <div className="flex items-center justify-between gap-2 w-full">
                    <Icon className={`w-6 h-6 shrink-0 ${styles.icon}`} />
                    <span className={`px-2.5 py-0.5 rounded-full text-xs font-bold ${styles.badge}`}>
                      {cat.count}
                    </span>
                  </div>
                  <span className="font-semibold text-sm sm:text-base leading-snug">{cat.title}</span>
                </button>
              );
            })}
          </div>

          {/* Action List Today */}
          <section className="space-y-3">
            <div className="flex items-center justify-between gap-2">
              <h2 className="text-lg font-bold">
                Λίστα Ενεργειών Σήμερα{' '}
                <span className="text-sm font-normal text-light-on-surface-variant dark:text-slate-400">
                  ({flattenedItems.length})
                </span>
              </h2>
              {selectedKey && (
                <button
                  type="button"
                  onClick={() => setSelectedKey(null)}
                  className="min-h-12 px-3 rounded-xl text-sm font-semibold text-light-primary dark:text-emerald-400 hover:underline"
                >
                  Εμφάνιση όλων
                </button>
              )}
            </div>

            {flattenedItems.length === 0 ? (
              <div className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-8 text-center space-y-2">
                <CheckCircle2 className="w-10 h-10 mx-auto text-light-primary dark:text-emerald-400" />
                <p className="font-semibold">Δεν υπάρχουν εκκρεμείς ενέργειες</p>
                <p className="text-sm text-light-on-surface-variant dark:text-slate-400">
                  Όλα τα ζώα είναι εντός των ορίων για την επιλεγμένη ημερομηνία.
                </p>
              </div>
            ) : (
              <div className="space-y-2.5">
                {flattenedItems.map((item, idx) => (
                  <div
                    key={`${item.cow_id}-${item.categoryTitle}-${idx}`}
                    className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                  >
                    <div className="space-y-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="font-mono font-bold text-base">{item.ear_tag}</span>
                        {item.name && <span className="font-semibold text-base">· {item.name}</span>}
                        <span className="text-xs px-2.5 py-0.5 rounded-full bg-light-surface-subtle dark:bg-slate-800 font-semibold">
                          {item.categoryTitle}
                        </span>
                      </div>
                      <p className="text-sm text-light-on-surface-variant dark:text-slate-400">
                        {item.detail} · Ημ. αναφοράς: {item.reference_date}
                      </p>
                    </div>

                    <button
                      type="button"
                      onClick={() => onOpenCow(item.cow_id)}
                      className="min-h-12 px-4 rounded-xl bg-light-primary-container text-light-on-primary-container dark:bg-emerald-950/70 dark:text-emerald-300 font-semibold text-sm flex items-center justify-center gap-1.5 shrink-0 hover:opacity-90 transition-opacity"
                    >
                      <span>Προβολή Καρτέλας</span>
                      <ChevronRight className="w-4 h-4" />
                    </button>
                  </div>
                ))}
              </div>
            )}
          </section>
        </>
      )}

      {showNewCowModal && (
        <CowFormModal
          onClose={() => setShowNewCowModal(false)}
          onSaved={(cow) => {
            setShowNewCowModal(false);
            onOpenCow(cow.id);
          }}
        />
      )}
    </div>
  );
}
