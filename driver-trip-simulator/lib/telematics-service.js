/**
 * Telematics Service
 * Handles GPS data transmission to the Vehicle Telematics API
 */

const TELEMATICS_API_URL = process.env.NEXT_PUBLIC_TELEMATICS_API_URL || 'https://vehicle-telematics-api.onrender.com/api';

/**
 * Send GPS data to the Vehicle Telematics API
 * @param {Array} gpsPoints - Array of GPS points with latitude, longitude, and timestamp
 * @param {string} accessToken - JWT access token for authorization
 * @returns {Promise<object>} API response
 * @throws {Error} If transmission fails
 */
export async function sendGPSData(gpsPoints, accessToken) {
  if (!accessToken) {
    throw new Error('Access token is required for GPS data transmission');
  }

  if (!gpsPoints || !Array.isArray(gpsPoints) || gpsPoints.length === 0) {
    throw new Error('GPS points array is required and must not be empty');
  }

  try {
    const response = await fetch(`${TELEMATICS_API_URL}/gps`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${accessToken}`,
      },
      body: JSON.stringify({ gps_points: gpsPoints }),
    });

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}));
      const errorMessage = errorData.error || errorData.message || `GPS data transmission failed with status ${response.status}`;
      throw new Error(errorMessage);
    }

    const data = await response.json();
    return data;
  } catch (error) {
    if (error instanceof TypeError && error.message.includes('fetch')) {
      throw new Error('Network error: Unable to connect to telematics service');
    }
    throw error;
  }
}
