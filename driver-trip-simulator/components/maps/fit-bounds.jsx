'use client';

import { useEffect } from 'react';
import { useMap } from 'react-leaflet';

/**
 * FitBounds Component
 * Automatically adjusts map bounds to show all GPS points
 */
export default function FitBounds({ gpsPoints }) {
  const map = useMap();

  useEffect(() => {
    if (!gpsPoints || gpsPoints.length === 0) {
      return;
    }

    // Calculate bounds from GPS points
    const bounds = gpsPoints.map(point => [point.latitude, point.longitude]);
    
    // Fit map to bounds with padding
    map.fitBounds(bounds, { padding: [50, 50] });
  }, [gpsPoints, map]);

  return null;
}
