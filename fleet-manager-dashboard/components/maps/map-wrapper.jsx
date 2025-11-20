'use client';

/**
 * MapWrapper component
 * Handles SSR issues with Leaflet by using dynamic imports
 * This component should be used as a wrapper for all map components
 */

import { useEffect, useState } from 'react';
import { setupLeafletIcons } from './leaflet-setup';

export default function MapWrapper({ children, className = '' }) {
  const [isClient, setIsClient] = useState(false);

  useEffect(() => {
    // Setup Leaflet icons once on client side
    setupLeafletIcons();
    setIsClient(true);
  }, []);

  // Don't render map on server side
  if (!isClient) {
    return (
      <div className={`flex items-center justify-center bg-gray-100 rounded-lg ${className}`}>
        <div className="text-gray-500">Loading map...</div>
      </div>
    );
  }

  return (
    <div className={className}>
      {children}
    </div>
  );
}
