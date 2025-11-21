# Maps Components

This directory contains all map-related components for the Driver Trip Simulator application.

## Components

### BaseMap
Client-side only wrapper component that ensures Leaflet components only render in the browser.

**Usage:**
```jsx
<BaseMap>
  {/* Leaflet components here */}
</BaseMap>
```

### MapWrapper
Pre-configured MapContainer with OpenStreetMap tiles and responsive styling.

**Props:**
- `center`: Array [lat, lng] - Initial map center (default: [37.7749, -122.4194])
- `zoom`: Number - Initial zoom level (default: 13)
- `children`: React nodes - Map layers and markers
- `className`: String - Custom CSS classes (default: "w-full h-[500px] rounded-lg")

**Usage:**
```jsx
<MapWrapper center={[37.7749, -122.4194]} zoom={13}>
  <Marker position={[37.7749, -122.4194]} />
</MapWrapper>
```

### FitBounds
Automatically adjusts map bounds to show all GPS points.

**Props:**
- `gpsPoints`: Array of GPS point objects with latitude and longitude

**Usage:**
```jsx
<MapWrapper>
  <FitBounds gpsPoints={gpsPoints} />
  {/* Other map components */}
</MapWrapper>
```

## Setup

The `leaflet-setup.js` module handles:
- Leaflet CSS imports
- Default marker icon configuration
- Fixes for webpack bundling issues

This module is automatically imported by MapWrapper.

## SSR Considerations

Leaflet requires the `window` object and cannot be server-side rendered. Components using Leaflet should be:

1. Wrapped in `BaseMap` component, or
2. Dynamically imported with `ssr: false`:

```jsx
const MapComponent = dynamic(
  () => import('./map-component'),
  { ssr: false }
);
```

## Dependencies

- `leaflet`: ^1.9.4
- `react-leaflet`: ^4.2.1
- `@types/leaflet`: ^1.9.8 (dev)
