/**
 * GPS Service
 * Handles GPS tracking API calls
 */

import { get } from './api';

/**
 * Validate date range does not exceed maximum days
 * @param {string} startDate - Start date (ISO 8601)
 * @param {string} endDate - End date (ISO 8601)
 * @param {number} maxDays - Maximum allowed days (default: 5)
 * @throws {Error} If date range exceeds maximum days
 */
function validateDateRange(startDate, endDate, maxDays = 5) {
  const start = new Date(startDate);
  const end = new Date(endDate);
  
  // Check if dates are valid
  if (isNaN(start.getTime()) || isNaN(end.getTime())) {
    throw new Error('Invalid date format. Please use ISO 8601 format.');
  }
  
  // Check if end date is after start date
  if (end < start) {
    throw new Error('End date must be after start date.');
  }
  
  // Calculate difference in days
  const diffInMs = end.getTime() - start.getTime();
  const diffInDays = diffInMs / (1000 * 60 * 60 * 24);
  
  if (diffInDays > maxDays) {
    throw new Error(`Date range cannot exceed ${maxDays} days.`);
  }
}

/**
 * Get GPS tracking data for a driver
 * @param {string} driverId - Driver ID
 * @param {string} startDate - Start date (ISO 8601)
 * @param {string} endDate - End date (ISO 8601)
 * @returns {Promise<Object>} GPS tracking data with points
 * @throws {ApiError} If request fails
 * @throws {Error} If date range validation fails
 */
export async function getDriverTracking(driverId, startDate, endDate) {
  try {
    // Validate date range does not exceed 5 days
    validateDateRange(startDate, endDate, 5);
    
    // Build query parameters
    const params = new URLSearchParams({
      start_date: startDate,
      end_date: endDate,
    });
    
    // Make request to Fleet Dashboard API
    const endpoint = `/api/drivers/${driverId}/gps-tracking?${params.toString()}`;
    const response = await get(endpoint);
    
    return response;
  } catch (error) {
    throw error;
  }
}

export const gpsService = {
  getDriverTracking,
};
