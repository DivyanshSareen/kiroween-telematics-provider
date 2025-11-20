/**
 * Driver Service
 * Handles driver management API calls
 */

import { post, get } from './api';

/**
 * Create a new driver account
 * @param {object} data - Driver data
 * @param {string} data.username - Driver username
 * @param {string} data.full_name - Driver's full name
 * @param {string} data.phone_number - Driver's phone number
 * @returns {Promise<object>} Driver creation response with temporary password and vehicle assignment
 * @throws {ApiError} If driver creation fails
 */
export async function createDriver(data) {
  const { username, full_name, phone_number } = data;
  
  // Validate required fields
  if (!username || !full_name || !phone_number) {
    throw new Error('All fields are required');
  }
  
  try {
    const response = await post('/users/drivers', {
      username,
      full_name,
      phone_number,
    });
    
    // Response structure: 
    // { 
    //   message, 
    //   driver: { id, username, full_name, phone_number, role, fleet_id, vehicle_id },
    //   temporary_password,
    //   vehicle: { id, name, make, model, year, vin },
    //   instructions
    // }
    return response;
  } catch (error) {
    throw error;
  }
}

/**
 * Get paginated list of drivers
 * @param {number} page - Page number (default: 1)
 * @param {number} pageSize - Items per page (default: 20)
 * @param {number} fleetId - Fleet ID (optional, uses default from context)
 * @returns {Promise<{drivers: Array, pagination: Object}>} Drivers list with pagination metadata
 * @throws {ApiError} If request fails
 */
export async function getDrivers(page = 1, pageSize = 20, fleetId = null) {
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
    const endpoint = `/api/drivers?${params.toString()}`;
    const response = await get(endpoint);
    
    return {
      drivers: response.drivers || [],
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
 * Get driver details by ID
 * @param {string} driverId - Driver ID
 * @param {string} startDate - Start date for trip history (ISO 8601, optional)
 * @param {string} endDate - End date for trip history (ISO 8601, optional)
 * @returns {Promise<Object>} Driver details with trip history
 * @throws {ApiError} If request fails
 */
export async function getDriverById(driverId, startDate = null, endDate = null) {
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
    const endpoint = `/api/drivers/${driverId}${queryString ? `?${queryString}` : ''}`;
    const response = await get(endpoint);
    
    return response;
  } catch (error) {
    throw error;
  }
}

export const driverService = {
  createDriver,
  getDrivers,
  getDriverById,
};
