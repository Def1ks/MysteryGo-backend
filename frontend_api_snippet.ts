export function getStartFeedback(): { historyId: number; wentAlready: boolean } | null {
  try {
    const w = window as unknown as {
      Telegram?: { WebApp?: { initDataUnsafe?: { start_param?: string } } };
    };
    const sp = w.Telegram?.WebApp?.initDataUnsafe?.start_param;
    if (sp && sp.startsWith('fb_')) {
      const rest = sp.slice(3); // "42" или "42_went"
      const parts = rest.split('_');
      const n = Number(parts[0]);
      if (!Number.isNaN(n)) {
        return { historyId: n, wentAlready: parts[1] === 'went' };
      }
    }
  } catch {
    /* ignore */
  }
  return null;
}
