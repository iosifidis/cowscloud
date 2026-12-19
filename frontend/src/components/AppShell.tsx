import React, { useState } from 'react';
import {
  BarChart3,
  ClipboardList,
  Home,
  LogOut,
  Menu,
  Moon,
  Settings,
  Sun,
  Users,
  X,
} from 'lucide-react';
import { useAuth } from '../auth/AuthContext';
import { useTheme } from '../theme/ThemeProvider';
import { ROLE_LABELS_EL } from '../types';

export type AppRoute = 'dashboard' | 'cows' | 'analytics' | 'users' | 'settings';

interface AppShellProps {
  route: AppRoute;
  onNavigate: (route: AppRoute) => void;
  children: React.ReactNode;
}

export function AppShell({ route, onNavigate, children }: AppShellProps) {
  const { user, logout, hasRole } = useAuth();
  const { theme, toggleTheme } = useTheme();
  const [drawerOpen, setDrawerOpen] = useState(false);

  const canManageUsers = hasRole('admin');
  const canViewSettings = hasRole('admin', 'farmer');

  const todayFormatted = new Intl.DateTimeFormat('el-GR', {
    weekday: 'short',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }).format(new Date());

  const handleNav = (target: AppRoute) => {
    onNavigate(target);
    setDrawerOpen(false);
  };

  const navItemClass = (active: boolean) =>
    `w-full min-h-12 px-4 rounded-xl flex items-center gap-3 font-semibold text-sm transition-colors ${
      active
        ? 'bg-light-primary-container text-light-on-primary-container dark:bg-emerald-950/80 dark:text-emerald-300'
        : 'text-light-on-surface-variant dark:text-slate-300 hover:bg-light-surface-subtle dark:hover:bg-slate-800'
    }`;

  return (
    <div className="min-h-screen flex flex-col md:flex-row bg-light-background text-light-on-surface dark:bg-slate-950 dark:text-slate-100">
      {/* Desktop / Tablet Sidebar */}
      <aside className="hidden md:flex md:w-64 md:flex-col md:fixed md:inset-y-0 border-r border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900">
        <div className="h-16 px-5 flex items-center gap-3 border-b border-light-outline-variant dark:border-slate-800">
          <div className="w-10 h-10 rounded-xl bg-light-primary text-light-on-primary flex items-center justify-center font-extrabold text-lg">
            C
          </div>
          <div>
            <span className="font-bold text-lg tracking-tight block leading-none">CowsCloud</span>
            <span className="text-xs text-light-on-surface-variant dark:text-slate-400">
              Διαχείριση Μονάδας
            </span>
          </div>
        </div>

        <nav className="flex-1 p-4 space-y-1.5 overflow-y-auto" aria-label="Κύρια πλοήγηση">
          <button type="button" onClick={() => handleNav('dashboard')} className={navItemClass(route === 'dashboard')}>
            <Home className="w-5 h-5" />
            <span>Αρχική</span>
          </button>
          <button type="button" onClick={() => handleNav('cows')} className={navItemClass(route === 'cows')}>
            <ClipboardList className="w-5 h-5" />
            <span>Κοπάδι</span>
          </button>
          <button type="button" onClick={() => handleNav('analytics')} className={navItemClass(route === 'analytics')}>
            <BarChart3 className="w-5 h-5" />
            <span>Δείκτες</span>
          </button>

          {(canManageUsers || canViewSettings) && (
            <div className="pt-4 mt-4 border-t border-light-outline-variant dark:border-slate-800 space-y-1.5">
              {canManageUsers && (
                <button type="button" onClick={() => handleNav('users')} className={navItemClass(route === 'users')}>
                  <Users className="w-5 h-5" />
                  <span>Χρήστες</span>
                </button>
              )}
              {canViewSettings && (
                <button type="button" onClick={() => handleNav('settings')} className={navItemClass(route === 'settings')}>
                  <Settings className="w-5 h-5" />
                  <span>Ρυθμίσεις</span>
                </button>
              )}
            </div>
          )}
        </nav>
      </aside>

      {/* Main Content Area */}
      <div className="flex-1 md:pl-64 flex flex-col min-h-screen">
        {/* Top Bar */}
        <header className="sticky top-0 z-20 h-16 px-4 sm:px-6 border-b border-light-outline-variant dark:border-slate-800 bg-light-surface/95 dark:bg-slate-900/95 backdrop-blur flex items-center justify-between gap-3">
          <div className="flex items-center gap-3 md:hidden">
            <div className="w-9 h-9 rounded-xl bg-light-primary text-light-on-primary flex items-center justify-center font-extrabold">
              C
            </div>
            <span className="font-bold text-lg">CowsCloud</span>
          </div>

          <div className="hidden md:flex items-center gap-2 text-sm text-light-on-surface-variant dark:text-slate-400">
            <span>{todayFormatted}</span>
          </div>

          <div className="flex items-center gap-2 sm:gap-3">
            {user && (
              <div className="text-right hidden sm:block">
                <p className="text-sm font-semibold leading-tight">{user.full_name}</p>
                <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                  {ROLE_LABELS_EL[user.role]}
                </p>
              </div>
            )}

            <button
              type="button"
              onClick={toggleTheme}
              aria-label={theme === 'light' ? 'Ενεργοποίηση σκούρου θέματος' : 'Ενεργοποίηση φωτεινού θέματος'}
              className="hidden md:flex min-h-12 min-w-12 px-3 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface-subtle dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 items-center justify-center transition-colors"
            >
              {theme === 'light' ? <Moon className="w-5 h-5" /> : <Sun className="w-5 h-5" />}
            </button>

            <button
              type="button"
              onClick={() => void logout()}
              aria-label="Αποσύνδεση"
              className="hidden md:flex min-h-12 px-4 rounded-xl border border-light-outline-variant dark:border-slate-700 bg-light-surface-subtle dark:bg-slate-800 hover:bg-red-50 hover:text-light-error dark:hover:bg-red-950/60 dark:hover:text-red-300 items-center gap-2 text-sm font-semibold transition-colors"
            >
              <LogOut className="w-5 h-5" />
              <span>Έξοδος</span>
            </button>
          </div>
        </header>

        {/* Page Body (with bottom padding on mobile for bottom nav) */}
        <main className="flex-1 p-4 sm:p-6 pb-24 md:pb-8 max-w-6xl w-full mx-auto">
          {children}
        </main>
      </div>

      {/* Mobile Bottom Navigation Bar */}
      <nav
        aria-label="Πλοήγηση κινητού"
        className="md:hidden fixed bottom-0 inset-x-0 z-30 border-t border-light-outline-variant dark:border-slate-800 bg-light-surface dark:bg-slate-900 grid grid-cols-4 px-1 py-1.5"
      >
        <button
          type="button"
          onClick={() => handleNav('dashboard')}
          className={`min-h-[56px] rounded-xl flex flex-col items-center justify-center gap-1 text-xs font-semibold ${
            route === 'dashboard'
              ? 'text-light-primary dark:text-emerald-400 bg-light-primary-container/60 dark:bg-emerald-950/60'
              : 'text-light-on-surface-variant dark:text-slate-400'
          }`}
        >
          <Home className="w-5 h-5" />
          <span>Αρχική</span>
        </button>

        <button
          type="button"
          onClick={() => handleNav('cows')}
          className={`min-h-[56px] rounded-xl flex flex-col items-center justify-center gap-1 text-xs font-semibold ${
            route === 'cows'
              ? 'text-light-primary dark:text-emerald-400 bg-light-primary-container/60 dark:bg-emerald-950/60'
              : 'text-light-on-surface-variant dark:text-slate-400'
          }`}
        >
          <ClipboardList className="w-5 h-5" />
          <span>Κοπάδι</span>
        </button>

        <button
          type="button"
          onClick={() => handleNav('analytics')}
          className={`min-h-[56px] rounded-xl flex flex-col items-center justify-center gap-1 text-xs font-semibold ${
            route === 'analytics'
              ? 'text-light-primary dark:text-emerald-400 bg-light-primary-container/60 dark:bg-emerald-950/60'
              : 'text-light-on-surface-variant dark:text-slate-400'
          }`}
        >
          <BarChart3 className="w-5 h-5" />
          <span>Δείκτες</span>
        </button>

        <button
          type="button"
          onClick={() => setDrawerOpen(true)}
          className={`min-h-[56px] rounded-xl flex flex-col items-center justify-center gap-1 text-xs font-semibold ${
            route === 'users' || route === 'settings' || drawerOpen
              ? 'text-light-primary dark:text-emerald-400 bg-light-primary-container/60 dark:bg-emerald-950/60'
              : 'text-light-on-surface-variant dark:text-slate-400'
          }`}
        >
          <Menu className="w-5 h-5" />
          <span>Μενού</span>
        </button>
      </nav>

      {/* Mobile Drawer Sheet */}
      {drawerOpen && (
        <div className="md:hidden fixed inset-0 z-40 flex flex-col justify-end bg-black/50" onClick={() => setDrawerOpen(false)}>
          <div
            className="bg-light-surface dark:bg-slate-900 rounded-t-2xl border-t border-light-outline-variant dark:border-slate-800 p-5 space-y-3"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between pb-2 border-b border-light-outline-variant dark:border-slate-800">
              <div>
                <p className="font-bold text-base">{user?.full_name}</p>
                <p className="text-xs text-light-on-surface-variant dark:text-slate-400">
                  {user ? ROLE_LABELS_EL[user.role] : ''} · {todayFormatted}
                </p>
              </div>
              <button
                type="button"
                onClick={() => setDrawerOpen(false)}
                aria-label="Κλείσιμο μενού"
                className="min-h-12 min-w-12 rounded-xl flex items-center justify-center hover:bg-slate-100 dark:hover:bg-slate-800"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            {canManageUsers && (
              <button type="button" onClick={() => handleNav('users')} className={navItemClass(route === 'users')}>
                <Users className="w-5 h-5" />
                <span>Χρήστες</span>
              </button>
            )}

            {canViewSettings && (
              <button type="button" onClick={() => handleNav('settings')} className={navItemClass(route === 'settings')}>
                <Settings className="w-5 h-5" />
                <span>Ρυθμίσεις</span>
              </button>
            )}

            <button
              type="button"
              onClick={toggleTheme}
              className="w-full min-h-12 px-4 rounded-xl flex items-center gap-3 font-semibold text-sm text-light-on-surface-variant dark:text-slate-300 hover:bg-light-surface-subtle dark:hover:bg-slate-800"
            >
              {theme === 'light' ? <Moon className="w-5 h-5" /> : <Sun className="w-5 h-5" />}
              <span>{theme === 'light' ? 'Σκούρο Θέμα' : 'Φωτεινό Θέμα'}</span>
            </button>

            <button
              type="button"
              onClick={() => void logout()}
              className="w-full min-h-12 px-4 rounded-xl flex items-center gap-3 font-semibold text-sm text-light-error dark:text-red-400 hover:bg-light-error-container dark:hover:bg-red-950/60"
            >
              <LogOut className="w-5 h-5" />
              <span>Αποσύνδεση</span>
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
