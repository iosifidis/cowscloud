import React, { useCallback, useEffect, useState } from 'react';
import { AlertCircle, Edit3, Loader2, Plus, X } from 'lucide-react';
import { createUser, fetchUsers, updateUser } from '../api/admin';
import { ApiError } from '../api/client';
import { ROLE_LABELS_EL, type Role, type UserItem } from '../types';

function UserModal({
  editing,
  onClose,
  onSaved,
}: {
  editing: UserItem | null;
  onClose: () => void;
  onSaved: () => void;
}) {
  const isEdit = Boolean(editing);
  const [username, setUsername] = useState(editing?.username ?? '');
  const [fullName, setFullName] = useState(editing?.full_name ?? '');
  const [role, setRole] = useState<Role>(editing?.role ?? 'worker');
  const [isActive, setIsActive] = useState(editing?.is_active ?? true);
  const [password, setPassword] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!fullName.trim() || (!isEdit && !username.trim())) {
      setError('Συμπληρώστε όλα τα υποχρεωτικά πεδία.');
      return;
    }
    if (!isEdit && password.length < 8) {
      setError('Ο κωδικός πρέπει να έχει τουλάχιστον 8 χαρακτήρες.');
      return;
    }
    if (isEdit && password.length > 0 && password.length < 8) {
      setError('Ο νέος κωδικός πρέπει να έχει τουλάχιστον 8 χαρακτήρες.');
      return;
    }

    setSubmitting(true);
    setError(null);
    try {
      if (isEdit && editing) {
        await updateUser(editing.id, {
          full_name: fullName.trim(),
          role,
          is_active: isActive,
          ...(password ? { password } : {}),
        });
      } else {
        await createUser({
          username: username.trim(),
          full_name: fullName.trim(),
          role,
          password,
        });
      }
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα αποθήκευσης χρήστη.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 p-0 sm:p-4" onClick={onClose}>
      <div
        className="w-full sm:max-w-md rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-slate-900 border border-light-outline-variant dark:border-slate-800 p-5 sm:p-6 space-y-4 shadow-xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-light-outline-variant dark:border-slate-800 pb-3">
          <h2 className="text-xl font-bold">{isEdit ? 'Επεξεργασία Χρήστη' : 'Νέος Χρήστης'}</h2>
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
          {!isEdit && (
            <div>
              <label className="block text-sm font-semibold mb-1">Όνομα χρήστη *</label>
              <input
                type="text"
                required
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
              />
            </div>
          )}

          <div>
            <label className="block text-sm font-semibold mb-1">Ονοματεπώνυμο *</label>
            <input
              type="text"
              required
              value={fullName}
              onChange={(e) => setFullName(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>

          <div>
            <label className="block text-sm font-semibold mb-1">Ρόλος</label>
            <select
              value={role}
              onChange={(e) => setRole(e.target.value as Role)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            >
              <option value="admin">Διαχειριστής</option>
              <option value="farmer">Κτηνοτρόφος</option>
              <option value="worker">Εργάτης</option>
              <option value="vet">Κτηνίατρος</option>
            </select>
          </div>

          {isEdit && (
            <label className="flex items-center gap-3 min-h-12 cursor-pointer">
              <input
                type="checkbox"
                checked={isActive}
                onChange={(e) => setIsActive(e.target.checked)}
                className="w-5 h-5 rounded"
              />
              <span className="text-sm font-semibold">Ενεργός λογαριασμός</span>
            </label>
          )}

          <div>
            <label className="block text-sm font-semibold mb-1">
              {isEdit ? 'Νέος Κωδικός (προαιρετικά, >= 8 χαρ.)' : 'Κωδικός Πρόσβασης (>= 8 χαρ.) *'}
            </label>
            <input
              type="password"
              required={!isEdit}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full min-h-12 px-3.5 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800"
            />
          </div>

          <button
            type="submit"
            disabled={submitting}
            className="w-full min-h-12 px-5 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold flex items-center justify-center gap-2"
          >
            {submitting && <Loader2 className="w-5 h-5 animate-spin" />}
            <span>{isEdit ? 'Αποθήκευση Αλλαγών' : 'Δημιουργία Χρήστη'}</span>
          </button>
        </form>
      </div>
    </div>
  );
}

export function UsersPage() {
  const [users, setUsers] = useState<UserItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<UserItem | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetchUsers();
      setUsers(res.users);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Σφάλμα φόρτωσης χρηστών.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <div className="space-y-5">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Διαχείριση Χρηστών</h1>
          <p className="text-sm text-light-on-surface-variant dark:text-slate-400">
            Λογαριασμοί και δικαιώματα πρόσβασης προσωπικού
          </p>
        </div>

        <button
          type="button"
          onClick={() => {
            setEditingUser(null);
            setModalOpen(true);
          }}
          className="min-h-12 px-4 rounded-xl bg-light-primary hover:bg-light-primary-hover text-light-on-primary font-bold text-sm flex items-center justify-center gap-2"
        >
          <Plus className="w-5 h-5" />
          <span>Νέος Χρήστης</span>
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
          <p className="text-sm font-medium">Φόρτωση χρηστών...</p>
        </div>
      ) : (
        <>
          {/* Mobile Cards */}
          <div className="md:hidden space-y-3">
            {users.map((u) => (
              <div
                key={u.id}
                className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-4 flex items-center justify-between gap-3"
              >
                <div className="space-y-1">
                  <div className="flex items-center gap-2">
                    <span className="font-bold text-base">{u.full_name}</span>
                    <span
                      className={`text-xs px-2 py-0.5 rounded-full font-semibold ${
                        u.is_active
                          ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300'
                          : 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-400'
                      }`}
                    >
                      {u.is_active ? 'Ενεργός' : 'Ανενεργός'}
                    </span>
                  </div>
                  <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                    @{u.username} · {ROLE_LABELS_EL[u.role]}
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => {
                    setEditingUser(u);
                    setModalOpen(true);
                  }}
                  aria-label="Επεξεργασία χρήστη"
                  className="min-h-12 min-w-12 rounded-xl border border-light-outline-variant dark:border-slate-700 flex items-center justify-center"
                >
                  <Edit3 className="w-4 h-4" />
                </button>
              </div>
            ))}
          </div>

          {/* Desktop Table */}
          <div className="hidden md:block rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 overflow-hidden">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b border-light-outline-variant dark:border-slate-800 bg-light-surface-subtle dark:bg-slate-800/60 text-xs uppercase tracking-wider text-light-on-surface-variant dark:text-slate-400">
                  <th className="py-3.5 px-4 font-semibold">Χρήστης</th>
                  <th className="py-3.5 px-4 font-semibold">Ονοματεπώνυμο</th>
                  <th className="py-3.5 px-4 font-semibold">Ρόλος</th>
                  <th className="py-3.5 px-4 font-semibold">Κατάσταση</th>
                  <th className="py-3.5 px-4 font-semibold text-right">Ενέργεια</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-light-outline-variant/60 dark:divide-slate-800 text-sm">
                {users.map((u) => (
                  <tr key={u.id}>
                    <td className="py-3.5 px-4 font-mono font-semibold">{u.username}</td>
                    <td className="py-3.5 px-4">{u.full_name}</td>
                    <td className="py-3.5 px-4">{ROLE_LABELS_EL[u.role]}</td>
                    <td className="py-3.5 px-4">
                      <span
                        className={`text-xs px-2.5 py-1 rounded-full font-semibold ${
                          u.is_active
                            ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300'
                            : 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-400'
                        }`}
                      >
                        {u.is_active ? 'Ενεργός' : 'Ανενεργός'}
                      </span>
                    </td>
                    <td className="py-3.5 px-4 text-right">
                      <button
                        type="button"
                        onClick={() => {
                          setEditingUser(u);
                          setModalOpen(true);
                        }}
                        className="min-h-10 px-3 rounded-lg font-semibold text-light-primary dark:text-emerald-400 hover:underline"
                      >
                        Επεξεργασία
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}

      {modalOpen && (
        <UserModal
          editing={editingUser}
          onClose={() => setModalOpen(false)}
          onSaved={() => {
            setModalOpen(false);
            void load();
          }}
        />
      )}
    </div>
  );
}
