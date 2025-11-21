'use client';

/**
 * TrackingMap component
 * Displays GPS tracking data with markers and polyline
 * Used for driver GPS tracking visualization
 */

import dynamic from 'next/dynamic';
import MapWrapper from './map-wrapper';
import L from 'leaflet';

// Custom marker icon with theme color
const customIcon = L.divIcon({
  className: 'custom-marker',
  html: `<div style="background-color: #00A9CE; width: 12px; height: 12px; border-radius: 50%; border: 2px solid white; box-shadow: 0 2px 4px rgba(0,0,0,0.3);"></div>`,
  iconSize: [12, 12],
  iconAnchor: [6, 6],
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

const Polyline = dynamic(
  () => import('react-leaflet').then((mod) => mod.Polyline),
  { ssr: false }
);

// Dynamically import FitBounds component to avoid SSR issues
const FitBounds = dynamic(
  () => import('./fit-bounds'),
  { ssr: false }
);

// Format timestamp for display
function formatTimestamp(timestamp) {
  try {
    const date = new Date(timestamp);
    return date.toLocaleString();
  } catch (error) {
    return timestamp;
  }
}

export default function TrackingMap({
  gpsPoints = [],
  className = 'h-96 w-full rounded-lg'
}) {
  // Validate inputs
  if (!Array.isArray(gpsPoints) || gpsPoints.length === 0) {
    return (
      <div className={`flex items-center justify-center bg-gray-100 rounded-lg ${className}`}>
        <div className="text-gray-500">No GPS tracking data available</div>
      </div>
    );
  }

  // Sort GPS points by timestamp to ensure chronological order
  const sortedPoints = [...gpsPoints].sort((a, b) => {
    return new Date(a.timestamp) - new Date(b.timestamp);
  });

  // Convert GPS points to Leaflet format [lat, lng]
  const positions = sortedPoints.map(point => [point.latitude, point.longitude]);

  // Use first point as center
  const center = positions[0];

  return (
    <MapWrapper className={className}>
      <MapContainer
        center={center}
        zoom={13}
        scrollWheelZoom={true}
        style={{ height: '100%', width: '100%' }}
      >
        <TileLayer
          attribution='&copy; <a href="https://carto.com/">CARTO</a>'
          url="https://{s}.basemaps.cartocdn.com/rastertiles/voyager/{z}/{x}/{y}{r}.png"
        />
        
        {/* Polyline connecting all GPS points */}
        <Polyline
          positions={positions}
          color="#00A9CE"
          weight={5}
          opacity={0.8}
        />
        
        {/* Markers for each GPS ping */}
        {sortedPoints.map((point, index) => (
          <Marker
            key={`gps-${index}-${point.timestamp}`}
            position={[point.latitude, point.longitude]}
            icon={customIcon}
          >
            <Popup>
              <div>
                <strong>GPS Ping #{index + 1}</strong>
                <br />
                {formatTimestamp(point.timestamp)}
              </div>
            </Popup>
          </Marker>
        ))}
        
        {/* Auto-fit bounds to show all points */}
        <FitBounds bounds={positions} />
      </MapContainer>
    </MapWrapper>
  );
}
