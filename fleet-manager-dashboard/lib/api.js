/**
 * API Utility
 * Centralized fetch wrapper with authentication handling
 */

import { getAccessToken, clearTokens } from './token-manager';

// Auth service for authentication endpoints (/users/drivers, /auth/*)
const AUTH_API_BASE_URL = process.env.NEXT_PUBLIC_AUTH_API_BASE_URL || 'http://localhost:8081/api/v1';

// Dashboard API for data endpoints (/api/vehicles, /api/drivers, /api/trips, /api/gps)
const DASHBOARD_API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

/**
 * Determine which base URL to use based on the endpoint
 * @param {string} endpoint - API endpoint
 * @returns {string} Base URL to use
 */
function getBaseUrl(endpoint) {
  // Auth service endpoints
  if (endpoint.startsWith('/auth/') || endpoint.startsWith('/users/')) {
    return AUTH_API_BASE_URL;
  }
  
  // Dashboard API endpoints
  return DASHBOARD_API_BASE_URL;
}

/**
 * Custom error class for API errors
 */
export class ApiError extends Error {
  constructor(message, status, data) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.data = data;
  }
}

/**
 * Sanitize error message to be user-friendly
 * @param {string} message - Raw error message
 * @param {number} status - HTTP status code
 * @returns {string} User-friendly error message
 */
function sanitizeErrorMessage(message, status) {
  // Don't expose technical details or stack traces
  const technicalPatterns = [
    /database/i,
    /sql/i,
    /query/i,
    /connection/i,
    /timeout/i,
    /internal/i,
    /stack trace/i,
    /exception/i,
  ];
  
  const hasTechnicalDetails = technicalPatterns.some(pattern => pattern.test(message));
  
  if (hasTechnicalDetails && status >= 500) {
    return 'An unexpected error occurred. Please try again later.';
  }
  
  return message;
}

/**
 * Make an authenticated API request
 * @param {string} endpoint - API endpoint (e.g., '/auth/login')
 * @param {object} options - Fetch options
 * @returns {Promise<any>} Response data
 * @throws {ApiError} If request fails
 */
export async function apiRequest(endpoint, options = {}) {
  const token = getAccessToken();
  const baseUrl = getBaseUrl(endpoint);
  
  const config = {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token && { Authorization: `Bearer ${token}` }),
      ...options.headers,
    },
  };

  try {
    const fullUrl = `${baseUrl}${endpoint}`;
    console.log(`[API Request] ${config.method || 'GET'} ${fullUrl}`);
    const response = await fetch(fullUrl, config);
    
    // Parse response body
    let data = null;
    const contentType = response.headers.get('content-type');
    if (contentType && contentType.includes('application/json')) {
      // Get raw text first to handle large integers
      let text = await response.text();
      
      // Convert large integers to strings before parsing to prevent precision loss
      // JavaScript's Number.MAX_SAFE_INTEGER is 9007199254740991 (16 digits)
      // Any integer with 16+ digits needs to be converted to a string
      // This regex finds such integers and wraps them in quotes
      text = text.replace(/:\s*(\d{16,})([,\}\]])/g, ':"$1"$2');
      
      data = JSON.parse(text);
    }
    
    console.log(`[API Response] ${response.status} ${fullUrl}`, data);
    
    // Handle 401 Unauthorized - token expired or invalid
    if (response.status === 401) {
      clearTokens();
      
      // Redirect to login page if we're in the browser
      if (typeof window !== 'undefined') {
        window.location.href = '/login';
      }
      
      throw new ApiError(
        'Authentication failed. Please log in again.',
        401,
        null
      );
    }
    
    // Handle 403 Forbidden - insufficient permissions
    if (response.status === 403) {
      const errorMessage = sanitizeErrorMessage(
        data?.message || data?.error || 'You do not have permission to access this resource.',
        403
      );
      throw new ApiError(errorMessage, 403, data);
    }
    
    // Handle 404 Not Found
    if (response.status === 404) {
      const errorMessage = sanitizeErrorMessage(
        data?.message || data?.error || 'The requested resource was not found.',
        404
      );
      throw new ApiError(errorMessage, 404, data);
    }
    
    // Handle 400 Bad Request - validation errors
    if (response.status === 400) {
      const errorMessage = sanitizeErrorMessage(
        data?.message || data?.error || 'Invalid request. Please check your input.',
        400
      );
      throw new ApiError(errorMessage, 400, data);
    }
    
    // Handle 500+ Internal Server Errors
    if (response.status >= 500) {
      const errorMessage = sanitizeErrorMessage(
        data?.message || data?.error || 'An unexpected error occurred. Please try again later.',
        response.status
      );
      throw new ApiError(errorMessage, response.status, data);
    }
    
    // Handle other non-2xx responses
    if (!response.ok) {
      const errorMessage = sanitizeErrorMessage(
        data?.message || data?.error || 'API request failed',
        response.status
      );
      throw new ApiError(errorMessage, response.status, data);
    }
    
    return data;
  } catch (error) {
    // Re-throw ApiError as-is
    if (error instanceof ApiError) {
      throw error;
    }
    
    // Handle network errors
    if (error instanceof TypeError && error.message === 'Failed to fetch') {
      throw new ApiError(
        'Unable to connect to server. Please check your internet connection.',
        0,
        null
      );
    }
    
    // Handle other errors
    throw new ApiError(
      error.message || 'An unexpected error occurred',
      0,
      null
    );
  }
}

/**
 * Make a GET request
 * @param {string} endpoint - API endpoint
 * @param {object} options - Additional fetch options
 * @returns {Promise<any>} Response data
 */
export async function get(endpoint, options = {}) {
  return apiRequest(endpoint, {
    ...options,
    method: 'GET',
  });
}

/**
 * Make a POST request
 * @param {string} endpoint - API endpoint
 * @param {object} body - Request body
 * @param {object} options - Additional fetch options
 * @returns {Promise<any>} Response data
 */
export async function post(endpoint, body, options = {}) {
  return apiRequest(endpoint, {
    ...options,
    method: 'POST',
    body: JSON.stringify(body),
  });
}

/**
 * Make a PUT request
 * @param {string} endpoint - API endpoint
 * @param {object} body - Request body
 * @param {object} options - Additional fetch options
 * @returns {Promise<any>} Response data
 */
export async function put(endpoint, body, options = {}) {
  return apiRequest(endpoint, {
    ...options,
    method: 'PUT',
    body: JSON.stringify(body),
  });
}

/**
 * Make a DELETE request
 * @param {string} endpoint - API endpoint
 * @param {object} options - Additional fetch options
 * @returns {Promise<any>} Response data
 */
export async function del(endpoint, options = {}) {
  return apiRequest(endpoint, {
    ...options,
    method: 'DELETE',
  });
}
