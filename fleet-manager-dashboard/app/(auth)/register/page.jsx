'use client';

/**
 * Registration Page
 * Allows new fleet managers to create an account and view driver list
 * Requirements: 9.1, 9.2, 9.4, 9.5
 */

import { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { RegisterForm } from '@/components/auth/register-form';
import DriverList from '@/components/drivers/driver-list';
import CreateDriverDialog from '@/components/drivers/create-driver-dialog';
import { driverService } from '@/lib/driver-service';
import { LoadingSpinner, ErrorAlert } from '@/components/common';

export default function RegisterPage() {
  const [drivers, setDrivers] = useState([]);
  const [isLoadingDrivers, setIsLoadingDrivers] = useState(true);
  const [driverError, setDriverError] = useState('');

  /**
   * Fetch drivers from the API
   */
  const fetchDrivers = async () => {
    setIsLoadingDrivers(true);
    setDriverError('');
    
    try {
      const response = await driverService.getDrivers(1, 100); // Get first 100 drivers
      setDrivers(response.drivers || []);
    } catch (error) {
      // Only show error if user is authenticated (has token)
      // If not authenticated, silently fail as they're just registering
      if (error.message && !error.message.includes('401')) {
        setDriverError(error.message || 'Failed to load drivers');
      }
    } finally {
      setIsLoadingDrivers(false);
    }
  };

  /**
   * Load drivers on component mount
   */
  useEffect(() => {
    fetchDrivers();
  }, []);

  /**
   * Handle successful driver creation
   * Refresh the driver list
   */
  const handleDriverCreated = () => {
    fetchDrivers();
  };

  return (
    <div className="min-h-screen p-4 bg-gray-50">
      <div className="max-w-6xl mx-auto space-y-8 py-8">
        {/* Registration Form Section */}
        <div className="flex justify-center">
          <div className="w-full max-w-md">
            <Card className="shadow-lg">
              <CardHeader className="text-center space-y-2 pb-6">
                <CardTitle className="text-3xl font-bold">Create Account</CardTitle>
                <CardDescription className="text-base">
                  Register as a fleet manager to get started
                </CardDescription>
              </CardHeader>
              <CardContent className="px-6 pb-6">
                <RegisterForm />
              </CardContent>
            </Card>
          </div>
        </div>

        {/* Driver List Section */}
        <div className="w-full">
          <Card className="shadow-lg">
            <CardHeader className="pb-4">
              <div className="flex items-center justify-between">
                <div>
                  <CardTitle className="text-2xl font-bold">Existing Drivers</CardTitle>
                  <CardDescription>
                    View all drivers in your fleet
                  </CardDescription>
                </div>
                <CreateDriverDialog onDriverCreated={handleDriverCreated} />
              </div>
            </CardHeader>
            <CardContent className="px-6 pb-6">
              {driverError && (
                <div className="mb-4">
                  <ErrorAlert 
                    message={driverError}
                    onClose={() => setDriverError('')}
                  />
                </div>
              )}
              
              {isLoadingDrivers ? (
                <div className="flex justify-center py-12">
                  <LoadingSpinner />
                </div>
              ) : (
                <DriverList drivers={drivers} />
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
