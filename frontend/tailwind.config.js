/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./src/**/*.{js,jsx,ts,tsx}'],
  presets: [require('nativewind/preset')],
  theme: {
    extend: {
      colors: {
        'parkly-accent': '#38FF14',
        'parkly-accent-text': '#0a0f0a',
        'parkly-bg': '#0d1f0d',
        'parkly-surface': '#162816',
        'parkly-surface-border': '#1e3a20',
        'parkly-text-primary': '#ffffff',
        'parkly-text-secondary': '#8fa890',
        'parkly-text-muted': '#5a6a5c',
        'parkly-input-bg': '#162816',
        'parkly-input-border': '#1e3a20',
        'parkly-error': '#e05252',
      },
      borderRadius: {
        parkly: '12px',
      },
    },
  },
  safelist: ['border-parkly-error', 'border-parkly-input-border'],
  darkMode: 'media',
};
