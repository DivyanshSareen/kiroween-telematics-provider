'use client';

/**
 * Trip List Page
 * Displays paginated list of trips
 * Requirements: 5.1, 5.2, 5.3, 5.4, 5.5
 */

import { useState, useEffect } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import TripTable from '@/components/trips/trip-table';
import Pagination from '@/components/common/pagination';
import { LoadingSpinner } from '@/components/common/loading-spinner';
import { ErrorAlert } from '@/components/common/error-alert';
import { SuccessAlert } from '@/components/common/success-alert';
import { Button } from '@/components/ui/button';
import { tripService } from '@/lib/trip-service';

export default function TripsPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  
  // Get page from URL query parameters, default to 1
  const currentPage = parseInt(searchParams.get('page') || '1', 10);
  
  // State management
  const [trips, setTrips] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [processing, setProcessing] = useState(false);
  const [success, setSuccess] = useState(null);

  // Fetch trips when page changes
  useEffect(() => {
    const fetchTrips = async () => {
      try {
        setLoading(true);
        setError(null);
        
        const response = await tripService.getTrips(currentPage, 20);
        
        setTrips(response.trips || []);
        setPagination(response.pagination);
      } catch (err) {
        setError(err.message || 'Failed to load trips');
      } finally {
        setLoading(false);
      }
    };

    fetchTrips();
  }, [currentPage]);

  // Handle page change
  const handlePageChange = (newPage) => {
    router.push(`/dashboard/trips?page=${newPage}`);
  };

  // Handle trip row click - navigate to details
  const handleTripClick = (tripId) => {
    router.push(`/dashboard/trips/${tripId}`);
  };

  // Handle manual insights processing trigger
  const handleTriggerInsights = async () => {
    try {
      setProcessing(true);
      setError(null);
      setSuccess(null);
      
      await tripService.triggerInsightsProcessing();
      
      setSuccess('Trip insights processing triggered successfully');
    } catch (err) {
      setError(err.message || 'Failed to trigger insights processing');
    } finally {
      setProcessing(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:justify-between sm:items-center gap-4">
        <h2 className="text-3xl font-bold text-gray-900">Trips</h2>
        <Button 
          onClick={handleTriggerInsights}
          disabled={processing}
          variant="default"
        >
          {processing ? 'Processing...' : 'Trigger Insights'}
        </Button>
      </div>

      {/* Success state */}
      {success && (
        <SuccessAlert 
          message={success} 
          onClose={() => setSuccess(null)}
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
          <LoadingSpinner size="lg" text="Loading trips..." />
        </div>
      )}

      {/* Trip table */}
      {!loading && !error && (
        <>
          <TripTable 
            trips={trips} 
            onTripClick={handleTripClick}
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
