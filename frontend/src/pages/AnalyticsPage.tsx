import { useCallback, useEffect, useState } from 'react';
import {
  AlertCircle,
  Calendar,
  Loader2,
  Printer,
  TrendingDown,
  TrendingUp,
} from 'lucide-react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Legend,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { fetchHistoricalAnalytics, fetchProjectedAnalytics } from '../api/analytics';
import { ApiError } from '../api/client';
import { useTheme } from '../theme/ThemeProvider';
import type { HistoricalReport, LostDays, ProjectedReport } from '../types';

type AnalyticsTab = 'projected' | 'historical';

function formatVal(v: number | null | undefined, suffix = ''): string {
  if (v == null) return '—';
  return `${v}${suffix}`;
}

export function AnalyticsPage() {
  const { theme } = useTheme();
  const isDark = theme === 'dark';

  const todayISO = new Date().toISOString().slice(0, 10);
  const [tab, setTab] = useState<AnalyticsTab>('projected');
  const [asOf, setAsOf] = useState(todayISO);

  const [historical, setHistorical] = useState<HistoricalReport | null>(null);
  const [projected, setProjected] = useState<ProjectedReport | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      if (tab === 'historical') {
        const res = await fetchHistoricalAnalytics();
        setHistorical(res);
      } else {
        const res = await fetchProjectedAnalytics(asOf);
        setProjected(res);
      }
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα φόρτωσης δεικτών.');
    } finally {
      setLoading(false);
    }
  }, [tab, asOf]);

  useEffect(() => {
    void load();
  }, [load]);

  const activeData = tab === 'historical' ? historical : projected;
  const lostDays: LostDays | undefined = activeData?.lost_days;
  const totalLost = lostDays?.lost_total ?? null;
  const isNegativeTotal = totalLost != null && totalLost < 0;

  const chartData =
    projected?.si_distribution.buckets.map((b) => ({
      name: b.label,
      Πραγματικό: b.pct ?? 0,
      Πρότυπο: b.benchmark_pct,
    })) ?? [];

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Αναπαραγωγικοί Δείκτες</h1>
          <p className="text-sm text-light-on-surface-variant dark:text-slate-400">
            Ανάλυση απόδοσης αναπαραγωγής κοπαδιού
          </p>
        </div>

        <div className="no-print flex flex-wrap items-center gap-2.5">
          {tab === 'projected' && (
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
          )}

          <button
            type="button"
            onClick={() => window.print()}
            className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 hover:bg-light-surface-subtle dark:hover:bg-slate-800 font-semibold text-sm flex items-center gap-2 transition-colors"
          >
            <Printer className="w-4 h-4" />
            <span>Εκτύπωση / PDF</span>
          </button>
        </div>
      </div>

      {/* Mode Tabs */}
      <div className="no-print flex gap-2 p-1 rounded-2xl bg-light-surface-subtle dark:bg-slate-900 border border-light-outline-variant dark:border-slate-800 w-full sm:w-fit">
        <button
          type="button"
          onClick={() => setTab('projected')}
          className={`flex-1 sm:flex-initial min-h-12 px-4 rounded-xl text-sm font-bold transition-colors ${
            tab === 'projected'
              ? 'bg-light-primary text-light-on-primary shadow-sm'
              : 'text-light-on-surface-variant dark:text-slate-300'
          }`}
        >
          Προβλεπόμενοι (Τρέχουσα Γ.Π.)
        </button>
        <button
          type="button"
          onClick={() => setTab('historical')}
          className={`flex-1 sm:flex-initial min-h-12 px-4 rounded-xl text-sm font-bold transition-colors ${
            tab === 'historical'
              ? 'bg-light-primary text-light-on-primary shadow-sm'
              : 'text-light-on-surface-variant dark:text-slate-300'
          }`}
        >
          Ιστορικοί (Προηγ. Γ.Π.)
        </button>
      </div>

      {error && (
        <div className="flex items-center gap-2.5 p-4 rounded-xl bg-light-error-container text-light-on-error-container dark:bg-red-950/60 dark:text-red-200 border border-light-error/40 text-sm">
          <AlertCircle className="w-5 h-5 shrink-0" />
          <span>{error}</span>
        </div>
      )}

      {loading ? (
        <div className="py-16 flex flex-col items-center justify-center gap-3 text-light-on-surface-variant dark:text-slate-400">
          <Loader2 className="w-8 h-8 animate-spin text-light-primary dark:text-emerald-400" />
          <p className="text-sm font-medium">Υπολογισμός δεικτών...</p>
        </div>
      ) : (
        <>
          {/* 4 KPI Cards */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-3 sm:gap-4">
            <div className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 sm:p-5 space-y-1">
              <p className="text-xs font-semibold text-light-on-surface-variant dark:text-slate-400">Μ.Δ.Τ.Σπ.</p>
              <p className="text-2xl sm:text-3xl font-extrabold font-mono">{formatVal(activeData?.mdtsp, ' ημ.')}</p>
              <p className="text-xs text-light-on-surface-variant dark:text-slate-400">Στόχος: 71 ημ.</p>
            </div>

            <div className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 sm:p-5 space-y-1">
              <p className="text-xs font-semibold text-light-on-surface-variant dark:text-slate-400">Σπ/Σ</p>
              <p className="text-2xl sm:text-3xl font-extrabold font-mono">{formatVal(activeData?.sps)}</p>
              <p className="text-xs text-light-on-surface-variant dark:text-slate-400">Στόχος: 1.7</p>
            </div>

            <div className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 sm:p-5 space-y-1">
              <p className="text-xs font-semibold text-light-on-surface-variant dark:text-slate-400">Μ.Δ.Τ.Σ.</p>
              <p className="text-2xl sm:text-3xl font-extrabold font-mono">{formatVal(activeData?.mdts, ' ημ.')}</p>
              <p className="text-xs text-light-on-surface-variant dark:text-slate-400">Στόχος: 86 ημ.</p>
            </div>

            {tab === 'projected' ? (
              <div className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 sm:p-5 space-y-1">
                <p className="text-xs font-semibold text-light-on-surface-variant dark:text-slate-400">
                  Ποσοστό Σύλληψης
                </p>
                <p className="text-2xl sm:text-3xl font-extrabold font-mono">
                  {formatVal(projected?.conception_rate_pct, '%')}
                </p>
                <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                  1ος Τοκετός: {formatVal(projected?.first_calving_age_months, ' μήν.')}
                </p>
              </div>
            ) : (
              <div className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 sm:p-5 space-y-1">
                <p className="text-xs font-semibold text-light-on-surface-variant dark:text-slate-400">
                  Μεσοδιάστημα Τοκετών (CI)
                </p>
                <p className="text-2xl sm:text-3xl font-extrabold font-mono">{formatVal(historical?.ci, ' ημ.')}</p>
                <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                  Επιλέξιμες: {historical?.eligible_cows ?? 0} αγελ.
                </p>
              </div>
            )}
          </div>

          {/* Highlighted Lost / Gained Days Card */}
          <section
            className={`rounded-2xl border p-5 sm:p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 ${
              totalLost == null
                ? 'border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900'
                : isNegativeTotal
                  ? 'border-red-300 dark:border-red-800 bg-red-50/70 dark:bg-red-950/30'
                  : 'border-emerald-300 dark:border-emerald-800 bg-emerald-50/70 dark:bg-emerald-950/30'
            }`}
          >
            <div className="flex items-start gap-3">
              {isNegativeTotal ? (
                <TrendingDown className="w-7 h-7 text-red-600 dark:text-red-400 shrink-0 mt-0.5" />
              ) : (
                <TrendingUp className="w-7 h-7 text-emerald-600 dark:text-emerald-400 shrink-0 mt-0.5" />
              )}
              <div>
                <h2 className="font-bold text-base sm:text-lg">Σύνολο Χαμένων / Κερδισμένων Ημερών</h2>
                <p className="text-xs sm:text-sm text-light-on-surface-variant dark:text-slate-400 mt-0.5">
                  Από Μ.Δ.Τ.Σπ.: {formatVal(lostDays?.lost_mdtsp)} · Από Σπ/Σ: {formatVal(lostDays?.lost_sps)} · Από
                  Μ.Δ.Τ.Σ.: {formatVal(lostDays?.lost_mdts)}
                </p>
              </div>
            </div>
            <div className="text-3xl font-extrabold font-mono">
              {totalLost == null ? '—' : `${totalLost > 0 ? '+' : ''}${totalLost} ημ.`}
            </div>
          </section>

          {/* Grouped Bar Chart for Projected SI Distribution */}
          {tab === 'projected' && (
            <section className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-5 sm:p-6 space-y-4">
              <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                <div>
                  <h2 className="text-lg font-bold">Κατανομή Διαστημάτων Τ.Σ. (%) έναντι Προτύπων</h2>
                  <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                    Σύνολο διαδοχικών ζευγών Τ.Σ.: {projected?.si_distribution.total_intervals ?? 0}
                  </p>
                </div>
              </div>

              <div className="h-72 w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={chartData} margin={{ top: 10, right: 16, left: 0, bottom: 5 }}>
                    <CartesianGrid strokeDasharray="3 3" stroke={isDark ? '#334155' : '#E2E8F0'} />
                    <XAxis dataKey="name" stroke={isDark ? '#94A3B8' : '#475569'} />
                    <YAxis unit="%" stroke={isDark ? '#94A3B8' : '#475569'} />
                    <Tooltip
                      contentStyle={{
                        backgroundColor: isDark ? '#0F172A' : '#FFFFFF',
                        borderColor: isDark ? '#334155' : '#CBD5E1',
                        color: isDark ? '#F1F5F9' : '#0F172A',
                        borderRadius: '12px',
                      }}
                    />
                    <Legend />
                    <Bar dataKey="Πραγματικό" fill={isDark ? '#10B981' : '#15803D'} radius={[6, 6, 0, 0]} />
                    <Bar dataKey="Πρότυπο" fill={isDark ? '#60A5FA' : '#2563EB'} radius={[6, 6, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              </div>
            </section>
          )}
        </>
      )}
    </div>
  );
}
