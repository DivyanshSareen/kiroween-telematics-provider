/**
 * Trip Service Tests
 * Unit tests for trip service functionality
 */

import { describe, it, expect } from 'vitest';
import { getAllTrips, getTripById, prepareTripForSimulation, getTripPreview } from './trip-service.js';
import { TRIPS } from './trip-data.js';

describe('Trip Service', () => {
  describe('getAllTrips', () => {
    it('should return all four trips', () => {
      const trips = getAllTrips();
      expect(trips).toHaveLength(4);
      expect(trips).toEqual(TRIPS);
    });
  });

  describe('getTripById', () => {
    it('should return the correct trip for valid ID', () => {
      const trip = getTripById(1);
      expect(trip).toBeDefined();
      expect(trip.id).toBe(1);
      expect(trip.name).toBe("Connecticut to Pennsylvania Cross-State");
    });

    it('should return null for invalid ID', () => {
      const trip = getTripById(999);
      expect(trip).toBeNull();
    });
  });

  describe('prepareTripForSimulation', () => {
    it('should adjust timestamps for trip', () => {
      const preparedTrip = prepareTripForSimulation(1);
      
      expect(preparedTrip).toBeDefined();
      expect(preparedTrip.id).toBe(1);
      expect(preparedTrip.gpsPoints).toHaveLength(61);
      expect(preparedTrip.assignedDate).toBeDefined();
      
      // Verify timestamps are adjusted (not the original template timestamps)
      const firstPoint = preparedTrip.gpsPoints[0];
      expect(firstPoint.timestamp).not.toBe("2024-01-01T09:49:23.000Z");
    });

    it('should preserve GPS point count', () => {
      const originalTrip = getTripById(2);
      const preparedTrip = prepareTripForSimulation(2);
      
      expect(preparedTrip.gpsPoints.length).toBe(originalTrip.gpsPoints.length);
    });

    it('should return null for invalid trip ID', () => {
      const preparedTrip = prepareTripForSimulation(999);
      expect(preparedTrip).toBeNull();
    });
  });

  describe('getTripPreview', () => {
    it('should return preview information for valid trip', () => {
      const preview = getTripPreview(1);
      
      expect(preview).toBeDefined();
      expect(preview.id).toBe(1);
      expect(preview.name).toBe("Connecticut to Pennsylvania Cross-State");
      expect(preview.startLocation).toBe("Hartford, CT");
      expect(preview.endLocation).toBe("Eastern Pennsylvania");
      expect(preview.gpsPointCount).toBe(61);
      expect(preview.assignedDate).toBeDefined();
      expect(preview.daysAgo).toBe(1);
    });

    it('should return null for invalid trip ID', () => {
      const preview = getTripPreview(999);
      expect(preview).toBeNull();
    });
  });
});
