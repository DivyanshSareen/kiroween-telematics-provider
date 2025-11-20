'use client';

/**
 * API Test Page
 * Quick diagnostic page to test API endpoints
 */

import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { vehicleService } from '@/lib/vehicle-service';
import { driverService } from '@/lib/driver-service';
import { tripService } from '@/lib/trip-service';

export default function TestAPIPage() {
  const [result, setResult] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const testEndpoint = async (name, testFn) => {
    try {
      setLoading(true);
      setError(null);
      setResult(null);
      
      const data = await testFn();
      setResult({ name, data });
    } catch (err) {
      setError({ name, error: err.message, status: err.status });
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold">API Test Page</h1>
      
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        <Button onClick={() => testEndpoint('Get Vehicles', () => vehicleService.getVehicles(1, 5))}>
          Test Get Vehicles
        </Button>
        
        <Button onClick={() => testEndpoint('Get Vehicle #1', () => vehicleService.getVehicleById(1))}>
          Test Get Vehicle #1
        </Button>
        
        <Button onClick={() => testEndpoint('Get Drivers', () => driverService.getDrivers(1, 5))}>
          Test Get Drivers
        </Button>
        
        <Button onClick={() => testEndpoint('Get Trips', () => tripService.getTrips(1, 5))}>
          Test Get Trips
        </Button>
      </div>

      {loading && <div>Loading...</div>}
      
      {error && (
        <Card className="border-red-500">
          <CardHeader>
            <CardTitle className="text-red-600">Error: {error.name}</CardTitle>
          </CardHeader>
          <CardContent>
            <pre className="text-sm overflow-auto">
              {JSON.stringify(error, null, 2)}
            </pre>
          </CardContent>
        </Card>
      )}
      
      {result && (
        <Card className="border-green-500">
          <CardHeader>
            <CardTitle className="text-green-600">Success: {result.name}</CardTitle>
          </CardHeader>
          <CardContent>
            <pre className="text-sm overflow-auto max-h-96">
              {JSON.stringify(result.data, null, 2)}
            </pre>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
