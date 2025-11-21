'use client';

import { useEffect, useState } from 'react';

/**
 * BaseMap Component
 * Wrapper component that handles client-side only rendering of Leaflet maps
 * This is necessary because Leaflet requires the window object
 */
export default function BaseMap({ children, fallback = null }) {
  const [isClient, setIsClient] = useState(false);

  useEffect(() => {
    setIsClient(true);
  }, []);

  if (!isClient) {
    return fallback || (
      <div className="w-full h-full flex items-center justify-center bg-muted">
        <p className="text-muted-foreground">Loading map...</p>
      </div>
    );
  }

  return <>{children}</>;
}
