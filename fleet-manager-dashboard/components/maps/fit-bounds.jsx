'use client';

/**
 * FitBounds component
 * Automatically adjusts map bounds to fit all provided coordinates
 * Must be used inside a MapContainer
 */

import { useEffect } from 'react';
import { useMap } from 'react-leaflet';

export default function FitBounds({ bounds }) {
  const map = useMap();
  
  useEffect(() => {
    if (bounds && bounds.length > 0) {
      map.fitBounds(bounds, { padding: [50, 50] });
    }
  }, [bounds, map]);
  
  return null;
}
