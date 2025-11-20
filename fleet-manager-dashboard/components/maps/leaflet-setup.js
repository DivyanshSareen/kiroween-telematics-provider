/**
 * Leaflet setup and configuration for Next.js
 * Fixes the default marker icon issue in Next.js SSR environment
 */

import L from 'leaflet';

// Fix Leaflet default marker icon issue in Next.js
// This must be called before any map components are rendered
export function setupLeafletIcons() {
  // Only run in browser environment
  if (typeof window === 'undefined') return;

  delete L.Icon.Default.prototype._getIconUrl;

  L.Icon.Default.mergeOptions({
    iconRetinaUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon-2x.png',
    iconUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon.png',
    shadowUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-shadow.png',
    iconSize: [25, 41],
    iconAnchor: [12, 41],
    popupAnchor: [1, -34],
    shadowSize: [41, 41]
  });
}
