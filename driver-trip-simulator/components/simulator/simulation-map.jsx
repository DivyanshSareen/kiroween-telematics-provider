'use client';

import { useState, useEffect, useRef } from 'react';
import { Marker, Polyline, Popup } from 'react-leaflet';
import MapWrapper from '@/components/maps/map-wrapper';
import FitBounds from '@/components/maps/fit-bounds';
import L from 'leaflet';

// Custom marker icon with theme color
const customIcon = L.divIcon({
  className: 'custom-marker',
  html: `<div style="background-color: #00A9CE; width: 12px; height: 12px; border-radius: 50%; border: 2px solid white; box-shadow: 0 2px 4px rgba(0,0,0,0.3);"></div>`,
  iconSize: [12, 12],
  iconAnchor: [6, 6],
});

/**
 * SimulationMap Component
 * Displays GPS points on a map with route visualization
 * Supports animation of GPS points appearing sequentially
 */
export default function SimulationMap({ 
  gpsPoints = [], 
  isSimulating = false,
  onSimulationComplete 
}) {
  const [visiblePoints, setVisiblePoints] = useState([]);
  const [isComplete, setIsComplete] = useState(false);
  const [mounted, setMounted] = useState(false);

  // Ensure component is mounted before rendering map
  useEffect(() => {
    setMounted(true);
    return () => setMounted(false);
  }, []);

  // Reset visible points when GPS points change or simulation starts
  useEffect(() => {
    if (gpsPoints.length > 0 && !isSimulating) {
      // Show all points initially when not simulating
      setVisiblePoints(gpsPoints);
      setIsComplete(false);
    }
  }, [gpsPoints, isSimulating]);

  // Handle animation when simulation starts
  useEffect(() => {
    if (!isSimulating || gpsPoints.length === 0) {
      return;
    }

    // Reset to empty when simulation starts
    setVisiblePoints([]);
    setIsComplete(false);

    let currentIndex = 0;
    const interval = setInterval(() => {
      if (currentIndex < gpsPoints.length) {
        setVisiblePoints(prev => [...prev, gpsPoints[currentIndex]]);
        currentIndex++;
        
        // Check if we just added the last point
        if (currentIndex === gpsPoints.length) {
          clearInterval(interval);
          setIsComplete(true);
          if (onSimulationComplete) {
            onSimulationComplete();
          }
        }
      }
    }, 500); // Show a new point every 500ms

    return () => clearInterval(interval);
  }, [isSimulating, gpsPoints, onSimulationComplete]);

  if (!mounted || gpsPoints.length === 0) {
    return (
      <div className="w-full h-[500px] rounded-lg bg-muted flex items-center justify-center">
        <p className="text-muted-foreground">
          {!mounted ? 'Loading map...' : 'Select a trip to view the route'}
        </p>
      </div>
    );
  }

  // Create polyline coordinates from visible points
  const polylinePositions = visiblePoints
    .filter(point => point && point.latitude !== undefined && point.longitude !== undefined)
    .map(point => [point.latitude, point.longitude]);

  // Calculate center from first GPS point
  const center = [gpsPoints[0].latitude, gpsPoints[0].longitude];

  return (
    <div className="space-y-4">
      <MapWrapper center={center}>
        <FitBounds gpsPoints={gpsPoints} />
        
        {/* Draw polyline connecting visible GPS points */}
        {visiblePoints.length > 1 && (
          <Polyline
            positions={polylinePositions}
            color="#00A9CE"
            weight={5}
            opacity={0.7}
          />
        )}

        {/* Display markers for visible GPS points */}
        {visiblePoints
          .filter(point => point && point.latitude !== undefined && point.longitude !== undefined)
          .map((point, index) => (
            <Marker
              key={`${point.latitude}-${point.longitude}-${index}`}
              position={[point.latitude, point.longitude]}
              icon={customIcon}
            >
              <Popup>
                <div className="text-sm">
                  <p className="font-semibold">Point {index + 1}</p>
                  <p>Lat: {point.latitude.toFixed(6)}</p>
                  <p>Lng: {point.longitude.toFixed(6)}</p>
                  <p className="text-xs text-muted-foreground mt-1">
                    {new Date(point.timestamp).toLocaleString()}
                  </p>
                </div>
              </Popup>
            </Marker>
          ))}
      </MapWrapper>

      {/* Completion indicator */}
      {isComplete && (
        <div className="text-center p-4 bg-green-50 border border-green-200 rounded-lg">
          <p className="text-green-800 font-medium">
            ✓ Simulation complete! All {gpsPoints.length} GPS points displayed.
          </p>
        </div>
      )}

      {/* Progress indicator during simulation */}
      {isSimulating && !isComplete && (
        <div className="text-center p-4 bg-blue-50 border border-blue-200 rounded-lg">
          <p className="text-blue-800">
            Displaying GPS points: {visiblePoints.length} / {gpsPoints.length}
          </p>
        </div>
      )}
    </div>
  );
}
