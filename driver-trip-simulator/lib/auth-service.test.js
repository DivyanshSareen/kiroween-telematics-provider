/**
 * Auth Service Integration Tests
 * Tests for complete authentication flow including login, token refresh, and error handling
 * Requirements: 1.1, 1.2, 1.3, 1.4, 1.5
 */

import { describe, it, expect, beforeEach, vi } from 'vitest';
import { login, refresh } from './auth-service.js';

describe('Auth Service - Complete Authentication Flow', () => {
  beforeEach(() => {
    // Reset fetch mock before each test
    global.fetch = vi.fn();
  });

  describe('Login with valid credentials (Requirement 1.1)', () => {
    it('should successfully authenticate and return tokens and user info', async () => {
      const mockResponse = {
        access_token: 'mock_access_token',
        refresh_token: 'mock_refresh_token',
        expires_in: 3600,
        user: {
          id: 'user123',
          username: 'testdriver',
          role: 'driver',
          vehicle_id: 'vehicle456',
          is_active: true
        }
      };

      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse
      });

      const result = await login('testdriver', 'password123');

      expect(result).toEqual(mockResponse);
      expect(result.access_token).toBe('mock_access_token');
      expect(result.refresh_token).toBe('mock_refresh_token');
      expect(result.user.username).toBe('testdriver');
      expect(result.user.role).toBe('driver');
      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/auth/login'),
        expect.objectContaining({
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ username: 'testdriver', password: 'password123' })
        })
      );
    });
  });

  describe('Login with invalid credentials (Requirement 1.3)', () => {
    it('should throw error with invalid username/password', async () => {
      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 401,
        json: async () => ({ error: 'Invalid credentials' })
      });

      await expect(login('wronguser', 'wrongpass')).rejects.toThrow('Invalid credentials');
    });

    it('should throw error when API returns error message', async () => {
      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 401,
        json: async () => ({ message: 'Authentication failed' })
      });

      await expect(login('testuser', 'badpass')).rejects.toThrow('Authentication failed');
    });

    it('should throw generic error when no error details provided', async () => {
      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 401,
        json: async () => ({})
      });

      await expect(login('testuser', 'badpass')).rejects.toThrow('Login failed');
    });
  });

  describe('Token refresh (Requirement 1.4)', () => {
    it('should successfully refresh access token', async () => {
      const mockResponse = {
        access_token: 'new_access_token',
        refresh_token: 'new_refresh_token',
        expires_in: 3600
      };

      global.fetch.mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse
      });

      const result = await refresh('old_refresh_token');

      expect(result).toEqual(mockResponse);
      expect(result.access_token).toBe('new_access_token');
      expect(result.refresh_token).toBe('new_refresh_token');
      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/auth/refresh'),
        expect.objectContaining({
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ refresh_token: 'old_refresh_token' })
        })
      );
    });

    it('should throw error when refresh token is invalid (Requirement 1.5)', async () => {
      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 401,
        json: async () => ({ error: 'Invalid refresh token' })
      });

      await expect(refresh('invalid_token')).rejects.toThrow('Invalid refresh token');
    });

    it('should throw error when refresh token is expired (Requirement 1.5)', async () => {
      global.fetch.mockResolvedValueOnce({
        ok: false,
        status: 401,
        json: async () => ({ error: 'Refresh token expired' })
      });

      await expect(refresh('expired_token')).rejects.toThrow('Refresh token expired');
    });
  });

  describe('Network error handling', () => {
    it('should handle network errors during login', async () => {
      global.fetch.mockRejectedValueOnce(new TypeError('Failed to fetch'));

      await expect(login('testuser', 'password')).rejects.toThrow(
        'Network error: Unable to connect to authentication service'
      );
    });

    it('should handle network errors during token refresh', async () => {
      global.fetch.mockRejectedValueOnce(new TypeError('Failed to fetch'));

      await expect(refresh('refresh_token')).rejects.toThrow(
        'Network error: Unable to connect to authentication service'
      );
    });
  });
});
