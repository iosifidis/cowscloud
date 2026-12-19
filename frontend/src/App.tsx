import { useEffect, useState } from 'react';
import { Loader2 } from 'lucide-react';
import { useAuth } from './auth/AuthContext';
import { AppShell, type AppRoute } from './components/AppShell';
import { AnalyticsPage } from './pages/AnalyticsPage';
import { CowDetailPage } from './pages/CowDetailPage';
import { CowsListPage } from './pages/CowsListPage';
import { DashboardPage } from './pages/DashboardPage';
import { LoginPage } from './pages/LoginPage';
import { SettingsPage } from './pages/SettingsPage';
import { UsersPage } from './pages/UsersPage';

interface ParsedLocation {
  route: AppRoute;
  cowId: number | null;
}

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
    if (activeRoute === 'analytics') {
      return <AnalyticsPage />;
    }
    if (activeRoute === 'users') {
      return <UsersPage />;
    }
    return <SettingsPage />;
  };

  return (
    <AppShell route={activeRoute} onNavigate={navigate}>
      {renderContent()}
    </AppShell>
  );
}

export default App;
