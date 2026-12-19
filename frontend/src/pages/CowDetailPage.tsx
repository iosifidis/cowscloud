import { useCallback, useEffect, useState } from 'react';
import {
  AlertCircle,
  Archive,
  ArrowLeft,
  Baby,
  Check,
  Edit3,
  FileText,
  GitBranch,
  Loader2,
  Milk,
  Printer,
  Syringe,
  X,
} from 'lucide-react';
import { archiveCow, fetchCowDetail, updateInsemination } from '../api/cows';
import { ApiError } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { CowFormModal } from '../components/CowFormModal';
import {
  CalvingModal,
  InseminationModal,
  LactationModal,
  NoteModal,
  PedigreeModal,
} from '../components/CowActionModals';
import { statusBadgeClass } from './CowsListPage';
import {
  COW_STATUS_LABELS_EL,
  PEDIGREE_RELATION_LABELS_EL,
  PREGNANCY_RESULT_LABELS_EL,
  type CowDetail,
  type PregnancyResult,
} from '../types';

interface CowDetailPageProps {
  cowId: number;
  onBack: () => void;
}

type DetailTab = 'reproduction' | 'production' | 'pedigree' | 'notes';
type ActiveModal = null | 'edit' | 'ai' | 'calving' | 'lactation' | 'note' | 'pedigree';

