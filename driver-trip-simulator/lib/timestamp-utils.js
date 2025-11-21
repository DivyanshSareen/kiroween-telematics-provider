/**
 * Timestamp Utility Functions
 * Handles timestamp adjustments for GPS points
 */

/**
 * Adjust GPS point timestamps to a target date while preserving time intervals
 * @param {Array} gpsPoints - Array of GPS points with timestamps
 * @param {Date} targetDate - The target date to adjust timestamps to
 * @returns {Array} New array with adjusted timestamps
 */
export function adjustTimestampsToDate(gpsPoints, targetDate) {
  if (!gpsPoints || gpsPoints.length === 0) {
    return [];
  }

  // Parse the first timestamp to get the original time components
  const firstOriginalTimestamp = new Date(gpsPoints[0].timestamp);
  
  // Create the target datetime by combining target date with original time
  const targetDateTime = new Date(targetDate);
  targetDateTime.setHours(
    firstOriginalTimestamp.getHours(),
    firstOriginalTimestamp.getMinutes(),
    firstOriginalTimestamp.getSeconds(),
    firstOriginalTimestamp.getMilliseconds()
  );

  // Calculate the time difference between target and original
  const timeDifference = targetDateTime.getTime() - firstOriginalTimestamp.getTime();

  // Adjust all timestamps by the same difference
  return gpsPoints.map(point => {
    const originalTime = new Date(point.timestamp);
    const adjustedTime = new Date(originalTime.getTime() + timeDifference);
    
    return {
      ...point,
      timestamp: adjustedTime.toISOString()
    };
  });
}

/**
 * Calculate the target date based on days ago
 * @param {number} daysAgo - Number of days in the past
 * @returns {Date} Target date
 */
export function getDateDaysAgo(daysAgo) {
  const date = new Date();
  date.setDate(date.getDate() - daysAgo);
  return date;
}

/**
 * Get time interval between two timestamps in milliseconds
 * @param {string} timestamp1 - First ISO timestamp
 * @param {string} timestamp2 - Second ISO timestamp
 * @returns {number} Time difference in milliseconds
 */
export function getTimeInterval(timestamp1, timestamp2) {
  const time1 = new Date(timestamp1);
  const time2 = new Date(timestamp2);
  return Math.abs(time2.getTime() - time1.getTime());
}
