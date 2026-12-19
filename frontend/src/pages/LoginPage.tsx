import React, { useState } from 'react';
import { AlertCircle, Eye, EyeOff, Loader2, LogIn, Moon, Sun } from 'lucide-react';
import { useAuth } from '../auth/AuthContext';
import { useTheme } from '../theme/ThemeProvider';
import { ApiError } from '../api/client';

export function LoginPage() {
  const { login } = useAuth();
  const { theme, toggleTheme } = useTheme();

  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!username.trim() || !password) {
      setError('Συμπληρώστε όνομα χρήστη και κωδικό πρόσβασης.');
      return;
    }

    setSubmitting(true);
    setError(null);
    try {
      await login(username.trim(), password);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('Προέκυψε σφάλμα κατά τη σύνδεση.');
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="min-h-screen flex flex-col bg-light-background text-light-on-surface dark:bg-slate-950 dark:text-slate-100 transition-colors">
      <div className="flex justify-end p-4 sm:p-6">
        <button
          type="button"
          onClick={toggleTheme}
          aria-label={theme === 'light' ? 'Ενεργοποίηση σκούρου θέματος' : 'Ενεργοποίηση φωτεινού θέματος'}
          className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface dark:bg-slate-900 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center gap-2 text-sm font-semibold shadow-sm transition-colors"
        >
          {theme === 'light' ? (
            <>
              <Moon className="w-5 h-5" />
              <span>Σκούρο</span>
            </>
          ) : (
            <>
              <Sun className="w-5 h-5" />
              <span>Φωτεινό</span>
            </>
          )}
        </button>
      </div>

      <main className="flex-1 flex items-center justify-center px-4 pb-12">
        <div className="w-full max-w-md rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-6 sm:p-8 shadow-md space-y-6">
          <div className="flex flex-col items-center text-center space-y-3">
            <div className="w-16 h-16 rounded-2xl bg-light-primary text-light-on-primary flex items-center justify-center text-3xl font-extrabold shadow-sm">
              C
            </div>
            <div>
              <h1 className="text-2xl sm:text-3xl font-bold tracking-tight">CowsCloud</h1>
              <p className="text-sm sm:text-base text-light-on-surface-variant dark:text-slate-400 mt-1">
                Διαχείριση Αγελαδοτροφικής Μονάδας
              </p>
            </div>
          </div>

          {error && (
            <div
              role="alert"
              className="flex items-start gap-3 p-4 rounded-xl bg-light-error-container text-light-on-error-container dark:bg-red-950/60 dark:text-red-200 border border-light-error/40 dark:border-red-800 text-sm font-medium"
            >
              <AlertCircle className="w-5 h-5 shrink-0 mt-0.5" />
              <span>{error}</span>
            </div>
          )}

          <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
            <div className="space-y-1.5">
              <label htmlFor="username" className="block text-sm font-semibold">
                Όνομα χρήστη
              </label>
              <input
                id="username"
                name="username"
                type="text"
                autoComplete="username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                disabled={submitting}
                placeholder="π.χ. admin"
                className="w-full min-h-[52px] px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800 text-base focus:outline-none focus:ring-2 focus:ring-light-primary dark:focus:ring-emerald-500"
              />
            </div>

            <div className="space-y-1.5">
              <label htmlFor="password" className="block text-sm font-semibold">
                Κωδικός πρόσβασης
              </label>
              <div className="relative">
                <input
                  id="password"
                  name="password"
                  type={showPassword ? 'text' : 'password'}
                  autoComplete="current-password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  disabled={submitting}
                  placeholder="••••••••"
                  className="w-full min-h-[52px] pl-4 pr-14 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-background dark:bg-slate-800 text-base focus:outline-none focus:ring-2 focus:ring-light-primary dark:focus:ring-emerald-500"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((prev) => !prev)}
                  aria-label={showPassword ? 'Απόκρυψη κωδικού' : 'Εμφάνιση κωδικού'}
                  className="absolute right-1.5 top-1/2 -translate-y-1/2 min-h-11 min-w-11 flex items-center justify-center rounded-lg text-light-on-surface-variant dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700"
                >
                  {showPassword ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
                </button>
              </div>
            </div>

            <button
              type="submit"
              disabled={submitting}
              className="w-full min-h-[56px] px-6 rounded-xl bg-light-primary hover:bg-light-primary-hover disabled:opacity-60 text-light-on-primary font-bold text-base flex items-center justify-center gap-2.5 shadow-sm transition-colors mt-2"
            >
              {submitting ? (
                <>
                  <Loader2 className="w-5 h-5 animate-spin" />
                  <span>Σύνδεση...</span>
                </>
              ) : (
                <>
                  <LogIn className="w-5 h-5" />
                  <span>Είσοδος</span>
                </>
              )}
            </button>
          </form>
        </div>
      </main>
    </div>
  );
}
