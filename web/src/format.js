const rupees = new Intl.NumberFormat('en-IN', { maximumFractionDigits: 2 })

export function capital(n) {
  if (n >= 1e7) return `₹${rupees.format(n / 1e7)} crore`
  if (n >= 1e5) return `₹${rupees.format(n / 1e5)} lakh`
  return `₹${rupees.format(n)}`
}

export const date = (iso) =>
  new Date(iso + 'T00:00:00').toLocaleDateString('en-IN', { day: 'numeric', month: 'short', year: 'numeric' })
