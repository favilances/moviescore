/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    './index.html',
    './src/**/*.{vue,js,ts,jsx,tsx}',
  ],
  theme: {
    extend: {
      fontFamily: {
        sans: ['"Plus Jakarta Sans"', 'Inter', 'ui-sans-serif', 'system-ui'],
        display: ['Orbitron', 'sans-serif'],
      },
      colors: {
        background: '#000000',
        surface: '#0a0a0a',
        primary: '#00f3ff',
        secondary: '#00ff9d',
        accent: '#ffffff',
        muted: '#666666',
        success: '#1cc8a0',
        warning: '#f7b500',
        danger: '#ff6f6f',
      },
      boxShadow: {
        panel: '0 24px 80px rgba(28, 21, 54, 0.45)',
        glow: '0 0 20px rgba(0, 243, 255, 0.5)',
        'glow-green': '0 0 20px rgba(0, 255, 157, 0.5)',
      },
      borderRadius: {
        xl: '20px',
      },
      backgroundImage: {
        'radial-dusk': 'radial-gradient(circle at top left, rgba(0, 243, 255, 0.15), rgba(0, 0, 0, 0.1))',
      },
    },
  },
  plugins: [
    require('@tailwindcss/forms'),
  ],
};
