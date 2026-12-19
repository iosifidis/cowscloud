import React, { useState } from 'react';
import { AlertCircle, Loader2, X } from 'lucide-react';
import { createCow, updateCow, type CowPayload } from '../api/cows';
import { ApiError } from '../api/client';
import type { Cow } from '../types';

interface CowFormModalProps {
  cow?: Cow;
  onClose: () => void;
  onSaved: (cow: Cow) => void;
}

export function CowFormModal({ cow, onClose, onSaved }: CowFormModalProps) {
  const isEdit = Boolean(cow);
  const [earTag, setEarTag] = useState(cow?.ear_tag ?? '');
  const [name, setName] = useState(cow?.name ?? '');
  const [breedCode, setBreedCode] = useState(cow?.breed_code != null ? String(cow.breed_code) : '');
  const [birthDate, setBirthDate] = useState(cow?.birth_date ?? '');
  const [status, setStatus] = useState<'active' | 'dry' | 'archived'>(cow?.status ?? 'active');
  const [sireCode, setSireCode] = useState(cow?.sire_code ?? '');
  const [sireName, setSireName] = useState(cow?.sire_name ?? '');
  const [damCode, setDamCode] = useState(cow?.dam_code ?? '');
  const [damName, setDamName] = useState(cow?.dam_name ?? '');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!earTag.trim() || !birthDate) {
      setError('Το ενώτιο και η ημερομηνία γέννησης είναι υποχρεωτικά.');
      return;
    }

    const payload: CowPayload = {
      ear_tag: earTag.trim(),
      name: name.trim() || null,
      breed_code: breedCode.trim() ? Number(breedCode.trim()) : null,
      birth_date: birthDate,
      status,
      sire_code: sireCode.trim() || null,
      sire_name: sireName.trim() || null,
      dam_code: damCode.trim() || null,
      dam_name: damName.trim() || null,
    };

    setSubmitting(true);
    setError(null);
    try {
      const saved = isEdit && cow ? await updateCow(cow.id, payload) : await createCow(payload);
      onSaved(saved);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα αποθήκευσης αγελάδας.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 p-0 sm:p-4" onClick={onClose}>
      <div
        className="w-full sm:max-w-lg max-h-[90vh] overflow-y-auto rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-slate-900 border border-light-outline-variant dark:border-slate-800 p-5 sm:p-6 space-y-5 shadow-xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-light-outline-variant dark:border-slate-800 pb-3">
          <h2 className="text-xl font-bold">{isEdit ? 'Επεξεργασία Αγελάδας' : 'Νέα Αγελάδα'}</h2>
          <button
            type="button"
            onClick={onClose}
            aria-label="Κλείσιμο"
            className="min-h-12 min-w-12 rounded-xl flex items-center justify-center hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {error && (
          <div className="flex items-start gap-2.5 p-3.5 rounded-xl bg-light-error-container text-light-on-error-container dark:bg-red-950/60 dark:text-red-200 border border-light-error/40 text-sm">
            <AlertCircle className="w-5 h-5 shrink-0 mt-0.5" />
            <span>{error}</span>
          </div>
        )}

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-semibold mb-1">Ενώτιο (Κωδικός) *</label>
              <input
                type="text"
                required
                value={earTag}
                onChange={(e) => setEarTag(e.target.value)}
                placeholder="π.χ. EL-1042"
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
            <div>
              <label className="block text-sm font-semibold mb-1">Όνομα</label>
              <input
                type="text"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="π.χ. Αστέρω"
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div>
              <label className="block text-sm font-semibold mb-1">Ημ. Γέννησης *</label>
              <input
                type="date"
                required
                value={birthDate}
                onChange={(e) => setBirthDate(e.target.value)}
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
            <div>
              <label className="block text-sm font-semibold mb-1">Κωδ. Φυλής</label>
              <input
                type="number"
                min={0}
                value={breedCode}
                onChange={(e) => setBreedCode(e.target.value)}
                placeholder="π.χ. 1"
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
            <div>
              <label className="block text-sm font-semibold mb-1">Κατάσταση</label>
              <select
                value={status}
                onChange={(e) => setStatus(e.target.value as 'active' | 'dry' | 'archived')}
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              >
                <option value="active">Ενεργή</option>
                <option value="dry">Ξηρά Περίοδος</option>
                {isEdit && <option value="archived">Αρχειοθετημένη</option>}
              </select>
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-semibold mb-1">Κωδ. Πατέρα</label>
              <input
                type="text"
                value={sireCode}
                onChange={(e) => setSireCode(e.target.value)}
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
            <div>
              <label className="block text-sm font-semibold mb-1">Όνομα Πατέρα</label>
              <input
                type="text"
                value={sireName}
                onChange={(e) => setSireName(e.target.value)}
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
            <div>
              <label className="block text-sm font-semibold mb-1">Κωδ. Μητέρας</label>
              <input
                type="text"
                value={damCode}
                onChange={(e) => setDamCode(e.target.value)}
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
            <div>
              <label className="block text-sm font-semibold mb-1">Όνομα Μητέρας</label>
              <input
                type="text"
                value={damName}
                onChange={(e) => setDamName(e.target.value)}
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
          </div>

          <div className="flex flex-col-reverse sm:flex-row gap-3 pt-2">
            <button
              type="button"
              onClick={onClose}
              className="w-full sm:w-auto min-h-12 px-5 rounded-xl border border-light-outline-variant dark:border-slate-700 font-semibold"
            >
              Ακύρωση
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="w-full sm:flex-1 min-h-12 px-5 rounded-xl bg-light-primary hover:bg-light-primary-hover disabled:opacity-60 text-light-on-primary font-bold flex items-center justify-center gap-2"
            >
              {submitting && <Loader2 className="w-5 h-5 animate-spin" />}
              <span>{isEdit ? 'Αποθήκευση Αλλαγών' : 'Καταχώρηση Αγελάδας'}</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
