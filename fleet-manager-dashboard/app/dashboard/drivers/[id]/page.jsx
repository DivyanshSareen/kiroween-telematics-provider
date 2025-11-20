'use client';

/**
 * Driver Details Page
 * Displays detailed information about a specific driver
 * Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 10.4
 */

import { useState, useEffect } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { ArrowLeft, User, Car, MapPin, Activity, Navigation } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import LocationMap from '@/components/maps/location-map';
import { LoadingSpinner } from '@/components/common/loading-spinner';
import { ErrorAlert } from '@/components/common/error-alert';
import { driverService } from '@/lib/driver-service';

export default function DriverDetailsPage() {
  const router = useRouter();
  const params = useParams();
  const driverId = params.id;
  
  // State management
  const [driver, setDriver] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // Fetch driver details
  useEffect(() => {
    const fetchDriverDetails = async () => {
      try {
        setLoading(true);
        setError(null);
        
        const response = await driverService.getDriverById(driverId);
        setDriver(response);
      } catch (err) {
        setError(err.message || 'Failed to load driver details');
      } finally {
        setLoading(false);
      }
    };

    if (driverId) {
      fetchDriverDetails();
    }
  }, [driverId]);

  // Handle back navigation
  const handleBack = () => {
    router.push('/dashboard/drivers');
  };

  // Handle GPS tracking navigation
  const handleGPSTracking = () => {
    router.push(`/dashboard/drivers/${driverId}/tracking`);
  };

  // Loading state
  if (loading) {
    return (
      <div className="flex justify-center py-12">
        <LoadingSpinner size="lg" text="Loading driver details..." />
      </div>
    );
  }

  // Error state
  if (error) {
    return (
      <div className="space-y-6">
        <Button
          variant="ghost"
          onClick={handleBack}
          className="flex items-center gap-2"
        >
          <ArrowLeft className="h-4 w-4" />
          Back to Drivers
        </Button>
        <ErrorAlert message={error} />
      </div>
    );
  }

  // No driver found
  if (!driver) {
    return (
      <div className="space-y-6">
        <Button
          variant="ghost"
          onClick={handleBack}
          className="flex items-center gap-2"
        >
          <ArrowLeft className="h-4 w-4" />
          Back to Drivers
        </Button>
        <ErrorAlert message="Driver not found" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Back button */}
      <Button
        variant="ghost"
        onClick={handleBack}
        className="flex items-center gap-2"
      >
        <ArrowLeft className="h-4 w-4" />
        Back to Drivers
      </Button>

      {/* Page header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="bg-primary/10 rounded-full p-3">
            <User className="h-6 w-6 text-primary" />
          </div>
          <div>
            <h1 className="text-3xl font-bold text-gray-900">{driver.name}</h1>
            <p className="text-muted-foreground">Driver Details</p>
          </div>
        </div>
        
        {/* GPS Tracking Button */}
        <Button
          onClick={handleGPSTracking}
          className="flex items-center gap-2"
        >
          <Navigation className="h-4 w-4" />
          View GPS Tracking
        </Button>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Driver Information */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <User className="h-5 w-5" />
              Driver Information
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div>
              <p className="text-sm text-muted-foreground">Name</p>
              <p className="font-medium">{driver.name}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Phone Number</p>
              <p className="font-medium">{driver.phone_number}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Status</p>
              {driver.is_active ? (
                <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
                  Active
                </span>
              ) : (
                <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800">
                  Inactive
                </span>
              )}
            </div>
          </CardContent>
        </Card>

        {/* Assigned Vehicle */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Car className="h-5 w-5" />
              Assigned Vehicle
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {driver.vehicle_name ? (
              <div className="space-y-2">
                <div>
                  <p className="text-sm text-muted-foreground">Vehicle Name</p>
                  <p className="font-medium">{driver.vehicle_name}</p>
                </div>
                {driver.vehicle_id && (
                  <div>
                    <p className="text-sm text-muted-foreground">Vehicle ID</p>
                    <p className="font-medium">{driver.vehicle_id}</p>
                  </div>
                )}
              </div>
            ) : (
              <p className="text-muted-foreground italic">No vehicle assigned</p>
            )}
          </CardContent>
        </Card>

        {/* Trip Statistics */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Activity className="h-5 w-5" />
              Trip Statistics
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div>
              <p className="text-sm text-muted-foreground">Total Trips</p>
              <p className="text-2xl font-bold">{driver.total_trips || 0}</p>
            </div>
          </CardContent>
        </Card>

        {/* Last Known Location */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <MapPin className="h-5 w-5" />
              Last Known Location
            </CardTitle>
          </CardHeader>
          <CardContent>
            {driver.last_location ? (
              <div className="space-y-2">
                <div className="text-sm">
                  <p className="text-muted-foreground">Coordinates</p>
                  <p className="font-mono text-xs">
                    {driver.last_location.latitude.toFixed(6)}, {driver.last_location.longitude.toFixed(6)}
                  </p>
                </div>
              </div>
            ) : (
              <p className="text-muted-foreground italic">No location data available</p>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Map Section */}
      {driver.last_location && (
        <Card>
          <CardHeader>
            <CardTitle>Location Map</CardTitle>
          </CardHeader>
          <CardContent>
            <LocationMap
              latitude={driver.last_location.latitude}
              longitude={driver.last_location.longitude}
              label={driver.name}
              zoom={15}
              className="h-96 w-full rounded-lg"
            />
          </CardContent>
        </Card>
      )}
    </div>
  );
}
