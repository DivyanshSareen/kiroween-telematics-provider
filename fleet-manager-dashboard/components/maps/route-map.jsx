'use client';

/**
 * RouteMap component
 * Displays a trip route with polyline and start/end markers
 * Used for trip details visualization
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

const Polyline = dynamic(
  () => import('react-leaflet').then((mod) => mod.Polyline),
  { ssr: false }
);

// Dynamically import FitBounds component to avoid SSR issues
const FitBounds = dynamic(
  () => import('./fit-bounds'),
  { ssr: false }
);

export default function RouteMap({
  route = [],
  startLocation,
  endLocation,
  className = 'h-96 w-full rounded-lg'
}) {
  // Validate inputs
  if (!startLocation || !endLocation) {
    return (
      <div className={`flex items-center justify-center bg-gray-100 rounded-lg ${className}`}>
        <div className="text-gray-500">Missing start or end location</div>
      </div>
    );
  }

  if (!Array.isArray(route) || route.length === 0) {
    return (
      <div className={`flex items-center justify-center bg-gray-100 rounded-lg ${className}`}>
        <div className="text-gray-500">No route data available</div>
      </div>
    );
  }

  // Convert route to Leaflet format [lat, lng]
  const routePositions = route.map(point => [point.latitude, point.longitude]);
  const startPosition = [startLocation.latitude, startLocation.longitude];
  const endPosition = [endLocation.latitude, endLocation.longitude];

  // Calculate bounds for all points
  const allPoints = [startPosition, endPosition, ...routePositions];
  const bounds = allPoints;

  // Use center of route as initial center
  const center = startPosition;

  return (
    <MapWrapper className={className}>
      <MapContainer
        center={center}
        zoom={13}
        scrollWheelZoom={true}
        style={{ height: '100%', width: '100%' }}
      >
        <TileLayer
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
          url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
        />
        
        {/* Route polyline */}
        <Polyline
          positions={routePositions}
          color="blue"
          weight={3}
          opacity={0.7}
        />
        
        {/* Start marker */}
        <Marker position={startPosition}>
          <Popup>Start Location</Popup>
        </Marker>
        
        {/* End marker */}
        <Marker position={endPosition}>
          <Popup>End Location</Popup>
        </Marker>
        
        {/* Auto-fit bounds */}
        <FitBounds bounds={bounds} />
      </MapContainer>
    </MapWrapper>
  );
}
