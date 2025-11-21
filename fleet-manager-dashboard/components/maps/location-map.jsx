'use client';

/**
 * LocationMap component
 * Displays a single location marker on a map
 * Used for vehicle and driver last known locations
 */

import dynamic from 'next/dynamic';
import MapWrapper from './map-wrapper';
import L from 'leaflet';

// Custom marker icon with theme color
const customIcon = L.divIcon({
  className: 'custom-marker',
  html: `<div style="background-color: #00A9CE; width: 16px; height: 16px; border-radius: 50%; border: 3px solid white; box-shadow: 0 2px 6px rgba(0,0,0,0.4);"></div>`,
  iconSize: [16, 16],
  iconAnchor: [8, 8],
});

// Dynamically import Leaflet components with SSR disabled
const MapContainer = dynamic(
  () => import('react-leaflet').then((mod) => mod.MapContainer),
  { ssr: false }
);

const TileLayer = dynamic(
  () => import('react-leaflet').then((mod) => mod.TileLayer),
  { ssr: false }
);

const Marker = dynamic(
  () => import('react-leaflet').then((mod) => mod.Marker),
  { ssr: false }
);

const Popup = dynamic(
  () => import('react-leaflet').then((mod) => mod.Popup),
  { ssr: false }
);

export default function LocationMap({
  latitude,
  longitude,
  label,
  zoom = 15,
  className = 'h-96 w-full rounded-lg'
}) {
  // Validate coordinates
  if (typeof latitude !== 'number' || typeof longitude !== 'number') {
    return (
      <div className={`flex items-center justify-center bg-gray-100 rounded-lg ${className}`}>
        <div className="text-gray-500">Invalid coordinates</div>
      </div>
    );
  }

  const center = [latitude, longitude];

  return (
    <MapWrapper className={className}>
      <MapContainer
        center={center}
        zoom={zoom}
        scrollWheelZoom={true}
        style={{ height: '100%', width: '100%' }}
      >
        <TileLayer
          attribution='&copy; <a href="https://carto.com/">CARTO</a>'
          url="https://{s}.basemaps.cartocdn.com/rastertiles/voyager/{z}/{x}/{y}{r}.png"
        />
        <Marker position={center} icon={customIcon}>
          {label && <Popup>{label}</Popup>}
        </Marker>
      </MapContainer>
    </MapWrapper>
  );
}
