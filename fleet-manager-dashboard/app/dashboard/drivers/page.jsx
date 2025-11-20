'use client';

/**
 * Driver List Page
 * Displays paginated list of drivers
 * Requirements: 3.1, 3.2, 3.3, 3.5
 */

import { useState, useEffect } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import DriverTable from '@/components/drivers/driver-table';
import CreateDriverDialog from '@/components/drivers/create-driver-dialog';
import Pagination from '@/components/common/pagination';
import { LoadingSpinner } from '@/components/common/loading-spinner';
import { ErrorAlert } from '@/components/common/error-alert';
import { SuccessAlert } from '@/components/common/success-alert';
import { driverService } from '@/lib/driver-service';

export default function DriversPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  
  // Get page from URL query parameters, default to 1
  const currentPage = parseInt(searchParams.get('page') || '1', 10);
  
  // State management
  const [drivers, setDrivers] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [successMessage, setSuccessMessage] = useState(null);

  // Fetch drivers when page changes
  useEffect(() => {
    const fetchDrivers = async () => {
      try {
        setLoading(true);
        setError(null);
        
        const response = await driverService.getDrivers(currentPage, 20);
        
        setDrivers(response.drivers || []);
        setPagination(response.pagination);
      } catch (err) {
        setError(err.message || 'Failed to load drivers');
      } finally {
        setLoading(false);
      }
    };

    fetchDrivers();
  }, [currentPage]);

  // Handle page change
  const handlePageChange = (newPage) => {
    router.push(`/dashboard/drivers?page=${newPage}`);
  };

  // Handle driver row click - navigate to details
  const handleDriverClick = (driverId) => {
    router.push(`/dashboard/drivers/${driverId}`);
  };

  // Handle driver creation success
  const handleDriverCreated = (newDriver) => {
    setSuccessMessage(`Driver "${newDriver.full_name}" created successfully!`);
    
    // Refresh the driver list
    const fetchDrivers = async () => {
      try {
        const response = await driverService.getDrivers(currentPage, 20);
        setDrivers(response.drivers || []);
        setPagination(response.pagination);
      } catch (err) {
        console.error('Failed to refresh driver list:', err);
      }
    };
    
    fetchDrivers();
    
    // Clear success message after 5 seconds
    setTimeout(() => setSuccessMessage(null), 5000);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:justify-between sm:items-center gap-4">
        <h2 className="text-3xl font-bold text-gray-900">Drivers</h2>
        <CreateDriverDialog onDriverCreated={handleDriverCreated} />
      </div>

      {/* Success message */}
      {successMessage && (
        <SuccessAlert 
          message={successMessage} 
          onClose={() => setSuccessMessage(null)}
        />
      )}

      {/* Error state */}
      {error && (
        <ErrorAlert 
          message={error} 
          onClose={() => setError(null)}
        />
      )}

      {/* Loading state */}
      {loading && (
        <div className="flex justify-center py-12">
          <LoadingSpinner size="lg" text="Loading drivers..." />
        </div>
      )}

      {/* Driver table */}
      {!loading && !error && (
        <>
          <DriverTable 
            drivers={drivers} 
            onDriverClick={handleDriverClick}
          />
          
          {/* Pagination */}
          {pagination && (
            <Pagination
              currentPage={pagination.page}
              totalPages={pagination.total_pages}
              onPageChange={handlePageChange}
            />
          )}
        </>
      )}
    </div>
  );
}
