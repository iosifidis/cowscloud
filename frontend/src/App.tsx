import { useCallback, useEffect, useState } from 'react';
import { Activity, CheckCircle2, Moon, RefreshCw, Sun, XCircle } from 'lucide-react';
import { useTheme } from './theme/ThemeProvider';

interface HealthStatus {
  status: string;
  db: string;
}

export function App() {
  const { theme, toggleTheme } = useTheme();
  const [health, setHealth] = useState<HealthStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const checkHealth = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch('/health');
      if (!res.ok) {
        throw new Error(`HTTP ${res.status}`);
      }
      const data: HealthStatus = await res.json();
      setHealth(data);
    } catch {
      setHealth(null);
      setError('Αδυναμία σύνδεσης με τον εξυπηρετητή.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void checkHealth();
  }, [checkHealth]);

  const isHealthy = health?.status === 'ok' && health?.db === 'ok';

  return (
    <div className="min-h-screen flex flex-col bg-light-background text-light-on-surface dark:bg-slate-950 dark:text-slate-100 transition-colors">
      <header className="border-b border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 h-16 flex items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-xl bg-light-primary text-light-on-primary flex items-center justify-center font-bold text-lg">
              C
            </div>
            <div>
              <h1 className="text-lg font-bold tracking-tight">CowsCloud</h1>
              <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                Διαχείριση Αγελαδοτροφικής Μονάδας
              </p>
            </div>
          </div>

          <button
            type="button"
            onClick={toggleTheme}
            aria-label={theme === 'light' ? 'Ενεργοποίηση σκούρου θέματος' : 'Ενεργοποίηση φωτεινού θέματος'}
            className="min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface-subtle dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center gap-2 text-sm font-semibold transition-colors"
          >
            {theme === 'light' ? (
              <>
                <Moon className="w-5 h-5" />
                <span className="hidden sm:inline">Σκούρο</span>
              </>
            ) : (
              <>
                <Sun className="w-5 h-5" />
                <span className="hidden sm:inline">Φωτεινό</span>
              </>
            )}
          </button>
        </div>
      </header>

      <main className="flex-1 flex items-center justify-center p-4 sm:p-6">
        <section className="w-full max-w-lg rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-6 sm:p-8 shadow-sm space-y-6">
          <div className="flex items-center gap-3">
            <Activity className="w-6 h-6 text-light-primary dark:text-emerald-400" />
            <h2 className="text-xl font-semibold">Κατάσταση Συστήματος</h2>
          </div>

          <div className="rounded-xl p-4 bg-light-surface-subtle dark:bg-slate-800/70 border border-light-outline-variant/60 dark:border-slate-700/60">
            {loading ? (
              <p className="text-sm text-light-on-surface-variant dark:text-slate-300">
                Έλεγχος σύνδεσης με το backend...
              </p>
            ) : isHealthy ? (
              <div className="flex items-start gap-3">
                <CheckCircle2 className="w-6 h-6 text-light-primary dark:text-emerald-400 shrink-0 mt-0.5" />
                <div className="space-y-1 text-sm">
                  <p className="font-semibold text-light-on-primary-container dark:text-emerald-300">
                    Όλες οι υπηρεσίες είναι ενεργές
                  </p>
                  <p className="text-light-on-surface-variant dark:text-slate-300">
                    Εξυπηρετητής: <span className="font-mono font-semibold">{health.status}</span> · Βάση Δεδομένων:{' '}
                    <span className="font-mono font-semibold">{health.db}</span>
                  </p>
                </div>
              </div>
            ) : (
              <div className="flex items-start gap-3">
                <XCircle className="w-6 h-6 text-light-error dark:text-red-400 shrink-0 mt-0.5" />
                <div className="space-y-1 text-sm">
                  <p className="font-semibold text-light-on-error-container dark:text-red-300">
                    Πρόβλημα σύνδεσης
                  </p>
                  <p className="text-light-on-surface-variant dark:text-slate-300">
                    {error ?? 'Μη αναμενόμενη απάντηση από τον εξυπηρετητή.'}
                  </p>
                </div>
              </div>
            )}
          </div>

          <button
            type="button"
            onClick={() => void checkHealth()}
            disabled={loading}
            className="w-full min-h-12 px-5 rounded-xl bg-light-primary hover:bg-light-primary-hover disabled:opacity-60 text-light-on-primary font-semibold text-base flex items-center justify-center gap-2 transition-colors"
          >
            <RefreshCw className={`w-5 h-5 ${loading ? 'animate-spin' : ''}`} />
            <span>Επανέλεγχος Σύνδεσης</span>
          </button>
        </section>
      </main>
    </div>
  );
}

export default App;
