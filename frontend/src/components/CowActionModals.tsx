import React, { useState } from 'react';
import { AlertCircle, Loader2, X } from 'lucide-react';
import {
  createCalving,
  createInsemination,
  createNote,
  upsertLactation,
  upsertPedigree,
} from '../api/cows';
import { ApiError } from '../api/client';
import {
  PEDIGREE_RELATION_LABELS_EL,
  type PedigreeEntry,
  type PedigreeRelation,
} from '../types';

interface ModalWrapperProps {
  title: string;
  onClose: () => void;
  children: React.ReactNode;
}

function ModalWrapper({ title, onClose, children }: ModalWrapperProps) {
  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 p-0 sm:p-4" onClick={onClose}>
      <div
        className="w-full sm:max-w-lg max-h-[90vh] overflow-y-auto rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-slate-900 border border-light-outline-variant dark:border-slate-800 p-5 sm:p-6 space-y-4 shadow-xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-light-outline-variant dark:border-slate-800 pb-3">
          <h2 className="text-xl font-bold">{title}</h2>
          <button
            type="button"
            onClick={onClose}
            aria-label="Κλείσιμο"
            className="min-h-12 min-w-12 rounded-xl flex items-center justify-center hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <X className="w-5 h-5" />
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}

function ErrorAlert({ message }: { message: string | null }) {
  if (!message) return null;
  return (
    <div className="flex items-start gap-2.5 p-3.5 rounded-xl bg-light-error-container text-light-on-error-container dark:bg-red-950/60 dark:text-red-200 border border-light-error/40 text-sm">
      <AlertCircle className="w-5 h-5 shrink-0 mt-0.5" />
      <span>{message}</span>
    </div>
  );
}

