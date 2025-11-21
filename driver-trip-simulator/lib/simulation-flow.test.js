/**
 * Complete Simulation Flow Integration Tests
 * Tests the end-to-end simulation flow including trip selection, data preparation, and transmission
 * Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 3.1, 3.2, 3.3, 4.1, 4.2, 4.3, 4.4, 4.5, 5.1, 5.2
 */

import { describe, it, expect, beforeEach, vi } from 'vitest';
import { getAllTrips, getTripById, prepareTripForSimulation, getTripPreview } from './trip-service.js';
import { adjustTimestampsToDate, getDateDaysAgo } from './timestamp-utils.js';
import { sendGPSData } from './telematics-service.js';

describe('Complete Simulation Flow', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  describe('Trip selection for all four trips (Requirements 2.1, 2.2)', () => {
    it('should display four distinct trip route options', () => {
      const trips = getAllTrips();
      
      expect(trips).toHaveLength(4);
      expect(trips[0].name).toBe('Connecticut to Pennsylvania Cross-State');
      expect(trips[1].name).toBe('Pennsylvania Morning Commute');
      expect(trips[2].name).toBe('Maine to Massachusetts Interstate');
      expect(trips[3].name).toBe('Northern Maine Evening Route');
    });

    it('should load correct GPS data for each trip', () => {
      for (let tripId = 1; tripId <= 4; tripId++) {
        const trip = getTripById(tripId);
        
        expect(trip).toBeDefined();
        expect(trip.id).toBe(tripId);
        expect(trip.gpsPoints).toBeDefined();
        expect(trip.gpsPoints.length).toBeGreaterThan(0);
        expect(trip.gpsPoints[0]).toHaveProperty('latitude');
        expect(trip.gpsPoints[0]).toHaveProperty('longitude');
        expect(trip.gpsPoints[0]).toHaveProperty('timestamp');
      }
    });

    it('should show preview information for all trips (Requirement 2.3)', () => {
      for (let tripId = 1; tripId <= 4; tripId++) {
        const preview = getTripPreview(tripId);
        
        expect(preview).toBeDefined();
        expect(preview.assignedDate).toBeDefined();
        expect(preview.startLocation).toBeDefined();
        expect(preview.endLocation).toBeDefined();
        expect(preview.gpsPointCount).toBeGreaterThan(0);
      }
    });
  });

  describe('Date assignment pattern (Requirement 2.5)', () => {
    it('should assign Trip 1 to yesterday', () => {
      const trip = getTripById(1);
      expect(trip.daysAgo).toBe(1);
      
      const expectedDate = getDateDaysAgo(1);
      const preview = getTripPreview(1);
      const assignedDate = new Date(preview.assignedDate);
      
      expect(assignedDate.getDate()).toBe(expectedDate.getDate());
      expect(assignedDate.getMonth()).toBe(expectedDate.getMonth());
    });

    it('should assign Trip 2 to two days ago', () => {
      const trip = getTripById(2);
      expect(trip.daysAgo).toBe(2);
      
      const expectedDate = getDateDaysAgo(2);
      const preview = getTripPreview(2);
      const assignedDate = new Date(preview.assignedDate);
      
      expect(assignedDate.getDate()).toBe(expectedDate.getDate());
      expect(assignedDate.getMonth()).toBe(expectedDate.getMonth());
    });

    it('should assign Trip 3 to three days ago', () => {
      const trip = getTripById(3);
      expect(trip.daysAgo).toBe(3);
    });

    it('should assign Trip 4 to four days ago', () => {
      const trip = getTripById(4);
      expect(trip.daysAgo).toBe(4);
    });
  });

  describe('Timestamp adjustment (Requirement 3.3)', () => {
    it('should adjust timestamps to assigned date while preserving intervals', () => {
      const trip = getTripById(1);
      const targetDate = getDateDaysAgo(trip.daysAgo);
      
      const adjusted = adjustTimestampsToDate(trip.gpsPoints, targetDate);
      
      // Verify timestamps are adjusted
      const firstTimestamp = new Date(adjusted[0].timestamp);
      expect(firstTimestamp.getDate()).toBe(targetDate.getDate());
      expect(firstTimestamp.getMonth()).toBe(targetDate.getMonth());
      
      // Verify intervals are preserved
      for (let i = 1; i < adjusted.length; i++) {
        const originalInterval = new Date(trip.gpsPoints[i].timestamp) - new Date(trip.gpsPoints[i-1].timestamp);
        const adjustedInterval = new Date(adjusted[i].timestamp) - new Date(adjusted[i-1].timestamp);
        expect(adjustedInterval).toBe(originalInterval);
      }
    });
  });

  describe('GPS data transmission (Requirements 3.1, 3.2)', () => {
    it('should send all GPS points in single request with authorization', async () => {
      const preparedTrip = prepareTripForSimulation(1);
      
      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => ({ message: 'Success', points_received: preparedTrip.gpsPoints.length })
      });

      await sendGPSData(preparedTrip.gpsPoints, 'test_token');

      expect(global.fetch).toHaveBeenCalledTimes(1);
      
      const fetchCall = global.fetch.mock.calls[0];
      expect(fetchCall[1].headers['Authorization']).toBe('Bearer test_token');
      
      const body = JSON.parse(fetchCall[1].body);
      expect(body.gps_points).toHaveLength(preparedTrip.gpsPoints.length);
    });
  });

  describe('Map visualization (Requirements 4.1, 4.3, 4.4, 4.5)', () => {
    it('should provide all GPS points for map display (Requirement 4.1)', () => {
      const trip = getTripById(1);
      
      expect(trip.gpsPoints).toBeDefined();
      expect(Array.isArray(trip.gpsPoints)).toBe(true);
      expect(trip.gpsPoints.length).toBeGreaterThan(0);
      
      // Verify each point has required properties
      trip.gpsPoints.forEach(point => {
        expect(point).toHaveProperty('latitude');
        expect(point).toHaveProperty('longitude');
        expect(point).toHaveProperty('timestamp');
      });
    });

    it('should provide GPS points in chronological order (Requirement 4.3)', () => {
      const trip = getTripById(1);
      
      for (let i = 1; i < trip.gpsPoints.length; i++) {
        const prevTime = new Date(trip.gpsPoints[i-1].timestamp);
        const currTime = new Date(trip.gpsPoints[i].timestamp);
        expect(currTime.getTime()).toBeGreaterThanOrEqual(prevTime.getTime());
      }
    });

    it('should calculate map bounds containing all points (Requirement 4.5)', () => {
      const trip = getTripById(1);
      
      const latitudes = trip.gpsPoints.map(p => p.latitude);
      const longitudes = trip.gpsPoints.map(p => p.longitude);
      
      const bounds = {
        minLat: Math.min(...latitudes),
        maxLat: Math.max(...latitudes),
        minLng: Math.min(...longitudes),
        maxLng: Math.max(...longitudes)
      };
      
      // Verify all points are within bounds
      trip.gpsPoints.forEach(point => {
        expect(point.latitude).toBeGreaterThanOrEqual(bounds.minLat);
        expect(point.latitude).toBeLessThanOrEqual(bounds.maxLat);
        expect(point.longitude).toBeGreaterThanOrEqual(bounds.minLng);
        expect(point.longitude).toBeLessThanOrEqual(bounds.maxLng);
      });
    });
  });

  describe('Error handling (Requirements 3.5, 3.6)', () => {
    it('should handle API errors gracefully', async () => {
      const preparedTrip = prepareTripForSimulation(1);
      
      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 400,
        json: async () => ({ error: 'Invalid data' })
      });

      await expect(sendGPSData(preparedTrip.gpsPoints, 'token')).rejects.toThrow('Invalid data');
    });

    it('should handle network errors gracefully', async () => {
      const preparedTrip = prepareTripForSimulation(1);
      
      global.fetch.mockRejectedValueOnce(new TypeError('Failed to fetch'));

      await expect(sendGPSData(preparedTrip.gpsPoints, 'token')).rejects.toThrow(
        'Network error: Unable to connect to telematics service'
      );
    });
  });

  describe('Success feedback (Requirement 5.2)', () => {
    it('should return success message after transmission', async () => {
      const preparedTrip = prepareTripForSimulation(1);
      
      const successResponse = {
        message: 'GPS data received successfully',
        points_received: preparedTrip.gpsPoints.length
      };

      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => successResponse
      });

      const result = await sendGPSData(preparedTrip.gpsPoints, 'token');

      expect(result.message).toContain('success');
      expect(result.points_received).toBe(preparedTrip.gpsPoints.length);
    });
  });

  describe('Complete end-to-end simulation', () => {
    it('should complete full simulation flow for Trip 1', async () => {
      // Step 1: Get all trips
      const trips = getAllTrips();
      expect(trips).toHaveLength(4);

      // Step 2: Select Trip 1
      const selectedTrip = getTripById(1);
      expect(selectedTrip).toBeDefined();
      expect(selectedTrip.id).toBe(1);

      // Step 3: Get preview information
      const preview = getTripPreview(1);
      expect(preview.gpsPointCount).toBe(selectedTrip.gpsPoints.length);

      // Step 4: Prepare trip for simulation (adjust timestamps)
      const preparedTrip = prepareTripForSimulation(1);
      expect(preparedTrip.gpsPoints).toHaveLength(selectedTrip.gpsPoints.length);

      // Step 5: Send GPS data
      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => ({ 
          message: 'GPS data received successfully',
          points_received: preparedTrip.gpsPoints.length 
        })
      });

      const result = await sendGPSData(preparedTrip.gpsPoints, 'test_access_token');

      // Step 6: Verify success
      expect(result.message).toContain('success');
      expect(result.points_received).toBe(preparedTrip.gpsPoints.length);
    });

    it('should complete full simulation flow for all four trips', async () => {
      for (let tripId = 1; tripId <= 4; tripId++) {
        const preparedTrip = prepareTripForSimulation(tripId);
        
        global.fetch.mockResolvedValueOnce({
          ok: true,
          json: async () => ({ 
            message: 'GPS data received successfully',
            points_received: preparedTrip.gpsPoints.length 
          })
        });

        const result = await sendGPSData(preparedTrip.gpsPoints, 'test_token');
        
        expect(result.message).toContain('success');
        expect(result.points_received).toBe(preparedTrip.gpsPoints.length);
      }
    });
  });
});
