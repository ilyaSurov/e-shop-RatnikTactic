import type { Config } from 'tailwindcss'

export default {
  content: ['./app/**/*.{vue,js,ts}'],
  theme: {
    extend: {
      colors: {
        cream: '#F7F6F3',
        sand: '#C9A87C',
        olive: '#3B4A3F',
        graphite: '#6C7075',
        coal: '#1E2022',
      },
      fontFamily: {
        condensed: ['"Roboto Condensed"', 'sans-serif'],
        montserrat: ['Montserrat', 'sans-serif'],
      },
      maxWidth: {
        container: '1400px',
      },
      boxShadow: {
        header: '0 8px 24px rgba(30, 32, 34, 0.12)',
        card: '0 4px 16px rgba(108, 112, 117, 0.2)',
      },
    },
  },
  plugins: [],
} satisfies Config
