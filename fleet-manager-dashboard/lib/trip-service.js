/**
 * Trip Service
 * Handles trip management API calls
 */

import { get } from './api';

/**
 * Trigger manual trip insights processing
 * @returns {Promise<Object>} Processing result
 * @throws {Error} If request fails
 */
export async function triggerInsightsProcessing() {
  try {
    const response = await fetch('https://insight-generator-service.onrender.com/api/v1/trips/process', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
    });
    
    if (!response.ok) {
      throw new Error(`Failed to trigger insights processing: ${response.statusText}`);
    }
    
    return await response.json();
  } catch (error) {
    throw new Error(error.message || 'Failed to trigger insights processing');
  }
}

/**
 * Get paginated list of trips
 * @param {number} page - Page number (default: 1)
 * @param {number} pageSize - Items per page (default: 20)
 * @param {number} fleetId - Fleet ID (optional, uses default from context)
 * @returns {Promise<{trips: Array, pagination: Object}>} Trips list with pagination metadata
 * @throws {ApiError} If request fails
 */
export async function getTrips(page = 1, pageSize = 20, fleetId = null) {
  try {
    // Build query parameters
    const params = new URLSearchParams({
      page: page.toString(),
      page_size: pageSize.toString(),
    });
    
    if (fleetId) {
      params.append('fleet_id', fleetId.toString());
    }
    
    // Make request to Fleet Dashboard API
    const endpoint = `/api/trips?${params.toString()}`;
    const response = await get(endpoint);
    
    return {
      trips: response.trips || [],
      pagination: response.pagination || {
        page,
        page_size: pageSize,
        total_items: 0,
        total_pages: 0,
      },
    };
  } catch (error) {
    throw error;
  }
}

/**
 * Get trip details by ID
 * @param {number} tripId - Trip ID
 * @returns {Promise<Object>} Trip details with route information
 * @throws {ApiError} If request fails
 */
export async function getTripById(tripId) {
  try {
    // Make request to Fleet Dashboard API
    const endpoint = `/api/trips/${tripId}`;
    const response = await get(endpoint);
    
    return response;
  } catch (error) {
    throw error;
  }
}

export const tripService = {
  getTrips,
  getTripById,
  triggerInsightsProcessing,
};
