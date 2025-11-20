# Map Components

This directory contains Leaflet map components with proper Next.js SSR handling.

## Setup

The map infrastructure includes:

1. **Leaflet CSS**: Imported in `app/layout.tsx`
2. **Icon Fix**: Configured in `leaflet-setup.js` to fix default marker icons in Next.js
3. **SSR Handling**: `MapWrapper` component handles client-side only rendering
4. **Dynamic Imports**: Map components use Next.js dynamic imports with `ssr: false`

## Components

### MapWrapper
Base wrapper component that handles SSR issues. All map components should be wrapped with this component.

```jsx
import { MapWrapper } from '@/components/maps';

<MapWrapper className="h-96">
  {/* Map content */}
</MapWrapper>
```

### BaseMap
A basic Leaflet map component with OpenStreetMap tiles. Can be used as a foundation for more specific map components.

```jsx
import { BaseMap } from '@/components/maps';

<BaseMap 
  center={[51.505, -0.09]} 
  zoom={13}
  className="h-96 w-full"
>
  {/* Add markers, polylines, etc. */}
</BaseMap>
```

## Usage

When creating new map components:

1. Use `'use client'` directive at the top of the file
2. Import Leaflet components dynamically with `ssr: false`
3. Wrap your map in `MapWrapper` or use `BaseMap` as a foundation
4. The Leaflet icon fix is automatically applied on client-side mount

## Example

```jsx
'use client';

import dynamic from 'next/dynamic';
import { BaseMap } from '@/components/maps';

const Marker = dynamic(
  () => import('react-leaflet').then((mod) => mod.Marker),
  { ssr: false }
);

const Popup = dynamic(
  () => import('react-leaflet').then((mod) => mod.Popup),
  { ssr: false }
);

export default function LocationMap({ latitude, longitude, label }) {
  return (
    <BaseMap center={[latitude, longitude]} zoom={15}>
      <Marker position={[latitude, longitude]}>
        <Popup>{label}</Popup>
      </Marker>
    </BaseMap>
  );
}
```

## Requirements Addressed

- **2.4**: Vehicle last known location display on map
- **4.4**: Driver last known location display on map
- **6.4**: Trip route display on map
- **7.4**: GPS tracking data display on map
