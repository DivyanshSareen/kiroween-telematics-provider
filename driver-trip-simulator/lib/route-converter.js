/**
 * Route Converter Utility
 * Converts route coordinate arrays into trip format with timestamps
 */

/**
 * Generate timestamps for GPS points
 * Creates realistic timestamps with intervals between points
 * @param {Array} coordinates - Array of {latitude, longitude} objects
 * @param {string} startTime - Starting time in HH:MM:SS format (e.g., "08:00:00")
 * @param {number} intervalSeconds - Average seconds between points (default: 90)
 * @returns {Array} Array of GPS points with timestamps
 */
export function generateTimestamps(coordinates, startTime = "08:00:00", intervalSeconds = 90) {
  const baseDate = "2024-01-01";
  const [hours, minutes, seconds] = startTime.split(':').map(Number);
  
  let currentTime = new Date(`${baseDate}T${startTime}Z`);
  
  return coordinates.map((coord, index) => {
    const timestamp = new Date(currentTime).toISOString();
    
    // Add interval for next point (with slight variation for realism)
    if (index < coordinates.length - 1) {
      const variation = Math.floor(Math.random() * 20) - 10; // ±10 seconds variation
      currentTime = new Date(currentTime.getTime() + (intervalSeconds + variation) * 1000);
    }
    
    return {
      latitude: coord.latitude,
      longitude: coord.longitude,
      timestamp: timestamp
    };
  });
}

/**
 * Process route data that may already have timestamps
 * If timestamps exist, use them; otherwise generate them
 * @param {Array} route - Array of coordinate objects
 * @param {string} startTime - Starting time if timestamps need to be generated
 * @param {number} intervalSeconds - Interval if timestamps need to be generated
 * @returns {Array} Array of GPS points with timestamps
 */
export function processRoute(route, startTime = "08:00:00", intervalSeconds = 90) {
  // Check if route already has timestamps
  if (route.length > 0 && route[0].timestamp) {
    // Route already has timestamps, just ensure format is correct
    return route.map(point => ({
      latitude: point.latitude,
      longitude: point.longitude,
      timestamp: point.timestamp
    }));
  }
  
  // Generate timestamps
  return generateTimestamps(route, startTime, intervalSeconds);
}

/**
 * Convert route data to trip format
 * @param {number} id - Trip ID (1-4)
 * @param {string} name - Trip name
 * @param {string} description - Trip description
 * @param {number} daysAgo - Days ago (1-4)
 * @param {string} startLocation - Start location name
 * @param {string} endLocation - End location name
 * @param {Array} route - Array of {latitude, longitude, timestamp?} objects
 * @param {string} startTime - Starting time if timestamps need generation (default: "08:00:00")
 * @param {number} intervalSeconds - Seconds between points if timestamps need generation (default: 90)
 * @returns {object} Trip object in the correct format
 */
export function convertRouteToTrip(
  id,
  name,
  description,
  daysAgo,
  startLocation,
  endLocation,
  route,
  startTime = "08:00:00",
  intervalSeconds = 90
) {
  const gpsPoints = processRoute(route, startTime, intervalSeconds);
  
  return {
    id,
    name,
    description,
    daysAgo,
    startLocation,
    endLocation,
    gpsPoints
  };
}
