module.exports = {
  content: ['./static/**/*.html', './static/**/*.js'],
  theme: {
    extend: {
      fontFamily: { sans: ['"Hind Siliguri"', 'system-ui', 'sans-serif'] },
      borderRadius: { '2xl': '1.5rem' }
    }
  },
  safelist: [
    'justify-end', 'justify-start',
    'text-rose-700', 'text-emerald-700',
    'bg-emerald-100', 'text-emerald-700', 'bg-blue-100', 'text-blue-800', 'bg-amber-100', 'text-amber-800'
  ]
};
