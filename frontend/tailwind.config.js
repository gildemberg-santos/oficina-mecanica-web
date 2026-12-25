/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{vue,ts}'],
  theme: {
    extend: {
      colors: {
        // Valores em design-system/tokens.css.
        brand: { 500: 'var(--color-brand-500)', 600: 'var(--color-brand-500)', 700: 'var(--color-brand-700)' },
      },
    },
  },
  plugins: [],
}
