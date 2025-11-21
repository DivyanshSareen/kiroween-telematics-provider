'use client';

import { useState } from 'react';
import { getAllTrips } from '@/lib/trip-service';
import TripCard from './trip-card';
import { Button } from '@/components/ui/button';

/**
 * TripSelector Component
 * Displays all available trips and handles trip selection
 */
export default function TripSelector({ onTripSelect, selectedTrip }) {
  const trips = getAllTrips();

  const handleTripClick = (trip) => {
    onTripSelect(trip);
  };

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold mb-2">Select a Trip Route</h2>
        <p className="text-muted-foreground">
          Choose from four predefined trip routes to simulate
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {trips.map((trip) => (
          <TripCard
            key={trip.id}
            trip={trip}
            isSelected={selectedTrip?.id === trip.id}
            onClick={() => handleTripClick(trip)}
          />
        ))}
      </div>
    </div>
  );
}
