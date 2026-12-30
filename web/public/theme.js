// Before the first paint, so that the page does not blink.
try {
  const saved = localStorage.getItem('vidminok-theme')
  if (saved === 'light' || saved === 'dark') document.documentElement.dataset.theme = saved
} catch { /* storage is off */ }
