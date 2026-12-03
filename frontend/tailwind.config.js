/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        ide: {
          activity: '#181818',
          sidebar: '#181818',
          editor: '#1f1f1f',
          panel: '#181818',
          header: '#181818',
          input: '#262626',
          hover: '#2a2d2e',
          active: '#37373d',
          selected: '#04395e',
          border: '#2b2b2b',
          accent: '#0078d4',
          text: '#cccccc',
          muted: '#858585',
        },
      },
      fontFamily: {
        sans: ['"Segoe UI"', 'system-ui', '-apple-system', 'sans-serif'],
        mono: ['"Cascadia Code"', '"JetBrains Mono"', 'Consolas', 'monospace'],
      },
    },
  },
  plugins: [],
}
