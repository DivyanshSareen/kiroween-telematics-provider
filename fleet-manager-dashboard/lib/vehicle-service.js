/**
 * Vehicle Service
 * Handles vehicle management API calls
 */

import { get } from './api';

// Use Fleet Dashboard API base URL
const DASHBOARD_API_BASE_URL = process.env.NEXT_PUBLIC_DASHBOARD_API_BASE_URL || 'http://localhost:8080';

/**
 * Get paginated list of vehicles
 * @param {number} page - Page number (default: 1)
 * @param {number} pageSize - Items per page (default: 20)
 * @param {number} fleetId - Fleet ID (optional, uses default from context)
 * @returns {Promise<{vehicles: Array, pagination: Object}>} Vehicles list with pagination metadata
 * @throws {ApiError} If request fails
 */
export async function getVehicles(page = 1, pageSize = 20, fleetId = null) {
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
    const endpoint = `/api/vehicles?${params.toString()}`;
    const response = await get(endpoint);
    
    return {
      vehicles: response.vehicles || [],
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
 * Get vehicle details by ID
 * @param {number} vehicleId - Vehicle ID
 * @param {string} startDate - Start date for trip history (ISO 8601, optional)
 * @param {string} endDate - End date for trip history (ISO 8601, optional)
 * @returns {Promise<Object>} Vehicle details with trip history
 * @throws {ApiError} If request fails
 */
export async function getVehicleById(vehicleId, startDate = null, endDate = null) {
  try {
    // Build query parameters
    const params = new URLSearchParams();
    
    if (startDate) {
      params.append('start_date', startDate);
    }
    
    if (endDate) {
      params.append('end_date', endDate);
    }
    
    // Make request to Fleet Dashboard API
    const queryString = params.toString();
    const endpoint = `/api/vehicles/${vehicleId}${queryString ? `?${queryString}` : ''}`;
    const response = await get(endpoint);
    
    return response;
  } catch (error) {
    throw error;
  }
}

export const vehicleService = {
  getVehicles,
  getVehicleById,
};
