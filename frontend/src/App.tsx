import { useEffect, useState } from 'react';
import { Loader2 } from 'lucide-react';
import { useAuth } from './auth/AuthContext';
import { AppShell, type AppRoute } from './components/AppShell';
import { LoginPage } from './pages/LoginPage';

const ROUTE_TITLES: Record<AppRoute, { title: string; subtitle: string }> = {
  dashboard: {
    title: 'Πίνακας Ελέγχου',
    subtitle: 'Ημερήσιες ειδοποιήσεις και οδηγίες μονάδας (θα υλοποιηθεί στο TICKET-09).',
  },
  cows: {
    title: 'Κοπάδι Αγελάδων',
    subtitle: 'Λίστα, αναζήτηση και καρτέλες ζώων (θα υλοποιηθεί στο TICKET-09).',
  },
  analytics: {
    title: 'Αναπαραγωγικοί Δείκτες',
    subtitle: 'Ιστορικοί και προβλεπόμενοι δείκτες KPI (θα υλοποιηθεί στο TICKET-10).',
  },
  users: {
    title: 'Διαχείριση Χρηστών',
    subtitle: 'Ρόλοι και λογαριασμοί προσωπικού (θα υλοποιηθεί στο TICKET-10).',
  },
  settings: {
    title: 'Ρυθμίσεις Μονάδας',
    subtitle: 'Όρια ειδοποιήσεων και παράμετροι κυοφορίας (θα υλοποιηθεί στο TICKET-10).',
  },
};

function parseHashRoute(): AppRoute {
  const hash = window.location.hash.replace(/^#\/?/, '') as AppRoute;
  if (hash in ROUTE_TITLES) {
    return hash;
  }
  return 'dashboard';
}

export function App() {
  const { user, loading, hasRole } = useAuth();
  const [route, setRoute] = useState<AppRoute>(parseHashRoute);

  useEffect(() => {
    const onHashChange = () => setRoute(parseHashRoute());
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  const navigate = (target: AppRoute) => {
    window.location.hash = `#/${target}`;
    setRoute(target);
  };

  if (loading) {
    return (
      <div className="min-h-screen flex flex-col items-center justify-center gap-3 bg-light-background dark:bg-slate-950 text-light-on-surface dark:text-slate-100">
        <Loader2 className="w-8 h-8 animate-spin text-light-primary dark:text-emerald-400" />
        <p className="text-sm font-medium text-light-on-surface-variant dark:text-slate-400">
          Φόρτωση συνεδρίας...
        </p>
      </div>
    );
  }

  if (!user) {
    return <LoginPage />;
  }

  // Guard role-restricted routes
  let activeRoute = route;
  if (activeRoute === 'users' && !hasRole('admin')) {
    activeRoute = 'dashboard';
  }
  if (activeRoute === 'settings' && !hasRole('admin', 'farmer')) {
    activeRoute = 'dashboard';
  }

  const info = ROUTE_TITLES[activeRoute];

  return (
    <AppShell route={activeRoute} onNavigate={navigate}>
      <section className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-6 sm:p-8 shadow-sm space-y-2">
        <h1 className="text-2xl font-bold tracking-tight">{info.title}</h1>
        <p className="text-sm sm:text-base text-light-on-surface-variant dark:text-slate-400">
          {info.subtitle}
        </p>
      </section>
    </AppShell>
  );
}

export default App;
