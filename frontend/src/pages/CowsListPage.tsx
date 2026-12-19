import { useCallback, useEffect, useState } from 'react';
import {
  AlertCircle,
  ChevronLeft,
  ChevronRight,
  Download,
  Loader2,
  Plus,
  Search,
} from 'lucide-react';
import { fetchCows, getCowsCsvUrl } from '../api/cows';
import { ApiError } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { CowFormModal } from '../components/CowFormModal';
import { COW_STATUS_LABELS_EL, type Cow, type CowStatus } from '../types';

interface CowsListPageProps {
  onOpenCow: (cowId: number) => void;
}

const STATUS_FILTERS: Array<{ value: string; label: string }> = [
  { value: 'all', label: 'Όλες' },
  { value: 'active', label: 'Ενεργές' },
  { value: 'dry', label: 'Ξηρά Περίοδος' },
  { value: 'archived', label: 'Αρχειοθετημένες' },
];

export function statusBadgeClass(status: CowStatus): string {
  switch (status) {
    case 'active':
      return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300';
    case 'dry':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-950/70 dark:text-amber-300';
    case 'archived':
      return 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300';
  }
}

export function CowsListPage({ onOpenCow }: CowsListPageProps) {
  const { hasRole } = useAuth();
  const canCreate = hasRole('admin', 'farmer');

  const [searchInput, setSearchInput] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [status, setStatus] = useState('active');
  const [page, setPage] = useState(1);
  const limit = 25;

  const [items, setItems] = useState<Cow[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showNewModal, setShowNewModal] = useState(false);

  useEffect(() => {
    const t = window.setTimeout(() => {
      setDebouncedSearch(searchInput.trim());
      setPage(1);
    }, 300);
    return () => window.clearTimeout(t);
  }, [searchInput]);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetchCows({
        search: debouncedSearch,
        status,
        page,
        limit,
      });
      setItems(res.items);
      setTotal(res.total);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα φόρτωσης κοπαδιού.');
    } finally {
      setLoading(false);
    }
  }, [debouncedSearch, status, page]);

  useEffect(() => {
    void load();
  }, [load]);

  const totalPages = Math.max(1, Math.ceil(total / limit));

  return (
    <div className="space-y-5">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Κοπάδι Αγελάδων</h1>
          <p className="text-sm text-light-on-surface-variant dark:text-slate-400">
            Σύνολο: {total} {total === 1 ? 'ζώο' : 'ζώα'}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <a
            href={getCowsCsvUrl(status)}
            className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 hover:bg-light-surface-subtle dark:hover:bg-slate-800 font-semibold text-sm flex items-center gap-2 transition-colors"
          >
            <Download className="w-4 h-4" />
            <span>Εξαγωγή CSV</span>
          </a>

          {canCreate && (
            <button
              type="button"
              onClick={() => setShowNewModal(true)}
              className="min-h-12 px-4 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold text-sm flex items-center gap-2 transition-colors"
            >
              <Plus className="w-5 h-5" />
              <span>Νέα Αγελάδα</span>
            </button>
          )}
        </div>
      </div>

      {/* Search Bar */}
      <div className="relative">
        <Search className="w-5 h-5 text-light-on-surface-variant dark:text-slate-400 absolute left-4 top-1/2 -translate-y-1/2" />
        <input
          type="search"
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
          placeholder="Αναζήτηση με ενώτιο ή όνομα..."
          className="w-full min-h-[52px] pl-12 pr-4 rounded-2xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 text-base focus:outline-none focus:ring-2 focus:ring-light-primary dark:focus:ring-emerald-500"
        />
      </div>

      {/* Status Filter Chips */}
      <div className="flex items-center gap-2 overflow-x-auto pb-1">
        {STATUS_FILTERS.map((f) => {
          const active = status === f.value;
          return (
            <button
              key={f.value}
              type="button"
              onClick={() => {
                setStatus(f.value);
                setPage(1);
              }}
              className={`min-h-12 px-4 rounded-full text-sm font-semibold whitespace-nowrap border transition-colors ${
                active
                  ? 'bg-light-primary text-light-on-primary border-light-primary'
                  : 'bg-light-surface dark:bg-slate-900 border-light-outline-variant dark:border-slate-700 text-light-on-surface-variant dark:text-slate-300 hover:bg-light-surface-subtle dark:hover:bg-slate-800'
              }`}
            >
              {f.label}
            </button>
          );
        })}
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
          <p className="text-sm font-medium">Φόρτωση κοπαδιού...</p>
        </div>
      ) : items.length === 0 ? (
        <div className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-8 text-center">
          <p className="font-semibold">Δεν βρέθηκαν αγελάδες</p>
          <p className="text-sm text-light-on-surface-variant dark:text-slate-400 mt-1">
            Δοκιμάστε διαφορετικό όρο αναζήτησης ή φίλτρο κατάστασης.
          </p>
        </div>
      ) : (
        <>
          {/* Mobile View: Tappable Cards */}
          <div className="md:hidden space-y-3">
            {items.map((cow) => (
              <button
                key={cow.id}
                type="button"
                onClick={() => onOpenCow(cow.id)}
                className="w-full text-left rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 flex items-center justify-between gap-3 active:scale-[0.99] transition-transform"
              >
                <div className="space-y-1.5 min-w-0">
                  <div className="flex items-center gap-2 flex-wrap">
                    <span className="font-mono font-bold text-base">{cow.ear_tag}</span>
                    <span className={`text-xs px-2.5 py-0.5 rounded-full font-semibold ${statusBadgeClass(cow.status)}`}>
                      {COW_STATUS_LABELS_EL[cow.status]}
                    </span>
                  </div>
                  <p className="font-semibold text-sm truncate">{cow.name || 'Χωρίς όνομα'}</p>
                  <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                    Γέννηση: {cow.birth_date}
                    {cow.breed_code != null ? ` · Φυλή: ${cow.breed_code}` : ''}
                  </p>
                </div>
                <ChevronRight className="w-5 h-5 text-light-on-surface-variant dark:text-slate-400 shrink-0" />
              </button>
            ))}
          </div>

          {/* Desktop View: Table */}
          <div className="hidden md:block rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 overflow-hidden">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b border-light-outline-variant dark:border-slate-800 bg-light-surface-subtle dark:bg-slate-800/60 text-xs uppercase tracking-wider text-light-on-surface-variant dark:text-slate-400">
                  <th className="py-3.5 px-4 font-semibold">Ενώτιο</th>
                  <th className="py-3.5 px-4 font-semibold">Όνομα</th>
                  <th className="py-3.5 px-4 font-semibold">Φυλή</th>
                  <th className="py-3.5 px-4 font-semibold">Ημ. Γέννησης</th>
                  <th className="py-3.5 px-4 font-semibold">Κατάσταση</th>
                  <th className="py-3.5 px-4 font-semibold text-right">Ενέργεια</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-light-outline-variant/60 dark:divide-slate-800 text-sm">
                {items.map((cow) => (
                  <tr
                    key={cow.id}
                    onClick={() => onOpenCow(cow.id)}
                    className="hover:bg-light-surface-subtle/60 dark:hover:bg-slate-800/40 cursor-pointer transition-colors"
                  >
                    <td className="py-3.5 px-4 font-mono font-bold">{cow.ear_tag}</td>
                    <td className="py-3.5 px-4 font-medium">{cow.name || '—'}</td>
                    <td className="py-3.5 px-4">{cow.breed_code ?? '—'}</td>
                    <td className="py-3.5 px-4 font-mono">{cow.birth_date}</td>
                    <td className="py-3.5 px-4">
                      <span className={`inline-block text-xs px-2.5 py-1 rounded-full font-semibold ${statusBadgeClass(cow.status)}`}>
                        {COW_STATUS_LABELS_EL[cow.status]}
                      </span>
                    </td>
                    <td className="py-3.5 px-4 text-right">
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          onOpenCow(cow.id);
                        }}
                        className="min-h-10 px-3 rounded-lg font-semibold text-light-primary dark:text-emerald-400 hover:underline"
                      >
                        Καρτέλα →
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {totalPages > 1 && (
            <div className="flex items-center justify-between gap-4 pt-2">
              <button
                type="button"
                disabled={page <= 1}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 disabled:opacity-40 font-semibold text-sm flex items-center gap-1.5"
              >
                <ChevronLeft className="w-4 h-4" />
                <span>Προηγούμενη</span>
              </button>
              <span className="text-sm font-medium text-light-on-surface-variant dark:text-slate-400">
                Σελίδα {page} από {totalPages}
              </span>
              <button
                type="button"
                disabled={page >= totalPages}
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 disabled:opacity-40 font-semibold text-sm flex items-center gap-1.5"
              >
                <span>Επόμενη</span>
                <ChevronRight className="w-4 h-4" />
              </button>
            </div>
          )}
        </>
      )}

      {showNewModal && (
        <CowFormModal
          onClose={() => setShowNewModal(false)}
          onSaved={(cow) => {
            setShowNewModal(false);
            onOpenCow(cow.id);
          }}
        />
      )}
    </div>
  );
}
