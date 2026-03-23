import type { Config } from 'tailwindcss'

export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        // Industrial brutalist palette
        'canvas': '#0a0e1a',
        'surface': '#0d1117',
        'surface-alt': '#161b22',
        'border': '#30363d',
        'border-light': '#444c56',
        'text': '#e6edf3',
        'text-secondary': '#8b949e',
        'text-tertiary': '#6e7681',

        // Status indicators (high contrast for safety-critical ops)
        'status-active': '#00ff88',     // Active/healthy green
        'status-idle': '#00d4ff',       // Idle blue
        'status-working': '#ff9500',    // Working amber
        'status-blocked': '#ff3366',    // Blocked red
        'status-done': '#58a6ff',       // Done light blue

        // Accent colors
        'accent-primary': '#00d4ff',    // Cyan for primary actions
        'accent-secondary': '#79c0ff',  // Light blue
        'accent-danger': '#ff7b72',     // Red for destructive actions
      },
      fontFamily: {
        mono: '"IBM Plex Mono", monospace',
        'mono-alt': '"Space Mono", monospace',
      },
      animation: {
        'pulse-glow': 'pulse-glow 2s cubic-bezier(0.4, 0, 0.6, 1) infinite',
        'status-blink': 'status-blink 1.5s ease-in-out infinite',
      },
      keyframes: {
        'pulse-glow': {
          '0%, 100%': { opacity: '1' },
          '50%': { opacity: '0.7' },
        },
        'status-blink': {
          '0%, 100%': { opacity: '1' },
          '50%': { opacity: '0.6' },
        },
      },
      fontSize: {
        xs: ['11px', '14px'],
        sm: ['12px', '16px'],
        base: ['13px', '18px'],
        lg: ['14px', '20px'],
        xl: ['16px', '24px'],
        '2xl': ['18px', '28px'],
        '3xl': ['20px', '32px'],
      },
    },
  },
  plugins: [],
  darkMode: 'class',
} satisfies Config
