export async function requestUserLocation(): Promise<{ lat: number; lng: number } | null> {
  try {
    const tg = (window as any).Telegram?.WebApp;
    if (tg?.LocationManager?.getLocation) {
      return await new Promise((resolve) => {
        tg.LocationManager.getLocation((loc: any) => {
          if (loc?.latitude && loc?.longitude) {
            resolve({ lat: loc.latitude, lng: loc.longitude });
          } else resolve(null);
        });
      });
    }
  } catch { /* ignore */ }

  if (!navigator.geolocation) return null;
  try {
    const pos = await new Promise<GeolocationPosition>((res, rej) => {
      navigator.geolocation.getCurrentPosition(res, rej, {
        enableHighAccuracy: false,
        timeout: 8000,
        maximumAge: 120000,
      });
    });
    return { lat: pos.coords.latitude, lng: pos.coords.longitude };
  } catch {
    return null;
  }
}
