'use client';

/**
 * Trip Details Page
 * Displays detailed information about a specific trip
 * Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 10.4
 */

import { useState, useEffect } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { ArrowLeft, MapPin, Car, User, Clock, Gauge, Timer } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import RouteMap from '@/components/maps/route-map';
import { LoadingSpinner } from '@/components/common/loading-spinner';
import { ErrorAlert } from '@/components/common/error-alert';
import { tripService } from '@/lib/trip-service';

/**
 * Format ISO 8601 timestamp to human-readable format
 */
function formatTimestamp(isoString) {
  if (!isoString) return 'N/A';
  
  try {
    const date = new Date(isoString);
    return date.toLocaleString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  } catch (error) {
    return 'Invalid date';
  }
}

/**
 * Format duration in minutes to human-readable format
 */
function formatDuration(minutes) {
  if (!minutes || minutes < 0) return '0m';
  
  const hours = Math.floor(minutes / 60);
  const mins = Math.round(minutes % 60);
  
  if (hours > 0) {
    return `${hours}h ${mins}m`;
  }
  return `${mins}m`;
}

/**
 * Format distance in kilometers
 */
function formatDistance(km) {
  if (!km || km < 0) return '0 km';
  return `${km.toFixed(1)} km`;
}

/**
 * Format speed in km/h
 */
function formatSpeed(kmh) {
  if (!kmh || kmh < 0) return '0 km/h';
  return `${kmh.toFixed(1)} km/h`;
}

export default function TripDetailsPage() {
  const router = useRouter();
  const params = useParams();
  const tripId = params.id;
  
  // State management
  const [trip, setTrip] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // Fetch trip details
  useEffect(() => {
    const fetchTripDetails = async () => {
      try {
        setLoading(true);
        setError(null);
        
        const response = await tripService.getTripById(tripId);
        setTrip(response);
      } catch (err) {
        setError(err.message || 'Failed to load trip details');
      } finally {
        setLoading(false);
      }
    };

    if (tripId) {
      fetchTripDetails();
    }
  }, [tripId]);

  // Handle back navigation
  const handleBack = () => {
    router.push('/dashboard/trips');
  };

  // Loading state
  if (loading) {
    return (
      <div className="flex justify-center py-12">
        <LoadingSpinner size="lg" text="Loading trip details..." />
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
          Back to Trips
        </Button>
        <ErrorAlert message={error} />
      </div>
    );
  }

  // No trip found
  if (!trip) {
    return (
      <div className="space-y-6">
        <Button
          variant="ghost"
          onClick={handleBack}
          className="flex items-center gap-2"
        >
          <ArrowLeft className="h-4 w-4" />
          Back to Trips
        </Button>
        <ErrorAlert message="Trip not found" />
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
        Back to Trips
      </Button>

      {/* Page header */}
      <div className="flex items-center gap-3">
        <div className="bg-primary/10 rounded-full p-3">
          <MapPin className="h-6 w-6 text-primary" />
        </div>
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Trip #{trip.id}</h1>
          <p className="text-muted-foreground">Trip Details</p>
        </div>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Vehicle Information */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Car className="h-5 w-5" />
              Vehicle
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div>
              <p className="text-sm text-muted-foreground">Vehicle Name</p>
              <p className="font-medium">{trip.vehicle_name}</p>
            </div>
          </CardContent>
        </Card>

        {/* Driver Information */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <User className="h-5 w-5" />
              Driver
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div>
              <p className="text-sm text-muted-foreground">Driver Name</p>
              <p className="font-medium">{trip.driver_name}</p>
            </div>
          </CardContent>
        </Card>

        {/* Time Information */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Clock className="h-5 w-5" />
              Time Information
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div>
              <p className="text-sm text-muted-foreground">Start Time</p>
              <p className="font-medium">{formatTimestamp(trip.start_time)}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">End Time</p>
              <p className="font-medium">{formatTimestamp(trip.end_time)}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Duration</p>
              <p className="font-medium">{formatDuration(trip.duration_minutes)}</p>
            </div>
          </CardContent>
        </Card>

        {/* Distance and Speed Metrics */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Gauge className="h-5 w-5" />
              Performance Metrics
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div>
              <p className="text-sm text-muted-foreground">Distance</p>
              <p className="font-medium">{formatDistance(trip.distance_km)}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Max Speed</p>
              <p className="font-medium">{formatSpeed(trip.max_speed_kmh)}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Average Speed</p>
              <p className="font-medium">{formatSpeed(trip.avg_speed_kmh)}</p>
            </div>
          </CardContent>
        </Card>

        {/* Idle Time */}
        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Timer className="h-5 w-5" />
              Idle Time
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div>
              <p className="text-sm text-muted-foreground">Total Idle Time</p>
              <p className="font-medium">{formatDuration(trip.idle_time_minutes)}</p>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Route Map Section */}
      {trip.route && trip.route.length > 0 && trip.start_location && trip.end_location ? (
        <Card>
          <CardHeader>
            <CardTitle>Trip Route</CardTitle>
          </CardHeader>
          <CardContent>
            <RouteMap
              route={trip.route}
              startLocation={trip.start_location}
              endLocation={trip.end_location}
              className="h-96 w-full rounded-lg"
            />
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardHeader>
            <CardTitle>Trip Route</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-muted-foreground italic">No route data available for this trip</p>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
