import React, { useCallback, useEffect, useState } from 'react';
import { AlertCircle, CheckCircle2, Info, Loader2, Save } from 'lucide-react';
import { fetchSettings, updateSettings } from '../api/admin';
import { ApiError } from '../api/client';
import { useAuth } from '../auth/AuthContext';

const SETTING_LABELS_EL: Array<{ key: string; label: string }> = [
  { key: 'gestation_days', label: 'Διάρκεια κυοφορίας (ημέρες)' },
  { key: 'heifer_estrus_min_days', label: 'Μοσχίδες για οίστρο — Ελάχιστη ηλικία (ημέρες)' },
  { key: 'postpartum_estrus_min_days', label: 'Οίστρος μετά τοκετό — Από (ημέρες)' },
  { key: 'postpartum_estrus_max_days', label: 'Οίστρος μετά τοκετό — Έως (ημέρες)' },
  { key: 'post_ai_estrus_min_days', label: 'Οίστρος μετά Τ.Σ. — Από (ημέρες)' },
  { key: 'post_ai_estrus_max_days', label: 'Οίστρος μετά Τ.Σ. — Έως (ημέρες)' },
  { key: 'first_ai_min_days', label: 'Για 1η Τ.Σ. — Από (ημέρες μετά τοκετό)' },
  { key: 'first_ai_max_days', label: 'Για 1η Τ.Σ. — Έως (ημέρες μετά τοκετό)' },
  { key: 'delayed_ai_min_days', label: 'Καθυστέρηση 1ης Τ.Σ. — Από (ημέρες)' },
  { key: 'delayed_ai_max_days', label: 'Καθυστέρηση 1ης Τ.Σ. — Έως (ημέρες)' },
  { key: 'preg_check_min_days', label: 'Έλεγχος εγκυμοσύνης — Από (ημέρες μετά Τ.Σ.)' },
  { key: 'preg_check_max_days', label: 'Έλεγχος εγκυμοσύνης — Έως (ημέρες μετά Τ.Σ.)' },
  { key: 'abnormal_cycle_min_days', label: 'Ανώμαλος οιστρικός κύκλος — Κάτω όριο (ημέρες)' },
  { key: 'abnormal_cycle_max_days', label: 'Ανώμαλος οιστρικός κύκλος — Άνω όριο (ημέρες)' },
  { key: 'dry_off_min_days', label: 'Ξηρά περίοδος — Από (ημέρες μετά Τ.Σ.)' },
  { key: 'dry_off_max_days', label: 'Ξηρά περίοδος — Έως (ημέρες μετά Τ.Σ.)' },
  { key: 'calving_due_min_days', label: 'Οφειλόμενος τοκετός — Από (ημέρες μετά Τ.Σ.)' },
  { key: 'calving_due_max_days', label: 'Οφειλόμενος τοκετός — Έως (ημέρες μετά Τ.Σ.)' },
];

export function SettingsPage() {
  const { hasRole } = useAuth();
  const isAdmin = hasRole('admin');

  const [values, setValues] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [savedMsg, setSavedMsg] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetchSettings();
      setValues(res);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα φόρτωσης ρυθμίσεων.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!isAdmin) return;
    setSaving(true);
    setError(null);
    setSavedMsg(null);
    try {
      const updated = await updateSettings(values);
      setValues(updated);
      setSavedMsg('Οι ρυθμίσεις αποθηκεύτηκαν επιτυχώς.');
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα αποθήκευσης ρυθμίσεων.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="space-y-5 max-w-3xl">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Ρυθμίσεις Μονάδας</h1>
        <p className="text-sm text-light-on-surface-variant dark:text-slate-400">
          Παράμετροι κυοφορίας και όρια ημερήσιων ειδοποιήσεων
        </p>
      </div>

      {!isAdmin && (
        <div className="flex items-start gap-2.5 p-4 rounded-xl bg-blue-50 dark:bg-blue-950/40 text-blue-900 dark:text-blue-200 border border-blue-200 dark:border-blue-800 text-sm">
          <Info className="w-5 h-5 shrink-0 mt-0.5" />
          <span>Προβολή μόνο για ανάγνωση. Μόνο ο Διαχειριστής μπορεί να τροποποιήσει τα όρια.</span>
        </div>
      )}

      {error && (
        <div className="flex items-center gap-2.5 p-4 rounded-xl bg-light-error-container text-light-on-error-container dark:bg-red-950/60 dark:text-red-200 border border-light-error/40 text-sm">
          <AlertCircle className="w-5 h-5 shrink-0" />
          <span>{error}</span>
        </div>
      )}

      {savedMsg && (
        <div className="flex items-center gap-2.5 p-4 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 text-emerald-900 dark:text-emerald-200 border border-emerald-300 dark:border-emerald-800 text-sm">
          <CheckCircle2 className="w-5 h-5 shrink-0" />
          <span>{savedMsg}</span>
        </div>
      )}

      {loading ? (
        <div className="py-16 flex flex-col items-center justify-center gap-3 text-light-on-surface-variant dark:text-slate-400">
          <Loader2 className="w-8 h-8 animate-spin text-light-primary dark:text-emerald-400" />
          <p className="text-sm font-medium">Φόρτωση ρυθμίσεων...</p>
        </div>
      ) : (
        <form
          onSubmit={(e) => void handleSubmit(e)}
          className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-5 sm:p-6 space-y-4"
        >
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            {SETTING_LABELS_EL.map((item) => (
              <div key={item.key}>
                <label htmlFor={item.key} className="block text-sm font-semibold mb-1">
                  {item.label}
                </label>
                <input
                  id={item.key}
                  type="number"
                  min={1}
                  disabled={!isAdmin || saving}
                  value={values[item.key] ?? ''}
                  onChange={(e) => setValues((prev) => ({ ...prev, [item.key]: e.target.value }))}
                  className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800 disabled:opacity-60 font-mono"
                />
              </div>
            ))}
          </div>

          {isAdmin && (
            <div className="pt-2">
              <button
                type="submit"
                disabled={saving}
                className="w-full sm:w-auto min-h-12 px-6 rounded-xl bg-light-primary hover:bg-light-primary-hover disabled:opacity-60 text-light-on-primary font-bold flex items-center justify-center gap-2"
              >
                {saving ? <Loader2 className="w-5 h-5 animate-spin" /> : <Save className="w-5 h-5" />}
                <span>Αποθήκευση Ρυθμίσεων</span>
              </button>
            </div>
          )}
        </form>
      )}
    </div>
  );
}
