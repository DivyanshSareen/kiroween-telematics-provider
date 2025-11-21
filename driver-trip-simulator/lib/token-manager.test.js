/**
 * Token Manager Tests
 * Tests for token storage, retrieval, validation, and expiration checking
 * Requirements: 1.1, 1.4, 1.5
 */

import { describe, it, expect, beforeEach, vi } from 'vitest';
import {
  setTokens,
  getAccessToken,
  getRefreshToken,
  clearTokens,
  isTokenExpired,
  isTokenExpiringSoon,
  getUserFromToken
} from './token-manager.js';

describe('Token Manager', () => {
  beforeEach(() => {
    // Clear localStorage before each test
    localStorage.clear();
  });

  describe('Token storage and retrieval', () => {
    it('should store and retrieve access token', () => {
      setTokens('access_token_123', 'refresh_token_456');
      
      const accessToken = getAccessToken();
      expect(accessToken).toBe('access_token_123');
    });

    it('should store and retrieve refresh token', () => {
      setTokens('access_token_123', 'refresh_token_456');
      
      const refreshToken = getRefreshToken();
      expect(refreshToken).toBe('refresh_token_456');
    });

    it('should return null when no tokens are stored', () => {
      expect(getAccessToken()).toBeNull();
      expect(getRefreshToken()).toBeNull();
    });

    it('should clear all tokens', () => {
      setTokens('access_token_123', 'refresh_token_456');
      
      clearTokens();
      
      expect(getAccessToken()).toBeNull();
      expect(getRefreshToken()).toBeNull();
    });
  });

  describe('Token expiration checking (Requirement 1.4)', () => {
    it('should detect expired token', () => {
      // Create a token that expired 1 hour ago
      const expiredTime = Math.floor(Date.now() / 1000) - 3600;
      const expiredToken = createMockToken({ exp: expiredTime });
      
      expect(isTokenExpired(expiredToken)).toBe(true);
    });

    it('should detect valid token', () => {
      // Create a token that expires in 1 hour
      const futureTime = Math.floor(Date.now() / 1000) + 3600;
      const validToken = createMockToken({ exp: futureTime });
      
      expect(isTokenExpired(validToken)).toBe(false);
    });

    it('should return true for invalid token format', () => {
      expect(isTokenExpired('invalid_token')).toBe(true);
      expect(isTokenExpired(null)).toBe(true);
      expect(isTokenExpired('')).toBe(true);
    });

    it('should return true for token without exp claim', () => {
      const tokenWithoutExp = createMockToken({ user_id: '123' });
      expect(isTokenExpired(tokenWithoutExp)).toBe(true);
    });
  });

  describe('Token expiring soon detection (Requirement 1.4)', () => {
    it('should detect token expiring within threshold', () => {
      // Create a token that expires in 3 minutes
      const soonTime = Math.floor(Date.now() / 1000) + (3 * 60);
      const expiringToken = createMockToken({ exp: soonTime });
      
      expect(isTokenExpiringSoon(expiringToken, 5)).toBe(true);
    });

    it('should not flag token expiring beyond threshold', () => {
      // Create a token that expires in 10 minutes
      const laterTime = Math.floor(Date.now() / 1000) + (10 * 60);
      const validToken = createMockToken({ exp: laterTime });
      
      expect(isTokenExpiringSoon(validToken, 5)).toBe(false);
    });

    it('should use default threshold of 5 minutes', () => {
      // Create a token that expires in 4 minutes
      const soonTime = Math.floor(Date.now() / 1000) + (4 * 60);
      const expiringToken = createMockToken({ exp: soonTime });
      
      expect(isTokenExpiringSoon(expiringToken)).toBe(true);
    });

    it('should return true for invalid token', () => {
      expect(isTokenExpiringSoon('invalid_token')).toBe(true);
      expect(isTokenExpiringSoon(null)).toBe(true);
    });
  });

  describe('User information extraction', () => {
    it('should extract user information from token', () => {
      const token = createMockToken({
        user_id: 'user123',
        username: 'testdriver',
        role: 'driver',
        vehicle_id: 'vehicle456',
        exp: Math.floor(Date.now() / 1000) + 3600
      });
      
      const user = getUserFromToken(token);
      
      expect(user).toEqual({
        id: 'user123',
        username: 'testdriver',
        role: 'driver',
        vehicle_id: 'vehicle456'
      });
    });

    it('should handle token with sub claim instead of user_id', () => {
      const token = createMockToken({
        sub: 'user789',
        username: 'anotherdriver',
        role: 'driver',
        vehicle_id: 'vehicle123'
      });
      
      const user = getUserFromToken(token);
      
      expect(user.id).toBe('user789');
    });

    it('should return null for invalid token', () => {
      expect(getUserFromToken('invalid_token')).toBeNull();
      expect(getUserFromToken(null)).toBeNull();
    });
  });

  describe('Logout functionality (Requirement 1.5)', () => {
    it('should clear tokens on logout', () => {
      setTokens('access_token_123', 'refresh_token_456');
      
      // Verify tokens are stored
      expect(getAccessToken()).toBe('access_token_123');
      expect(getRefreshToken()).toBe('refresh_token_456');
      
      // Clear tokens (simulating logout)
      clearTokens();
      
      // Verify tokens are cleared
      expect(getAccessToken()).toBeNull();
      expect(getRefreshToken()).toBeNull();
    });
  });
});

/**
 * Helper function to create a mock JWT token
 * @param {object} payload - Token payload
 * @returns {string} Mock JWT token
 */
function createMockToken(payload) {
  const header = { alg: 'HS256', typ: 'JWT' };
  const encodedHeader = btoa(JSON.stringify(header));
  const encodedPayload = btoa(JSON.stringify(payload));
  const signature = 'mock_signature';
  
  return `${encodedHeader}.${encodedPayload}.${signature}`;
}
