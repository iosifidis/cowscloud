/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        'light-primary': '#15803D',
        'light-on-primary': '#FFFFFF',
        'light-primary-hover': '#166534',
        'light-primary-container': '#DCFCE7',
        'light-on-primary-container': '#14532D',
        'light-background': '#F8FAFC',
        'light-surface': '#FFFFFF',
        'light-surface-subtle': '#F1F5F9',
        'light-on-surface': '#0F172A',
        'light-on-surface-variant': '#475569',
        'light-outline-variant': '#CBD5E1',
        'light-error': '#DC2626',
        'light-error-container': '#FEF2F2',
        'light-on-error-container': '#991B1B',
      },
    },
  },
  plugins: [],
};
