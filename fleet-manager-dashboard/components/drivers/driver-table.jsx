'use client';

/**
 * DriverTable Component
 * Displays a table of drivers with clickable rows
 * Requirements: 3.2, 3.4
 */

import { Users } from 'lucide-react';

export default function DriverTable({ drivers, onDriverClick }) {
  // Empty state when no drivers exist
  if (!drivers || drivers.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-16 px-4 text-center bg-card rounded-lg border shadow-sm">
        <div className="bg-muted rounded-full p-4 mb-4">
          <Users className="h-12 w-12 text-muted-foreground" />
        </div>
        <h3 className="text-xl font-semibold text-card-foreground mb-2">
          No drivers yet
        </h3>
        <p className="text-muted-foreground max-w-md text-sm">
          No drivers found in your fleet.
        </p>
      </div>
    );
  }

  return (
    <div className="bg-card rounded-lg border shadow-sm overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full">
          <thead className="bg-muted/50 border-b">
            <tr>
              <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider">
                Name
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider">
                Phone
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider">
                Vehicle
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase tracking-wider">
                Status
              </th>
            </tr>
          </thead>
          <tbody className="bg-card divide-y divide-border">
            {drivers.map((driver) => (
              <tr
                key={driver.id}
                onClick={() => onDriverClick && onDriverClick(driver.id)}
                className="hover:bg-accent/50 cursor-pointer transition-colors"
              >
                <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-card-foreground">
                  {driver.name}
                </td>
                <td className="px-6 py-4 whitespace-nowrap text-sm text-muted-foreground">
                  {driver.phone_number}
                </td>
                <td className="px-6 py-4 whitespace-nowrap text-sm text-muted-foreground">
                  {driver.vehicle_id ? (
                    <span>Vehicle #{driver.vehicle_id}</span>
                  ) : (
                    <span className="text-muted-foreground/60 italic">Unassigned</span>
                  )}
                </td>
                <td className="px-6 py-4 whitespace-nowrap">
                  {driver.is_active ? (
                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-accent text-accent-foreground">
                      Active
                    </span>
                  ) : (
                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted text-muted-foreground">
                      Inactive
                    </span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
