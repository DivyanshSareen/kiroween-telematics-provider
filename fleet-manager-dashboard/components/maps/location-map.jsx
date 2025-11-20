'use client';

/**
 * LocationMap component
 * Displays a single location marker on a map
 * Used for vehicle and driver last known locations
 */

import dynamic from 'next/dynamic';
import MapWrapper from './map-wrapper';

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
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
          url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
        />
        <Marker position={center}>
          {label && <Popup>{label}</Popup>}
        </Marker>
      </MapContainer>
    </MapWrapper>
  );
}
