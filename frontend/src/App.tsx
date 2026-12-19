import { useEffect, useState } from 'react';
import { Loader2 } from 'lucide-react';
import { useAuth } from './auth/AuthContext';
import { AppShell, type AppRoute } from './components/AppShell';
import { CowDetailPage } from './pages/CowDetailPage';
import { CowsListPage } from './pages/CowsListPage';
import { DashboardPage } from './pages/DashboardPage';
import { LoginPage } from './pages/LoginPage';

interface ParsedLocation {
  route: AppRoute;
  cowId: number | null;
}

const PLACEHOLDER_TITLES: Record<'analytics' | 'users' | 'settings', { title: string; subtitle: string }> = {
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

function parseHashLocation(): ParsedLocation {
  const raw = window.location.hash.replace(/^#\/?/, '');
  const match = raw.match(/^cows\/(\d+)$/);
  if (match) {
    return { route: 'cows', cowId: Number(match[1]) };
  }
  if (raw === 'cows' || raw === 'analytics' || raw === 'users' || raw === 'settings' || raw === 'dashboard') {
    return { route: raw, cowId: null };
  }
  return { route: 'dashboard', cowId: null };
}

export function App() {
  const { user, loading, hasRole } = useAuth();
  const [loc, setLoc] = useState<ParsedLocation>(parseHashLocation);

  useEffect(() => {
    const onHashChange = () => setLoc(parseHashLocation());
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  const navigate = (target: AppRoute) => {
    window.location.hash = `#/${target}`;
    setLoc({ route: target, cowId: null });
  };

  const openCow = (cowId: number) => {
    window.location.hash = `#/cows/${cowId}`;
    setLoc({ route: 'cows', cowId });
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

  let activeRoute = loc.route;
  let activeCowId = loc.cowId;
  if (activeRoute === 'users' && !hasRole('admin')) {
    activeRoute = 'dashboard';
    activeCowId = null;
  }
  if (activeRoute === 'settings' && !hasRole('admin', 'farmer')) {
    activeRoute = 'dashboard';
    activeCowId = null;
  }

  const renderContent = () => {
    if (activeRoute === 'dashboard') {
      return <DashboardPage onOpenCow={openCow} />;
    }
    if (activeRoute === 'cows') {
      if (activeCowId != null) {
        return <CowDetailPage cowId={activeCowId} onBack={() => navigate('cows')} />;
      }
      return <CowsListPage onOpenCow={openCow} />;
    }
    const info = PLACEHOLDER_TITLES[activeRoute];
    return (
      <section className="rounded-2xl border border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 p-6 sm:p-8 shadow-sm space-y-2">
        <h1 className="text-2xl font-bold tracking-tight">{info.title}</h1>
        <p className="text-sm sm:text-base text-light-on-surface-variant dark:text-slate-400">
          {info.subtitle}
        </p>
      </section>
    );
  };

  return (
    <AppShell route={activeRoute} onNavigate={navigate}>
      {renderContent()}
    </AppShell>
  );
}

export default App;
