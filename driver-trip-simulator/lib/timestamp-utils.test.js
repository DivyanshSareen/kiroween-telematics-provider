/**
 * Timestamp Utils Tests
 * Unit tests for timestamp adjustment functionality
 */

import { describe, it, expect } from 'vitest';
import { adjustTimestampsToDate, getDateDaysAgo, getTimeInterval } from './timestamp-utils.js';

describe('Timestamp Utils', () => {
  describe('adjustTimestampsToDate', () => {
    it('should adjust timestamps to target date', () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: "2024-01-01T08:00:00Z" },
        { latitude: 37.7750, longitude: -122.4190, timestamp: "2024-01-01T08:01:30Z" }
      ];
      
      const targetDate = new Date('2024-11-20');
      const adjusted = adjustTimestampsToDate(gpsPoints, targetDate);
      
      expect(adjusted).toHaveLength(2);
      expect(adjusted[0].timestamp).not.toBe("2024-01-01T08:00:00Z");
      
      // Verify the date portion changed
      const adjustedDate = new Date(adjusted[0].timestamp);
      expect(adjustedDate.getMonth()).toBe(10); // November (0-indexed)
      expect(adjustedDate.getDate()).toBe(20);
    });

    it('should preserve time intervals between points', () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: "2024-01-01T08:00:00Z" },
        { latitude: 37.7750, longitude: -122.4190, timestamp: "2024-01-01T08:01:30Z" },
        { latitude: 37.7755, longitude: -122.4185, timestamp: "2024-01-01T08:03:00Z" }
      ];
      
      const targetDate = new Date('2024-11-20');
      const adjusted = adjustTimestampsToDate(gpsPoints, targetDate);
      
      // Calculate intervals before and after
      const originalInterval1 = getTimeInterval(gpsPoints[0].timestamp, gpsPoints[1].timestamp);
      const originalInterval2 = getTimeInterval(gpsPoints[1].timestamp, gpsPoints[2].timestamp);
      
      const adjustedInterval1 = getTimeInterval(adjusted[0].timestamp, adjusted[1].timestamp);
      const adjustedInterval2 = getTimeInterval(adjusted[1].timestamp, adjusted[2].timestamp);
      
      expect(adjustedInterval1).toBe(originalInterval1);
      expect(adjustedInterval2).toBe(originalInterval2);
    });

    it('should return empty array for empty input', () => {
      const adjusted = adjustTimestampsToDate([], new Date());
      expect(adjusted).toEqual([]);
    });

    it('should preserve latitude and longitude', () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: "2024-01-01T08:00:00Z" }
      ];
      
      const targetDate = new Date('2024-11-20');
      const adjusted = adjustTimestampsToDate(gpsPoints, targetDate);
      
      expect(adjusted[0].latitude).toBe(37.7749);
      expect(adjusted[0].longitude).toBe(-122.4194);
    });
  });

  describe('getDateDaysAgo', () => {
    it('should return date from 1 day ago', () => {
      const today = new Date();
      const yesterday = getDateDaysAgo(1);
      
      const daysDiff = Math.floor((today - yesterday) / (1000 * 60 * 60 * 24));
      expect(daysDiff).toBe(1);
    });

    it('should return date from 4 days ago', () => {
      const today = new Date();
      const fourDaysAgo = getDateDaysAgo(4);
      
      const daysDiff = Math.floor((today - fourDaysAgo) / (1000 * 60 * 60 * 24));
      expect(daysDiff).toBe(4);
    });
  });

  describe('getTimeInterval', () => {
    it('should calculate time interval correctly', () => {
      const timestamp1 = "2024-01-01T08:00:00Z";
      const timestamp2 = "2024-01-01T08:01:30Z";
      
      const interval = getTimeInterval(timestamp1, timestamp2);
      expect(interval).toBe(90000); // 90 seconds in milliseconds
    });

    it('should return absolute difference', () => {
      const timestamp1 = "2024-01-01T08:01:30Z";
      const timestamp2 = "2024-01-01T08:00:00Z";
      
      const interval = getTimeInterval(timestamp1, timestamp2);
      expect(interval).toBe(90000); // Same as above, absolute value
    });
  });
});
