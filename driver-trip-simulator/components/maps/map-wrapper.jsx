'use client';

import { useEffect, useRef, useState } from 'react';
import { MapContainer, TileLayer } from 'react-leaflet';
import BaseMap from './base-map';
import './leaflet-setup';

/**
 * MapWrapper Component
 * Provides a configured MapContainer with OpenStreetMap tiles
 * Uses unique container IDs to prevent reinitialization errors
 */
export default function MapWrapper({ 
  center = [37.7749, -122.4194], 
  zoom = 13, 
  children,
  className = "w-full h-[500px] rounded-lg"
}) {
  // Generate a unique ID for this map instance
  const [containerId] = useState(() => `map-${Math.random().toString(36).substr(2, 9)}`);
  const containerRef = useRef(null);

  useEffect(() => {
    // Cleanup function to remove the map container
    return () => {
      if (containerRef.current) {
        // Remove all Leaflet-related classes and data
        const mapDiv = containerRef.current.querySelector('.leaflet-container');
        if (mapDiv && mapDiv._leaflet_id) {
          delete mapDiv._leaflet_id;
        }
      }
    };
  }, []);

  return (
    <BaseMap>
      <div className={className} ref={containerRef} id={containerId}>
        <MapContainer
          center={center}
          zoom={zoom}
          style={{ height: '100%', width: '100%' }}
          scrollWheelZoom={true}
        >
          <TileLayer
            attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
            url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
          />
          {children}
        </MapContainer>
      </div>
    </BaseMap>
  );
}
