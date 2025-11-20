'use client';

/**
 * Vehicle List Page
 * Displays paginated list of vehicles
 * Requirements: 1.1, 1.2, 1.3, 1.5
 */

import { useState, useEffect } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import VehicleTable from '@/components/vehicles/vehicle-table';
import Pagination from '@/components/common/pagination';
import { LoadingSpinner } from '@/components/common/loading-spinner';
import { ErrorAlert } from '@/components/common/error-alert';
import { vehicleService } from '@/lib/vehicle-service';

export default function VehiclesPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  
  // Get page from URL query parameters, default to 1
  const currentPage = parseInt(searchParams.get('page') || '1', 10);
  
  // State management
  const [vehicles, setVehicles] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // Fetch vehicles when page changes
  useEffect(() => {
    const fetchVehicles = async () => {
      try {
        setLoading(true);
        setError(null);
        
        const response = await vehicleService.getVehicles(currentPage, 20);
        
        setVehicles(response.vehicles || []);
        setPagination(response.pagination);
      } catch (err) {
        setError(err.message || 'Failed to load vehicles');
      } finally {
        setLoading(false);
      }
    };

    fetchVehicles();
  }, [currentPage]);

  // Handle page change
  const handlePageChange = (newPage) => {
    router.push(`/dashboard/vehicles?page=${newPage}`);
  };

  // Handle vehicle row click - navigate to details
  const handleVehicleClick = (vehicleId) => {
    router.push(`/dashboard/vehicles/${vehicleId}`);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:justify-between sm:items-center gap-4">
        <h2 className="text-3xl font-bold text-gray-900">Vehicles</h2>
      </div>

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
          <LoadingSpinner size="lg" text="Loading vehicles..." />
        </div>
      )}

      {/* Vehicle table */}
      {!loading && !error && (
        <>
          <VehicleTable 
            vehicles={vehicles} 
            onVehicleClick={handleVehicleClick}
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
