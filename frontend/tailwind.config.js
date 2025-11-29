export default {
  content: ['./index.html', './src/**/*.{js,jsx,ts,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        'semi-primary': 'var(--semi-color-primary)',
        'semi-bg-0': 'var(--semi-color-bg-0)',
        'semi-bg-1': 'var(--semi-color-bg-1)',
        'semi-text-0': 'var(--semi-color-text-0)',
        'semi-text-1': 'var(--semi-color-text-1)',
        'semi-text-2': 'var(--semi-color-text-2)',
      },
    },
  },
  plugins: [],
}
