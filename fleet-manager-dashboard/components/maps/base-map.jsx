'use client';

/**
 * BaseMap component
 * A basic Leaflet map component for testing the setup
 * This demonstrates proper SSR handling with dynamic imports
 */

import dynamic from 'next/dynamic';
import MapWrapper from './map-wrapper';

// Dynamically import MapContainer and other Leaflet components with SSR disabled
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

export default function BaseMap({
  center = [51.505, -0.09],
  zoom = 13,
  className = 'h-96 w-full rounded-lg',
  children
}) {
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
        {children}
      </MapContainer>
    </MapWrapper>
  );
}

// Export Leaflet components for use in other map components
export { Marker, Popup };
