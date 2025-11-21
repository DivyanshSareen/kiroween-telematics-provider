/**
 * Token Manager Utility
 * Handles JWT token storage, retrieval, and validation
 */

const ACCESS_TOKEN_KEY = 'driver_access_token';
const REFRESH_TOKEN_KEY = 'driver_refresh_token';

/**
 * Decode JWT token payload without verification
 * @param {string} token - JWT token
 * @returns {object|null} Decoded payload or null if invalid
 */
function decodeToken(token) {
  if (!token || typeof token !== 'string') {
    return null;
  }

  try {
    const parts = token.split('.');
    if (parts.length !== 3) {
      return null;
    }

    const payload = parts[1];
    const decoded = JSON.parse(atob(payload.replace(/-/g, '+').replace(/_/g, '/')));
    return decoded;
  } catch (error) {
    console.error('Error decoding token:', error);
    return null;
  }
}

/**
 * Store access and refresh tokens in localStorage
 * @param {string} accessToken - JWT access token
 * @param {string} refreshToken - JWT refresh token
 */
export function setTokens(accessToken, refreshToken) {
  if (typeof window === 'undefined') {
    return;
  }

  localStorage.setItem(ACCESS_TOKEN_KEY, accessToken);
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
}

/**
 * Retrieve access token from localStorage
 * @returns {string|null} Access token or null if not found
 */
export function getAccessToken() {
  if (typeof window === 'undefined') {
    return null;
  }

  return localStorage.getItem(ACCESS_TOKEN_KEY);
}

/**
 * Retrieve refresh token from localStorage
 * @returns {string|null} Refresh token or null if not found
 */
export function getRefreshToken() {
  if (typeof window === 'undefined') {
    return null;
  }

  return localStorage.getItem(REFRESH_TOKEN_KEY);
}

/**
 * Clear all tokens from localStorage
 */
export function clearTokens() {
  if (typeof window === 'undefined') {
    return;
  }

  localStorage.removeItem(ACCESS_TOKEN_KEY);
  localStorage.removeItem(REFRESH_TOKEN_KEY);
}

/**
 * Check if a token is expired
 * @param {string} token - JWT token
 * @returns {boolean} True if token is expired, false otherwise
 */
export function isTokenExpired(token) {
  const decoded = decodeToken(token);
  if (!decoded || !decoded.exp) {
    return true;
  }

  const currentTime = Math.floor(Date.now() / 1000);
  return decoded.exp < currentTime;
}

/**
 * Check if a token is expiring soon
 * @param {string} token - JWT token
 * @param {number} thresholdMinutes - Minutes before expiration to consider "expiring soon"
 * @returns {boolean} True if token is expiring within threshold, false otherwise
 */
export function isTokenExpiringSoon(token, thresholdMinutes = 5) {
  const decoded = decodeToken(token);
  if (!decoded || !decoded.exp) {
    return true;
  }

  const currentTime = Math.floor(Date.now() / 1000);
  const thresholdSeconds = thresholdMinutes * 60;
  const expirationTime = decoded.exp;

  return (expirationTime - currentTime) <= thresholdSeconds;
}

/**
 * Get user information from access token
 * @param {string} token - JWT access token
 * @returns {object|null} User information or null if invalid
 */
export function getUserFromToken(token) {
  const decoded = decodeToken(token);
  if (!decoded) {
    return null;
  }

  return {
    id: decoded.user_id || decoded.sub,
    username: decoded.username,
    role: decoded.role,
    vehicle_id: decoded.vehicle_id
  };
}
