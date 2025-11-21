/**
 * Trip Service Module
 * Provides functions for managing and preparing trip data
 */

import { getAllTrips as getTripsData, getTripById as getTripDataById } from './trip-data.js';
import { adjustTimestampsToDate, getDateDaysAgo } from './timestamp-utils.js';

/**
 * Get all available trips
 * @returns {Array} Array of all trip objects
 */
export function getAllTrips() {
  return getTripsData();
}

/**
 * Get a specific trip by ID
 * @param {number} tripId - The ID of the trip to retrieve
 * @returns {object|null} Trip object or null if not found
 */
export function getTripById(tripId) {
  return getTripDataById(tripId);
}

/**
 * Prepare a trip for simulation by adjusting timestamps to the assigned date
 * @param {number} tripId - The ID of the trip to prepare
 * @returns {object|null} Trip object with adjusted timestamps or null if not found
 */
export function prepareTripForSimulation(tripId) {
  const trip = getTripDataById(tripId);
  
  if (!trip) {
    return null;
  }

  // Calculate the target date based on daysAgo
  const targetDate = getDateDaysAgo(trip.daysAgo);
  
  // Adjust timestamps for all GPS points
  const adjustedGpsPoints = adjustTimestampsToDate(trip.gpsPoints, targetDate);
  
  // Return trip with adjusted GPS points
  return {
    ...trip,
    gpsPoints: adjustedGpsPoints,
    assignedDate: targetDate.toISOString()
  };
}

/**
 * Get trip preview information for display
 * @param {number} tripId - The ID of the trip
 * @returns {object|null} Trip preview information or null if not found
 */
export function getTripPreview(tripId) {
  const trip = getTripDataById(tripId);
  
  if (!trip) {
    return null;
  }

  const assignedDate = getDateDaysAgo(trip.daysAgo);
  
  return {
    id: trip.id,
    name: trip.name,
    description: trip.description,
    startLocation: trip.startLocation,
    endLocation: trip.endLocation,
    gpsPointCount: trip.gpsPoints.length,
    assignedDate: assignedDate.toISOString(),
    daysAgo: trip.daysAgo
  };
}
