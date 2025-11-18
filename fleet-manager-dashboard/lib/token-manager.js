/**
 * Token Manager
 * Handles secure storage and retrieval of authentication tokens
 */

const TOKEN_KEYS = {
  ACCESS_TOKEN: 'access_token',
  REFRESH_TOKEN: 'refresh_token',
};

/**
 * Store access and refresh tokens in localStorage
 * @param {string} accessToken - JWT access token
 * @param {string} refreshToken - JWT refresh token
 */
export function setTokens(accessToken, refreshToken) {
  if (typeof window === 'undefined') return;
  
  localStorage.setItem(TOKEN_KEYS.ACCESS_TOKEN, accessToken);
  localStorage.setItem(TOKEN_KEYS.REFRESH_TOKEN, refreshToken);
}

/**
 * Retrieve access token from localStorage
 * @returns {string|null} Access token or null if not found
 */
export function getAccessToken() {
  if (typeof window === 'undefined') return null;
  
  return localStorage.getItem(TOKEN_KEYS.ACCESS_TOKEN);
}

/**
 * Retrieve refresh token from localStorage
 * @returns {string|null} Refresh token or null if not found
 */
export function getRefreshToken() {
  if (typeof window === 'undefined') return null;
  
  return localStorage.getItem(TOKEN_KEYS.REFRESH_TOKEN);
}

/**
 * Clear all tokens from localStorage
 */
export function clearTokens() {
  if (typeof window === 'undefined') return;
  
  localStorage.removeItem(TOKEN_KEYS.ACCESS_TOKEN);
  localStorage.removeItem(TOKEN_KEYS.REFRESH_TOKEN);
}

/**
 * Decode JWT token payload
 * @param {string} token - JWT token
 * @returns {object|null} Decoded payload or null if invalid
 */
function decodeToken(token) {
  if (!token) return null;
  
  try {
    const parts = token.split('.');
    if (parts.length !== 3) return null;
    
    const payload = parts[1];
    const decoded = JSON.parse(atob(payload));
    return decoded;
  } catch (error) {
    console.error('Failed to decode token:', error);
    return null;
  }
}

/**
 * Get token expiration time in seconds
 * @param {string} token - JWT token
 * @returns {number|null} Expiration timestamp or null if invalid
 */
export function getTokenExpiration(token) {
  const decoded = decodeToken(token);
  return decoded?.exp || null;
}

/**
 * Check if token is expired
 * @param {string} token - JWT token
 * @returns {boolean} True if token is expired
 */
export function isTokenExpired(token) {
  const exp = getTokenExpiration(token);
  if (!exp) return true;
  
  const now = Math.floor(Date.now() / 1000);
  return now >= exp;
}

/**
 * Check if token is expiring soon (within 5 minutes)
 * @param {string} token - JWT token
 * @returns {boolean} True if token expires within 5 minutes
 */
export function isTokenExpiringSoon(token) {
  const exp = getTokenExpiration(token);
  if (!exp) return true;
  
  const now = Math.floor(Date.now() / 1000);
  const fiveMinutes = 5 * 60;
  
  return (exp - now) <= fiveMinutes;
}

/**
 * Check if current access token is expiring soon
 * @returns {boolean} True if access token expires within 5 minutes
 */
export function isAccessTokenExpiringSoon() {
  const token = getAccessToken();
  return isTokenExpiringSoon(token);
}
