'use client';

/**
 * Driver GPS Tracking Page
 * Displays GPS tracking data for a driver over a selected date range
 * Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 10.4
 */

import { useState, useEffect } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { ArrowLeft, Navigation, MapPin } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import DateRangeSelector from '@/components/common/date-range-selector';
import TrackingMap from '@/components/maps/tracking-map';
import { LoadingSpinner } from '@/components/common/loading-spinner';
import { ErrorAlert } from '@/components/common/error-alert';
import { gpsService } from '@/lib/gps-service';
import { driverService } from '@/lib/driver-service';

export default function DriverGPSTrackingPage() {
  const router = useRouter();
  const params = useParams();
  const driverId = params.id;
  
  // State management
  const [driver, setDriver] = useState(null);
  const [trackingData, setTrackingData] = useState(null);
  const [loading, setLoading] = useState(false);
  const [initialLoading, setInitialLoading] = useState(true);
  const [error, setError] = useState(null);
  const [dateRangeError, setDateRangeError] = useState(null);

  // Fetch driver details on mount
  useEffect(() => {
    const fetchDriverDetails = async () => {
      try {
        setInitialLoading(true);
        setError(null);
        
        const response = await driverService.getDriverById(driverId);
        setDriver(response);
      } catch (err) {
        setError(err.message || 'Failed to load driver details');
      } finally {
        setInitialLoading(false);
      }
    };

    if (driverId) {
      fetchDriverDetails();
    }
  }, [driverId]);

  // Auto-load last 5 days of GPS data on mount
  useEffect(() => {
    const loadInitialData = async () => {
      // Wait for driver to be loaded first
      if (!driver) return;
      
      // Calculate last 5 days (4 days ago to today, including today)
      const today = new Date();
      const fourDaysAgo = new Date(today);
      fourDaysAgo.setDate(fourDaysAgo.getDate() - 4);
      
      // Set to start of day for 4 days ago
      fourDaysAgo.setHours(0, 0, 0, 0);
      // Set to end of day for today
      today.setHours(23, 59, 59, 999);
      
      const startDate = fourDaysAgo.toISOString();
      const endDate = today.toISOString();
      
      // Load the data
      await handleDateRangeChange(startDate, endDate);
    };
    
    loadInitialData();
  }, [driver]); // Run when driver is loaded

  // Handle date range change and fetch GPS tracking data
  const handleDateRangeChange = async (startDate, endDate) => {
    try {
      setLoading(true);
      setError(null);
      setDateRangeError(null);
      setTrackingData(null);
      
      // Fetch GPS tracking data
      const response = await gpsService.getDriverTracking(driverId, startDate, endDate);
      setTrackingData(response);
    } catch (err) {
      // Check if it's a date range validation error
      if (err.message && err.message.includes('Date range')) {
        setDateRangeError(err.message);
      } else {
        setError(err.message || 'Failed to load GPS tracking data');
      }
    } finally {
      setLoading(false);
    }
  };

  // Handle back navigation
  const handleBack = () => {
    router.push(`/dashboard/drivers/${driverId}`);
  };

  // Initial loading state
  if (initialLoading) {
    return (
      <div className="flex justify-center py-12">
        <LoadingSpinner size="lg" text="Loading driver information..." />
      </div>
    );
  }

  // Error state for driver loading
  if (error && !driver) {
    return (
      <div className="space-y-6">
        <Button
          variant="ghost"
          onClick={handleBack}
          className="flex items-center gap-2"
        >
          <ArrowLeft className="h-4 w-4" />
          Back to Driver Details
        </Button>
        <ErrorAlert message={error} />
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
        Back to Driver Details
      </Button>

      {/* Page header */}
      <div className="flex items-center gap-3">
        <div className="bg-primary/10 rounded-full p-3">
          <Navigation className="h-6 w-6 text-primary" />
        </div>
        <div>
          <h1 className="text-3xl font-bold text-gray-900">GPS Tracking</h1>
          <p className="text-muted-foreground">
            {driver ? driver.name : 'Driver'} - Location History
          </p>
        </div>
      </div>

      {/* Date Range Selector */}
      <DateRangeSelector
        onDateRangeChange={handleDateRangeChange}
        maxDays={5}
      />

      {/* Date range validation error */}
      {dateRangeError && (
        <ErrorAlert message={dateRangeError} />
      )}

      {/* Loading state for GPS data */}
      {loading && (
        <div className="flex justify-center py-12">
          <LoadingSpinner size="lg" text="Loading GPS tracking data..." />
        </div>
      )}

      {/* Error state for GPS data */}
      {error && driver && (
        <ErrorAlert message={error} />
      )}

      {/* GPS Tracking Map */}
      {!loading && trackingData && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <MapPin className="h-5 w-5" />
              GPS Tracking Map
            </CardTitle>
          </CardHeader>
          <CardContent>
            {trackingData.gps_points && trackingData.gps_points.length > 0 ? (
              <div className="space-y-4">
                <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 text-sm">
                  <div>
                    <p className="text-muted-foreground">Driver</p>
                    <p className="font-medium">{trackingData.driver_name}</p>
                  </div>
                  <div>
                    <p className="text-muted-foreground">Vehicle</p>
                    <p className="font-medium">
                      {trackingData.vehicle_name || 'No vehicle assigned'}
                    </p>
                  </div>
                  <div>
                    <p className="text-muted-foreground">GPS Points</p>
                    <p className="font-medium">{trackingData.gps_points.length}</p>
                  </div>
                </div>
                
                <TrackingMap
                  gpsPoints={trackingData.gps_points}
                  className="h-[600px] w-full rounded-lg"
                />
              </div>
            ) : (
              <div className="flex items-center justify-center h-96 bg-gray-50 rounded-lg">
                <div className="text-center">
                  <MapPin className="h-12 w-12 text-gray-400 mx-auto mb-3" />
                  <p className="text-gray-600 font-medium">No GPS tracking data available</p>
                  <p className="text-sm text-gray-500 mt-1">
                    No GPS pings were recorded for the selected date range
                  </p>
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      )}

      {/* Initial state - loading initial data */}
      {!loading && !trackingData && !error && !dateRangeError && (
        <Card>
          <CardContent className="py-12">
            <div className="text-center">
              <Navigation className="h-12 w-12 text-gray-400 mx-auto mb-3" />
              <p className="text-gray-600 font-medium">Loading GPS tracking data...</p>
              <p className="text-sm text-gray-500 mt-1">
                Fetching last 5 days of GPS data
              </p>
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
