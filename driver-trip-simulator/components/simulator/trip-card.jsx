'use client';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getDateDaysAgo } from '@/lib/timestamp-utils';

/**
 * TripCard Component
 * Displays individual trip information with selection state
 */
export default function TripCard({ trip, isSelected, onClick }) {
  // Calculate the assigned date based on daysAgo
  const assignedDate = getDateDaysAgo(trip.daysAgo);
  const formattedDate = assignedDate.toLocaleDateString('en-US', {
    weekday: 'long',
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  });

  return (
    <Card
      className={`cursor-pointer transition-all hover:shadow-md ${
        isSelected ? 'ring-2 ring-primary border-primary' : ''
      }`}
      onClick={onClick}
    >
      <CardHeader>
        <CardTitle className="text-lg">{trip.name}</CardTitle>
        <CardDescription>{trip.description}</CardDescription>
      </CardHeader>
      <CardContent className="space-y-2">
        <div className="text-sm">
          <span className="font-medium">Date:</span> {formattedDate}
        </div>
        <div className="text-sm">
          <span className="font-medium">Start:</span> {trip.startLocation}
        </div>
        <div className="text-sm">
          <span className="font-medium">End:</span> {trip.endLocation}
        </div>
        <div className="text-sm">
          <span className="font-medium">GPS Points:</span> {trip.gpsPoints.length}
        </div>
        {isSelected && (
          <div className="mt-3 pt-3 border-t">
            <span className="text-sm font-medium text-primary">✓ Selected</span>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
