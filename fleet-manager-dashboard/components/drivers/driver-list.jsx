'use client';

/**
 * DriverList Component
 * Displays a grid of driver cards with empty state
 */

import DriverCard from './driver-card';
import { Users } from 'lucide-react';

export default function DriverList({ drivers }) {
  // Empty state when no drivers exist
  if (!drivers || drivers.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-16 px-4 text-center bg-white rounded-lg border border-gray-200 shadow-sm">
        <div className="bg-gray-100 rounded-full p-4 mb-4">
          <Users className="h-12 w-12 text-muted-foreground" />
        </div>
        <h3 className="text-xl font-semibold text-gray-900 mb-2">
          No drivers yet
        </h3>
        <p className="text-muted-foreground max-w-md text-sm">
          Get started by creating your first driver account. They will appear here once created.
        </p>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
      {drivers.map((driver) => (
        <DriverCard key={driver.id} driver={driver} />
      ))}
    </div>
  );
}
