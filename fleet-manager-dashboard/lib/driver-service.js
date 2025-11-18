/**
 * Driver Service
 * Handles driver management API calls
 */

import { post } from './api';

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
