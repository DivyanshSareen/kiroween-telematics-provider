/**
 * Telematics Service Tests
 * Tests for GPS data transmission, error handling, and authorization
 * Requirements: 3.1, 3.2, 3.4, 3.5, 3.6
 */

import { describe, it, expect, beforeEach, vi } from 'vitest';
import { sendGPSData } from './telematics-service.js';

describe('Telematics Service - Complete Simulation Flow', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  describe('GPS data transmission (Requirement 3.1)', () => {
    it('should successfully send all GPS points to API', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' },
        { latitude: 37.7750, longitude: -122.4190, timestamp: '2024-11-20T08:01:30Z' },
        { latitude: 37.7755, longitude: -122.4185, timestamp: '2024-11-20T08:03:00Z' }
      ];

      const mockResponse = {
        message: 'GPS data received successfully',
        points_received: 3
      };

      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse
      });

      const result = await sendGPSData(gpsPoints, 'valid_access_token');

      expect(result).toEqual(mockResponse);
      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/gps'),
        expect.objectContaining({
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer valid_access_token'
          },
          body: JSON.stringify({ gps_points: gpsPoints })
        })
      );
    });

    it('should send all GPS points in a single request', async () => {
      const gpsPoints = Array.from({ length: 25 }, (_, i) => ({
        latitude: 37.7749 + i * 0.001,
        longitude: -122.4194 + i * 0.001,
        timestamp: `2024-11-20T08:${String(i).padStart(2, '0')}:00Z`
      }));

      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => ({ message: 'Success', points_received: 25 })
      });

      await sendGPSData(gpsPoints, 'token');

      expect(global.fetch).toHaveBeenCalledTimes(1);
      const callBody = JSON.parse(global.fetch.mock.calls[0][1].body);
      expect(callBody.gps_points).toHaveLength(25);
    });
  });

  describe('Authorization header (Requirement 3.2)', () => {
    it('should include Authorization header with Bearer token', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' }
      ];

      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => ({ message: 'Success' })
      });

      await sendGPSData(gpsPoints, 'my_access_token');

      const fetchCall = global.fetch.mock.calls[0];
      expect(fetchCall[1].headers['Authorization']).toBe('Bearer my_access_token');
    });

    it('should throw error when access token is missing', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' }
      ];

      await expect(sendGPSData(gpsPoints, null)).rejects.toThrow(
        'Access token is required for GPS data transmission'
      );

      await expect(sendGPSData(gpsPoints, '')).rejects.toThrow(
        'Access token is required for GPS data transmission'
      );
    });
  });

  describe('API success response (Requirement 3.4)', () => {
    it('should confirm successful transmission', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' }
      ];

      const successResponse = {
        message: 'GPS data received successfully',
        points_received: 1,
        vehicle_id: 'vehicle123'
      };

      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => successResponse
      });

      const result = await sendGPSData(gpsPoints, 'token');

      expect(result).toEqual(successResponse);
      expect(result.message).toContain('success');
    });
  });

  describe('API error handling (Requirement 3.5)', () => {
    it('should display error message from API', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' }
      ];

      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 400,
        json: async () => ({ error: 'Invalid GPS data format' })
      });

      await expect(sendGPSData(gpsPoints, 'token')).rejects.toThrow('Invalid GPS data format');
    });

    it('should handle API error with message field', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' }
      ];

      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 401,
        json: async () => ({ message: 'Unauthorized access' })
      });

      await expect(sendGPSData(gpsPoints, 'invalid_token')).rejects.toThrow('Unauthorized access');
    });

    it('should provide generic error when no details available', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' }
      ];

      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 500,
        json: async () => ({})
      });

      await expect(sendGPSData(gpsPoints, 'token')).rejects.toThrow(
        'GPS data transmission failed with status 500'
      );
    });
  });

  describe('Network error handling (Requirement 3.6)', () => {
    it('should handle network errors and allow retry', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' }
      ];

      global.fetch.mockRejectedValueOnce(new TypeError('Failed to fetch'));

      await expect(sendGPSData(gpsPoints, 'token')).rejects.toThrow(
        'Network error: Unable to connect to telematics service'
      );
    });

    it('should handle connection timeout', async () => {
      const gpsPoints = [
        { latitude: 37.7749, longitude: -122.4194, timestamp: '2024-11-20T08:00:00Z' }
      ];

      global.fetch.mockRejectedValueOnce(new TypeError('Network request failed'));

      await expect(sendGPSData(gpsPoints, 'token')).rejects.toThrow('Network request failed');
    });
  });

  describe('Input validation', () => {
    it('should throw error for empty GPS points array', async () => {
      await expect(sendGPSData([], 'token')).rejects.toThrow(
        'GPS points array is required and must not be empty'
      );
    });

    it('should throw error for null GPS points', async () => {
      await expect(sendGPSData(null, 'token')).rejects.toThrow(
        'GPS points array is required and must not be empty'
      );
    });

    it('should throw error for non-array GPS points', async () => {
      await expect(sendGPSData('not an array', 'token')).rejects.toThrow(
        'GPS points array is required and must not be empty'
      );
    });
  });
});
