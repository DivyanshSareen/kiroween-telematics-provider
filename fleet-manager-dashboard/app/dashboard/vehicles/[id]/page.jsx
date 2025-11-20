'use client';

/**
 * Vehicle Details Page
 * Displays detailed information about a specific vehicle
 * Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 10.4
 */

import { useState, useEffect } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { ArrowLeft, Car, User, MapPin, Activity } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import LocationMap from '@/components/maps/location-map';
import { LoadingSpinner } from '@/components/common/loading-spinner';
import { ErrorAlert } from '@/components/common/error-alert';
import { vehicleService } from '@/lib/vehicle-service';

export default function VehicleDetailsPage() {
  const router = useRouter();
  const params = useParams();
  const vehicleId = params.id;
  
  // State management
  const [vehicle, setVehicle] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // Fetch vehicle details
  useEffect(() => {
    const fetchVehicleDetails = async () => {
      try {
        setLoading(true);
        setError(null);
        
        const response = await vehicleService.getVehicleById(vehicleId);
        setVehicle(response);
      } catch (err) {
        setError(err.message || 'Failed to load vehicle details');
      } finally {
        setLoading(false);
      }
    };

    if (vehicleId) {
      fetchVehicleDetails();
    }
  }, [vehicleId]);

  // Handle back navigation
  const handleBack = () => {
    router.push('/dashboard/vehicles');
  };

  // Loading state
  if (loading) {
    return (
      <div className="flex justify-center py-12">
        <LoadingSpinner size="lg" text="Loading vehicle details..." />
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
          Back to Vehicles
        </Button>
        <ErrorAlert message={error} />
      </div>
    );
  }

  // No vehicle found
  if (!vehicle) {
    return (
      <div className="space-y-6">
        <Button
          variant="ghost"
          onClick={handleBack}
          className="flex items-center gap-2"
        >
          <ArrowLeft className="h-4 w-4" />
          Back to Vehicles
        </Button>
        <ErrorAlert message="Vehicle not found" />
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
        Back to Vehicles
      </Button>

      {/* Page header */}
      <div className="flex items-center gap-3">
        <div className="bg-primary/10 rounded-full p-3">
          <Car className="h-6 w-6 text-primary" />
        </div>
        <div>
          <h1 className="text-3xl font-bold text-gray-900">{vehicle.name}</h1>
          <p className="text-muted-foreground">Vehicle Details</p>
        </div>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Vehicle Specifications */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Car className="h-5 w-5" />
              Vehicle Specifications
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <p className="text-sm text-muted-foreground">VIN</p>
                <p className="font-medium">{vehicle.vin}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Year</p>
                <p className="font-medium">{vehicle.year}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Make</p>
                <p className="font-medium">{vehicle.make}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Model</p>
                <p className="font-medium">{vehicle.model}</p>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* Assigned Driver */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <User className="h-5 w-5" />
              Assigned Driver
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {vehicle.driver_name ? (
              <div className="space-y-2">
                <div>
                  <p className="text-sm text-muted-foreground">Name</p>
                  <p className="font-medium">{vehicle.driver_name}</p>
                </div>
                {vehicle.driver_phone && (
                  <div>
                    <p className="text-sm text-muted-foreground">Phone</p>
                    <p className="font-medium">{vehicle.driver_phone}</p>
                  </div>
                )}
              </div>
            ) : (
              <p className="text-muted-foreground italic">No driver assigned</p>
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
              <p className="text-2xl font-bold">{vehicle.total_trips || 0}</p>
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
            {vehicle.last_location ? (
              <div className="space-y-2">
                <div className="text-sm">
                  <p className="text-muted-foreground">Coordinates</p>
                  <p className="font-mono text-xs">
                    {vehicle.last_location.latitude.toFixed(6)}, {vehicle.last_location.longitude.toFixed(6)}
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
      {vehicle.last_location && (
        <Card>
          <CardHeader>
            <CardTitle>Location Map</CardTitle>
          </CardHeader>
          <CardContent>
            <LocationMap
              latitude={vehicle.last_location.latitude}
              longitude={vehicle.last_location.longitude}
              label={vehicle.name}
              zoom={15}
              className="h-96 w-full rounded-lg"
            />
          </CardContent>
        </Card>
      )}
    </div>
  );
}
