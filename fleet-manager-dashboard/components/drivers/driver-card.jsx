'use client';

/**
 * DriverCard Component
 * Displays individual driver information in a card format
 */

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { User, Phone, Car } from 'lucide-react';

export default function DriverCard({ driver }) {
  return (
    <Card className="hover:shadow-lg transition-all duration-200 hover:-translate-y-0.5 border-gray-200">
      <CardHeader className="pb-3">
        <CardTitle className="flex items-center gap-2 text-lg">
          <User className="h-5 w-5 text-primary" />
          <span className="font-semibold">{driver.username}</span>
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <div className="flex items-center gap-2">
          <User className="h-4 w-4 text-muted-foreground flex-shrink-0" />
          <span className="text-sm text-gray-700">{driver.full_name}</span>
        </div>
        
        <div className="flex items-center gap-2">
          <Phone className="h-4 w-4 text-muted-foreground flex-shrink-0" />
          <span className="text-sm text-gray-700">{driver.phone_number}</span>
        </div>
        
        {driver.vehicle && (
          <div className="flex items-start gap-2 pt-3 mt-3 border-t border-gray-100">
            <Car className="h-4 w-4 text-muted-foreground flex-shrink-0 mt-0.5" />
            <div className="text-sm text-muted-foreground">
              <div className="font-medium text-gray-700">{driver.vehicle.make} {driver.vehicle.model}</div>
              {driver.vehicle.year && (
                <div className="text-xs mt-0.5">{driver.vehicle.year}</div>
              )}
              {driver.vehicle.vin && (
                <div className="text-xs mt-0.5 font-mono">VIN: {driver.vehicle.vin}</div>
              )}
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