export function CowDetailPage({ cowId, onBack }: CowDetailPageProps) {
  const { hasRole } = useAuth();
  const canEditCow = hasRole('admin', 'farmer');
  const canRecordStaff = hasRole('admin', 'farmer', 'worker');

  const [detail, setDetail] = useState<CowDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [tab, setTab] = useState<DetailTab>('reproduction');
  const [modal, setModal] = useState<ActiveModal>(null);
  const [updatingAIId, setUpdatingAIId] = useState<number | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetchCowDetail(cowId);
      setDetail(res);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα φόρτωσης καρτέλας.');
    } finally {
      setLoading(false);
    }
  }, [cowId]);

  useEffect(() => {
    void load();
  }, [load]);

  const handleArchive = async () => {
    if (!detail) return;
    if (!window.confirm(`Να αρχειοθετηθεί η αγελάδα ${detail.cow.ear_tag};`)) return;
    try {
      await archiveCow(cowId);
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Αδυναμία αρχειοθέτησης.');
    }
  };

  const handlePregnancyUpdate = async (aiId: number, result: PregnancyResult) => {
    setUpdatingAIId(aiId);
    try {
      await updateInsemination(aiId, { pregnancy_result: result });
      await load();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα ενημέρωσης εγκυμοσύνης.');
    } finally {
      setUpdatingAIId(null);
    }
  };

  if (loading) {
    return (
      <div className="py-16 flex flex-col items-center justify-center gap-3 text-light-on-surface-variant dark:text-slate-400">
        <Loader2 className="w-8 h-8 animate-spin text-light-primary dark:text-emerald-400" />
        <p className="text-sm font-medium">Φόρτωση καρτέλας ζώου...</p>
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div className="space-y-4">
        <button
          type="button"
          onClick={onBack}
          className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 font-semibold text-sm inline-flex items-center gap-2"
        >
          <ArrowLeft className="w-4 h-4" />
          <span>Κοπάδι</span>
        </button>
        <div className="p-4 rounded-xl bg-light-error-container text-light-on-error-container dark:bg-red-950/60 dark:text-red-200 border border-light-error/40 flex items-center gap-2.5 text-sm">
          <AlertCircle className="w-5 h-5 shrink-0" />
          <span>{error ?? 'Η καρτέλα δεν βρέθηκε.'}</span>
        </div>
      </div>
    );
  }

  const { cow, pedigree, calvings, inseminations, lactations, notes } = detail;
  const maxCalvingCycle = calvings.reduce((m, c) => Math.max(m, c.cycle_number), 0);
  const defaultAICycle = maxCalvingCycle + 1;
  const defaultCalvingCycle = maxCalvingCycle + 1;
  const defaultLactation = lactations.reduce((m, l) => Math.max(m, l.lactation_number), 0) + 1;

  // Group calvings and inseminations by cycle
  const cycleNumbers = Array.from(
    new Set([...calvings.map((c) => c.cycle_number), ...inseminations.map((a) => a.cycle_number)]),
  ).sort((a, b) => b - a);

  return (
    <div className="space-y-5">
      <div className="no-print flex items-center justify-between gap-3">
        <button
          type="button"
          onClick={onBack}
          className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 font-semibold text-sm inline-flex items-center gap-2 hover:bg-light-surface-subtle dark:hover:bg-slate-800"
        >
          <ArrowLeft className="w-4 h-4" />
          <span>Κοπάδι</span>
        </button>

        <button
          type="button"
          onClick={() => window.print()}
          className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 font-semibold text-sm inline-flex items-center gap-2 hover:bg-light-surface-subtle dark:hover:bg-slate-800"
        >
          <Printer className="w-4 h-4" />
          <span>Εκτύπωση / PDF</span>
        </button>
      </div>

      {/* Header Card */}
      <section className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-5 sm:p-6 shadow-sm flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div className="space-y-1.5">
          <div className="flex flex-wrap items-center gap-2.5">
            <h1 className="text-2xl font-extrabold font-mono">{cow.ear_tag}</h1>
            <span className={`text-xs px-3 py-1 rounded-full font-semibold ${statusBadgeClass(cow.status)}`}>
              {COW_STATUS_LABELS_EL[cow.status]}
            </span>
          </div>
          <p className="text-lg font-semibold">{cow.name || 'Χωρίς όνομα'}</p>
          <p className="text-sm text-light-on-surface-variant dark:text-slate-400">
            Γέννηση: <span className="font-mono">{cow.birth_date}</span>
            {cow.breed_code != null ? ` · Φυλή: ${cow.breed_code}` : ''}
          </p>
        </div>

        {canEditCow && (
          <div className="no-print flex flex-wrap gap-2.5">
            <button
              type="button"
              onClick={() => setModal('edit')}
              className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 font-semibold text-sm flex items-center gap-2 hover:bg-light-surface-subtle dark:hover:bg-slate-800"
            >
              <Edit3 className="w-4 h-4" />
              <span>Επεξεργασία</span>
            </button>
            {cow.status !== 'archived' && (
              <button
                type="button"
                onClick={() => void handleArchive()}
                className="min-h-12 px-4 rounded-xl border border-red-300 dark:border-red-800 text-light-error dark:text-red-400 font-semibold text-sm flex items-center gap-2 hover:bg-light-error-container dark:hover:bg-red-950/60"
              >
                <Archive className="w-4 h-4" />
                <span>Αρχειοθέτηση</span>
              </button>
            )}
          </div>
        )}
      </section>

      {/* 4 Quick Action Touch Buttons */}
      <div className="no-print grid grid-cols-2 md:grid-cols-4 gap-3">
        <button
          type="button"
          onClick={() => setModal('ai')}
          className="min-h-[56px] px-4 rounded-2xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold text-sm flex items-center justify-center gap-2 shadow-sm transition-colors"
        >
          <Syringe className="w-5 h-5 shrink-0" />
          <span>+ Καταχώρηση Τ.Σ.</span>
        </button>

        {canRecordStaff && (
          <button
            type="button"
            onClick={() => setModal('calving')}
            className="min-h-[56px] px-4 rounded-2xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 hover:bg-light-surface-subtle dark:hover:bg-slate-800 font-bold text-sm flex items-center justify-center gap-2 transition-colors"
          >
            <Baby className="w-5 h-5 shrink-0 text-light-primary dark:text-emerald-400" />
            <span>+ Τοκετός</span>
          </button>
        )}

        {canRecordStaff && (
          <button
            type="button"
            onClick={() => setModal('lactation')}
            className="min-h-[56px] px-4 rounded-2xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 hover:bg-light-surface-subtle dark:hover:bg-slate-800 font-bold text-sm flex items-center justify-center gap-2 transition-colors"
          >
            <Milk className="w-5 h-5 shrink-0 text-light-primary dark:text-emerald-400" />
            <span>+ Γαλακτομέτρηση</span>
          </button>
        )}

        <button
          type="button"
          onClick={() => setModal('note')}
          className="min-h-[56px] px-4 rounded-2xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 hover:bg-light-surface-subtle dark:hover:bg-slate-800 font-bold text-sm flex items-center justify-center gap-2 transition-colors"
        >
          <FileText className="w-5 h-5 shrink-0 text-light-primary dark:text-emerald-400" />
          <span>+ Παρατήρηση</span>
        </button>
      </div>

      {/* Tabs */}
      <div className="flex items-center gap-2 overflow-x-auto pb-1 border-b border-light-outline-variant dark:border-slate-800">
        {(
          [
            { key: 'reproduction', label: 'Αναπαραγωγή' },
            { key: 'production', label: 'Παραγωγή (Γ.Π.)' },
            { key: 'pedigree', label: 'Γενεαλογία' },
            { key: 'notes', label: 'Παρατηρήσεις' },
          ] as Array<{ key: DetailTab; label: string }>
        ).map((t) => (
          <button
            key={t.key}
            type="button"
            onClick={() => setTab(t.key)}
            className={`min-h-12 px-4 rounded-t-xl font-semibold text-sm whitespace-nowrap border-b-2 transition-colors ${
              tab === t.key
                ? 'border-light-primary text-light-primary dark:border-emerald-400 dark:text-emerald-400'
                : 'border-transparent text-light-on-surface-variant dark:text-slate-400 hover:text-light-on-surface dark:hover:text-slate-200'
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {/* Tab Content */}
      {tab === 'reproduction' && (
        <div className="space-y-4">
          {cycleNumbers.length === 0 ? (
            <p className="text-sm text-light-on-surface-variant dark:text-slate-400 py-4">
              Δεν υπάρχουν καταχωρημένοι τοκετοί ή Τ.Σ.
            </p>
          ) : (
            cycleNumbers.map((cycle) => {
              const calving = calvings.find((c) => c.cycle_number === cycle);
              const cycleAIs = inseminations.filter((a) => a.cycle_number === cycle);
              return (
                <div
                  key={cycle}
                  className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 sm:p-5 space-y-3"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2 border-b border-light-outline-variant/60 dark:border-slate-800 pb-2">
                    <h3 className="font-bold text-base">
                      {cycle === 1 ? 'Κύκλος 1 (Μοσχίδα)' : `Κύκλος ${cycle}`}
                    </h3>
                    {calving && (
                      <span className="text-xs px-3 py-1 rounded-full bg-emerald-100 text-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300 font-semibold">
                        Τοκετός: {calving.calving_date} (×{calving.multiplicity})
                      </span>
                    )}
                  </div>

                  {cycleAIs.length === 0 ? (
                    <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                      Καμία Τ.Σ. σε αυτόν τον κύκλο.
                    </p>
                  ) : (
                    <div className="space-y-2.5">
                      {cycleAIs.map((ai, i) => (
                        <div
                          key={ai.id}
                          className="p-3.5 rounded-xl bg-light-surface-subtle dark:bg-slate-800/60 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                        >
                          <div className="space-y-0.5 text-sm">
                            <p className="font-semibold">
                              {i + 1}η Τ.Σ. · <span className="font-mono">{ai.ai_date}</span>
                            </p>
                            <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                              Ταύρος: {ai.bull_code || '—'} {ai.bull_name ? `(${ai.bull_name})` : ''} · Αποτέλεσμα:{' '}
                              <span className="font-semibold">{PREGNANCY_RESULT_LABELS_EL[ai.pregnancy_result]}</span>
                            </p>
                          </div>

                          {ai.pregnancy_result === 'pending' && (
                            <div className="flex gap-2">
                              <button
                                type="button"
                                disabled={updatingAIId === ai.id}
                                onClick={() => void handlePregnancyUpdate(ai.id, 'confirmed')}
                                className="min-h-12 px-3.5 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary text-xs font-bold flex items-center gap-1.5"
                              >
                                <Check className="w-4 h-4" />
                                <span>Επιβεβαίωση</span>
                              </button>
                              <button
                                type="button"
                                disabled={updatingAIId === ai.id}
                                onClick={() => void handlePregnancyUpdate(ai.id, 'negative')}
                                className="min-h-12 px-3.5 rounded-xl border border-red-300 dark:border-red-800 text-light-error dark:text-red-400 text-xs font-bold flex items-center gap-1.5 hover:bg-light-error-container dark:hover:bg-red-950/60"
                              >
                                <X className="w-4 h-4" />
                                <span>Αρνητικό</span>
                              </button>
                            </div>
                          )}
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              );
            })
          )}
        </div>
      )}

      {tab === 'production' && (
        <div className="space-y-3">
          {lactations.length === 0 ? (
            <p className="text-sm text-light-on-surface-variant dark:text-slate-400 py-4">
              Δεν υπάρχουν καταχωρημένες γαλακτικές περίοδοι.
            </p>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {lactations.map((lac) => (
                <div
                  key={lac.id}
                  className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 sm:p-5 space-y-2"
                >
                  <h3 className="font-bold text-base">{lac.lactation_number}η Γαλακτική Περίοδος</h3>
                  <div className="grid grid-cols-2 gap-3 text-sm">
                    <div>
                      <p className="text-xs text-light-on-surface-variant dark:text-slate-400">305 Ημερών</p>
                      <p className="font-semibold">Γάλα: {lac.milk_305_kg ?? '—'} kg</p>
                      <p className="text-xs">
                        Λίπος: {lac.fat_305_pct ?? '—'}% · Πρωτ.: {lac.protein_305_pct ?? '—'}%
                      </p>
                    </div>
                    <div>
                      <p className="text-xs text-light-on-surface-variant dark:text-slate-400">Πραγματική</p>
                      <p className="font-semibold">Γάλα: {lac.actual_milk_kg ?? '—'} kg</p>
                      <p className="text-xs">Ημέρες: {lac.actual_days ?? '—'}</p>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {tab === 'pedigree' && (
        <div className="space-y-4">
          {canEditCow && (
            <div className="flex justify-end">
              <button
                type="button"
                onClick={() => setModal('pedigree')}
                className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 font-semibold text-sm flex items-center gap-2 hover:bg-light-surface-subtle dark:hover:bg-slate-800"
              >
                <GitBranch className="w-4 h-4" />
                <span>Επεξεργασία Γενεαλογίας</span>
              </button>
            </div>
          )}

          {pedigree.length === 0 ? (
            <p className="text-sm text-light-on-surface-variant dark:text-slate-400 py-4">
              Δεν έχει καταχωρηθεί γενεαλογία 2 γενεών.
            </p>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              {pedigree.map((p) => (
                <div
                  key={p.relation}
                  className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 space-y-1"
                >
                  <p className="text-xs font-semibold text-light-on-surface-variant dark:text-slate-400">
                    {PEDIGREE_RELATION_LABELS_EL[p.relation]}
                  </p>
                  <p className="font-bold text-base">
                    {p.name || '—'} {p.code ? <span className="font-mono text-sm">({p.code})</span> : ''}
                  </p>
                  {p.genetic_index != null && (
                    <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                      Δείκτης: {p.genetic_index}
                    </p>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {tab === 'notes' && (
        <div className="space-y-3">
          {notes.length === 0 ? (
            <p className="text-sm text-light-on-surface-variant dark:text-slate-400 py-4">
              Δεν υπάρχουν καταχωρημένες παρατηρήσεις.
            </p>
          ) : (
            notes.map((n) => (
              <div
                key={n.id}
                className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 space-y-1.5"
              >
                <div className="flex items-center justify-between text-xs text-light-on-surface-variant dark:text-slate-400">
                  <span className="font-semibold">{n.author_name || 'Χρήστης'}</span>
                  <span className="font-mono">{n.note_date}</span>
                </div>
                <p className="text-sm whitespace-pre-wrap">{n.content}</p>
              </div>
            ))
          )}
        </div>
      )}

      {/* Modals */}
      {modal === 'edit' && (
        <CowFormModal
          cow={cow}
          onClose={() => setModal(null)}
          onSaved={() => {
            setModal(null);
            void load();
          }}
        />
      )}
      {modal === 'ai' && (
        <InseminationModal
          cowId={cowId}
          defaultCycle={defaultAICycle}
          onClose={() => setModal(null)}
          onSaved={() => {
            setModal(null);
            void load();
          }}
        />
      )}
      {modal === 'calving' && (
        <CalvingModal
          cowId={cowId}
          defaultCycle={defaultCalvingCycle}
          onClose={() => setModal(null)}
          onSaved={() => {
            setModal(null);
            void load();
          }}
        />
      )}
      {modal === 'lactation' && (
        <LactationModal
          cowId={cowId}
          defaultLactation={defaultLactation}
          onClose={() => setModal(null)}
          onSaved={() => {
            setModal(null);
            void load();
          }}
        />
      )}
      {modal === 'note' && (
        <NoteModal
          cowId={cowId}
          onClose={() => setModal(null)}
          onSaved={() => {
            setModal(null);
            void load();
          }}
        />
      )}
      {modal === 'pedigree' && (
        <PedigreeModal
          cowId={cowId}
          existing={pedigree}
          onClose={() => setModal(null)}
          onSaved={() => {
            setModal(null);
            void load();
          }}
        />
      )}
    </div>
  );
}
