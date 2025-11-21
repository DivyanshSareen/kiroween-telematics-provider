'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/contexts/auth-context';
import TripSelector from '@/components/simulator/trip-selector';
import dynamic from 'next/dynamic';
import { Button } from '@/components/ui/button';
import { ErrorAlert } from '@/components/common/error-alert';
import { SuccessAlert } from '@/components/common/success-alert';
import { LoadingSpinner } from '@/components/common/loading-spinner';
import { prepareTripForSimulation } from '@/lib/trip-service';
import { sendGPSData } from '@/lib/telematics-service';
import * as tokenManager from '@/lib/token-manager';

// Dynamically import SimulationMap to avoid SSR issues with Leaflet
const SimulationMap = dynamic(
  () => import('@/components/simulator/simulation-map'),
  { 
    ssr: false,
    loading: () => (
      <div className="w-full h-[500px] rounded-lg bg-muted flex items-center justify-center">
        <p className="text-muted-foreground">Loading map...</p>
      </div>
    )
  }
);

export default function SimulatorPage() {
  const router = useRouter();
  const { isAuthenticated, isLoading, user, logout } = useAuth();
  const [selectedTrip, setSelectedTrip] = useState(null);
  const [isSimulating, setIsSimulating] = useState(false);
  const [isTransmitting, setIsTransmitting] = useState(false);
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(null);
  const [preparedTrip, setPreparedTrip] = useState(null);

  // Redirect to login if not authenticated
  useEffect(() => {
    if (!isLoading && !isAuthenticated) {
      router.push('/login');
    }
  }, [isAuthenticated, isLoading, router]);

  // Show loading state while checking authentication
  if (isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="text-center">
          <p className="text-muted-foreground">Loading...</p>
        </div>
      </div>
    );
  }

  // Don't render if not authenticated (will redirect)
  if (!isAuthenticated) {
    return null;
  }

  const handleTripSelect = (trip) => {
    // Unmount the map first by clearing the selected trip
    setSelectedTrip(null);
    setIsSimulating(false);
    setError(null);
    setSuccess(null);
    setPreparedTrip(null);
    
    // Then mount the new map after a brief delay
    setTimeout(() => {
      setSelectedTrip(trip);
    }, 50);
  };

  const handleStartSimulation = async () => {
    if (!selectedTrip) {
      return;
    }

    // Clear previous messages
    setError(null);
    setSuccess(null);
    setIsTransmitting(true);

    try {
      // Prepare trip data with timestamp adjustment
      const prepared = prepareTripForSimulation(selectedTrip.id);
      
      if (!prepared) {
        throw new Error('Failed to prepare trip data');
      }

      setPreparedTrip(prepared);

      // Get access token
      const accessToken = tokenManager.getAccessToken();
      
      if (!accessToken) {
        throw new Error('No access token available. Please log in again.');
      }

      // Send GPS data to telematics service
      await sendGPSData(prepared.gpsPoints, accessToken);

      // Show success message
      setSuccess('GPS data transmitted successfully! Watch the route animation.');
      
      // Start map animation
      setIsSimulating(true);
    } catch (err) {
      console.error('Simulation error:', err);
      setError(err.message || 'Failed to transmit GPS data. Please try again.');
    } finally {
      setIsTransmitting(false);
    }
  };

  const handleSimulationComplete = () => {
    setIsSimulating(false);
  };

  const handleLogout = () => {
    logout();
    router.push('/login');
  };

  const handleRetry = () => {
    handleStartSimulation();
  };

  const handleCloseError = () => {
    setError(null);
  };

  const handleCloseSuccess = () => {
    setSuccess(null);
  };

  return (
    <div className="min-h-screen bg-background">
      {/* Header */}
      <header className="border-b">
        <div className="container mx-auto px-4 py-4 flex justify-between items-center">
          <div>
            <h1 className="text-2xl font-bold">Trip Simulator</h1>
            <p className="text-sm text-muted-foreground">
              Welcome, {user?.username || 'Driver'}!
            </p>
          </div>
          <Button variant="outline" onClick={handleLogout}>
            Logout
          </Button>
        </div>
      </header>

      {/* Main Content */}
      <main className="container mx-auto px-4 py-8">
        {/* Error Alert */}
        {error && (
          <div className="mb-6">
            <ErrorAlert 
              message={error} 
              title="Simulation Error"
              onClose={handleCloseError}
            />
            <div className="mt-4">
              <Button onClick={handleRetry} variant="outline">
                Retry Simulation
              </Button>
            </div>
          </div>
        )}

        {/* Success Alert */}
        {success && (
          <div className="mb-6">
            <SuccessAlert 
              message={success}
              title="Success"
              onClose={handleCloseSuccess}
            />
          </div>
        )}

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
          {/* Left Column - Trip Selection */}
          <div>
            <TripSelector
              onTripSelect={handleTripSelect}
              selectedTrip={selectedTrip}
            />
            
            {selectedTrip && (
              <div className="mt-6">
                <Button
                  onClick={handleStartSimulation}
                  disabled={isTransmitting || isSimulating}
                  className="w-full"
                  size="lg"
                >
                  {isTransmitting ? (
                    <LoadingSpinner size="sm" text="Transmitting..." />
                  ) : isSimulating ? (
                    'Simulating...'
                  ) : (
                    'Start Simulation'
                  )}
                </Button>
              </div>
            )}
          </div>

          {/* Right Column - Map Visualization */}
          <div>
            <h2 className="text-2xl font-bold mb-4">Route Visualization</h2>
            {selectedTrip ? (
              <SimulationMap
                key={selectedTrip.id}
                gpsPoints={preparedTrip?.gpsPoints || selectedTrip.gpsPoints || []}
                isSimulating={isSimulating}
                onSimulationComplete={handleSimulationComplete}
              />
            ) : (
              <div className="w-full h-[500px] rounded-lg bg-muted flex items-center justify-center">
                <p className="text-muted-foreground">Select a trip to view the route</p>
              </div>
            )}
          </div>
        </div>
      </main>
    </div>
  );
}