export function InseminationModal({
  cowId,
  defaultCycle,
  onClose,
  onSaved,
}: {
  cowId: number;
  defaultCycle: number;
  onClose: () => void;
  onSaved: () => void;
}) {
  const today = new Date().toISOString().slice(0, 10);
  const [cycleNumber, setCycleNumber] = useState(String(defaultCycle));
  const [aiDate, setAIDate] = useState(today);
  const [bullCode, setBullCode] = useState('');
  const [bullName, setBullName] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      await createInsemination(cowId, {
        cycle_number: Number(cycleNumber),
        ai_date: aiDate,
        bull_code: bullCode.trim() || null,
        bull_name: bullName.trim() || null,
        pregnancy_result: 'pending',
      });
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα καταχώρησης Τ.Σ.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ModalWrapper title="Καταχώρηση Τ.Σ." onClose={onClose}>
      <ErrorAlert message={error} />
      <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-semibold mb-1">Κύκλος *</label>
            <input
              type="number"
              min={1}
              required
              value={cycleNumber}
              onChange={(e) => setCycleNumber(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold mb-1">Ημερομηνία Τ.Σ. *</label>
            <input
              type="date"
              required
              value={aiDate}
              onChange={(e) => setAIDate(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-semibold mb-1">Κωδικός Ταύρου</label>
            <input
              type="text"
              value={bullCode}
              onChange={(e) => setBullCode(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold mb-1">Όνομα Ταύρου</label>
            <input
              type="text"
              value={bullName}
              onChange={(e) => setBullName(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
        </div>
        <button
          type="submit"
          disabled={submitting}
          className="w-full min-h-12 px-5 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold flex items-center justify-center gap-2"
        >
          {submitting && <Loader2 className="w-5 h-5 animate-spin" />}
          <span>Αποθήκευση Τ.Σ.</span>
        </button>
      </form>
    </ModalWrapper>
  );
}

export function CalvingModal({
  cowId,
  defaultCycle,
  onClose,
  onSaved,
}: {
  cowId: number;
  defaultCycle: number;
  onClose: () => void;
  onSaved: () => void;
}) {
  const today = new Date().toISOString().slice(0, 10);
  const [cycleNumber, setCycleNumber] = useState(String(defaultCycle));
  const [calvingDate, setCalvingDate] = useState(today);
  const [multiplicity, setMultiplicity] = useState('1');
  const [male1, setMale1] = useState('');
  const [female1, setFemale1] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      await createCalving(cowId, {
        cycle_number: Number(cycleNumber),
        calving_date: calvingDate,
        multiplicity: Number(multiplicity) || 1,
        male_calf_1_code: male1.trim() || null,
        female_calf_1_code: female1.trim() || null,
      });
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα καταχώρησης τοκετού.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ModalWrapper title="Καταχώρηση Τοκετού" onClose={onClose}>
      <ErrorAlert message={error} />
      <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div>
            <label className="block text-sm font-semibold mb-1">Αρ. Τοκετού *</label>
            <input
              type="number"
              min={1}
              required
              value={cycleNumber}
              onChange={(e) => setCycleNumber(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold mb-1">Ημερομηνία *</label>
            <input
              type="date"
              required
              value={calvingDate}
              onChange={(e) => setCalvingDate(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold mb-1">Πολυδυμία</label>
            <input
              type="number"
              min={1}
              value={multiplicity}
              onChange={(e) => setMultiplicity(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-semibold mb-1">Κωδ. Αρσενικού 1</label>
            <input
              type="text"
              value={male1}
              onChange={(e) => setMale1(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold mb-1">Κωδ. Θηλυκού 1</label>
            <input
              type="text"
              value={female1}
              onChange={(e) => setFemale1(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
        </div>
        <button
          type="submit"
          disabled={submitting}
          className="w-full min-h-12 px-5 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold flex items-center justify-center gap-2"
        >
          {submitting && <Loader2 className="w-5 h-5 animate-spin" />}
          <span>Αποθήκευση Τοκετού</span>
        </button>
      </form>
    </ModalWrapper>
  );
}

export function LactationModal({
  cowId,
  defaultLactation,
  onClose,
  onSaved,
}: {
  cowId: number;
  defaultLactation: number;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [lactationNumber, setLactationNumber] = useState(String(defaultLactation));
  const [milk305, setMilk305] = useState('');
  const [fat305Pct, setFat305Pct] = useState('');
  const [protein305Pct, setProtein305Pct] = useState('');
  const [actualDays, setActualDays] = useState('');
  const [actualMilk, setActualMilk] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const toNum = (s: string) => (s.trim() === '' ? null : Number(s));

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      await upsertLactation(cowId, {
        lactation_number: Number(lactationNumber),
        milk_305_kg: toNum(milk305),
        fat_305_kg: null,
        fat_305_pct: toNum(fat305Pct),
        protein_305_kg: null,
        protein_305_pct: toNum(protein305Pct),
        actual_days: toNum(actualDays),
        actual_milk_kg: toNum(actualMilk),
        actual_fat_kg: null,
        actual_fat_pct: null,
        actual_protein_kg: null,
        actual_protein_pct: null,
      });
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα αποθήκευσης γαλακτομέτρησης.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ModalWrapper title="Γαλακτομέτρηση (Γ.Π.)" onClose={onClose}>
      <ErrorAlert message={error} />
      <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
        <div>
          <label className="block text-sm font-semibold mb-1">Αριθμός Γ.Π. *</label>
          <input
            type="number"
            min={1}
            required
            value={lactationNumber}
            onChange={(e) => setLactationNumber(e.target.value)}
            className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
          />
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div>
            <label className="block text-sm font-semibold mb-1">Γάλα 305 (kg)</label>
            <input
              type="number"
              step="0.1"
              min={0}
              value={milk305}
              onChange={(e) => setMilk305(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold mb-1">Λίπος %</label>
            <input
              type="number"
              step="0.01"
              min={0}
              max={100}
              value={fat305Pct}
              onChange={(e) => setFat305Pct(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold mb-1">Πρωτεΐνη %</label>
            <input
              type="number"
              step="0.01"
              min={0}
              max={100}
              value={protein305Pct}
              onChange={(e) => setProtein305Pct(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-semibold mb-1">Πραγματικές Ημέρες</label>
            <input
              type="number"
              min={0}
              value={actualDays}
              onChange={(e) => setActualDays(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
          <div>
            <label className="block text-sm font-semibold mb-1">Πραγμ. Γάλα (kg)</label>
            <input
              type="number"
              step="0.1"
              min={0}
              value={actualMilk}
              onChange={(e) => setActualMilk(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>
        </div>
        <button
          type="submit"
          disabled={submitting}
          className="w-full min-h-12 px-5 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold flex items-center justify-center gap-2"
        >
          {submitting && <Loader2 className="w-5 h-5 animate-spin" />}
          <span>Αποθήκευση Γαλακτομέτρησης</span>
        </button>
      </form>
    </ModalWrapper>
  );
}

export function NoteModal({
  cowId,
  onClose,
  onSaved,
}: {
  cowId: number;
  onClose: () => void;
  onSaved: () => void;
}) {
  const today = new Date().toISOString().slice(0, 10);
  const [noteDate, setNoteDate] = useState(today);
  const [content, setContent] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!content.trim()) {
      setError('Γράψτε το κείμενο της παρατήρησης.');
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await createNote(cowId, { content: content.trim(), note_date: noteDate });
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα αποθήκευσης παρατήρησης.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ModalWrapper title="Νέα Παρατήρηση" onClose={onClose}>
      <ErrorAlert message={error} />
      <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
        <div>
          <label className="block text-sm font-semibold mb-1">Ημερομηνία</label>
          <input
            type="date"
            value={noteDate}
            onChange={(e) => setNoteDate(e.target.value)}
            className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
          />
        </div>
        <div>
          <label className="block text-sm font-semibold mb-1">Παρατήρηση *</label>
          <textarea
            rows={4}
            required
            value={content}
            onChange={(e) => setContent(e.target.value)}
            placeholder="Περιγραφή κτηνιατρικού ελέγχου, συμπεριφοράς ή φαρμακευτικής αγωγής..."
            className="w-full p-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
          />
        </div>
        <button
          type="submit"
          disabled={submitting}
          className="w-full min-h-12 px-5 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold flex items-center justify-center gap-2"
        >
          {submitting && <Loader2 className="w-5 h-5 animate-spin" />}
          <span>Αποθήκευση Παρατήρησης</span>
        </button>
      </form>
    </ModalWrapper>
  );
}

const ALL_RELATIONS: PedigreeRelation[] = [
  'sire',
  'paternal_grandsire',
  'paternal_granddam',
  'dam',
  'maternal_grandsire',
  'maternal_granddam',
];

export function PedigreeModal({
  cowId,
  existing,
  onClose,
  onSaved,
}: {
  cowId: number;
  existing: PedigreeEntry[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const initialMap = new Map(existing.map((e) => [e.relation, e]));
  const [entries, setEntries] = useState<PedigreeEntry[]>(() =>
    ALL_RELATIONS.map((rel) => {
      const found = initialMap.get(rel);
      return (
        found ?? {
          relation: rel,
          code: null,
          name: null,
          breed_code: null,
          birth_date: null,
          genetic_index: null,
        }
      );
    }),
  );
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const updateField = (idx: number, patch: Partial<PedigreeEntry>) => {
    setEntries((prev) => prev.map((item, i) => (i === idx ? { ...item, ...patch } : item)));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      await upsertPedigree(cowId, entries);
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα αποθήκευσης γενεαλογίας.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ModalWrapper title="Επεξεργασία Γενεαλογίας (2 Γενεών)" onClose={onClose}>
      <ErrorAlert message={error} />
      <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
        {entries.map((entry, idx) => (
          <div key={entry.relation} className="p-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 space-y-2.5">
            <p className="font-bold text-sm">{PEDIGREE_RELATION_LABELS_EL[entry.relation]}</p>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
              <input
                type="text"
                placeholder="Κωδικός"
                value={entry.code ?? ''}
                onChange={(e) => updateField(idx, { code: e.target.value.trim() || null })}
                className="min-h-11 px-3 rounded-lg border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800 text-sm"
              />
              <input
                type="text"
                placeholder="Όνομα"
                value={entry.name ?? ''}
                onChange={(e) => updateField(idx, { name: e.target.value.trim() || null })}
                className="min-h-11 px-3 rounded-lg border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800 text-sm"
              />
              <input
                type="number"
                step="0.1"
                placeholder="Δείκτης"
                value={entry.genetic_index ?? ''}
                onChange={(e) =>
                  updateField(idx, {
                    genetic_index: e.target.value.trim() === '' ? null : Number(e.target.value),
                  })
                }
                className="min-h-11 px-3 rounded-lg border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800 text-sm"
              />
            </div>
          </div>
        ))}
        <button
          type="submit"
          disabled={submitting}
          className="w-full min-h-12 px-5 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold flex items-center justify-center gap-2"
        >
          {submitting && <Loader2 className="w-5 h-5 animate-spin" />}
          <span>Αποθήκευση Γενεαλογίας</span>
        </button>
      </form>
    </ModalWrapper>
  );
}
