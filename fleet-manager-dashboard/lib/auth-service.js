/**
 * Authentication Service
 * Handles all authentication-related API calls
 */

import { post } from './api';

/**
 * Register a new fleet manager
 * @param {object} data - Registration data
 * @param {string} data.email - User email
 * @param {string} data.password - User password
 * @param {string} data.fleet_name - Fleet name
 * @param {string} data.full_name - User's full name
 * @returns {Promise<object>} Registration response with user data
 * @throws {ApiError} If registration fails
 */
export async function register(data) {
  const { email, password, fleet_name, full_name } = data;
  
  // Validate required fields
  if (!email || !password || !fleet_name || !full_name) {
    throw new Error('All fields are required');
  }
  
  try {
    const response = await post('/auth/register/fleet-manager', {
      email,
      password,
      fleet_name,
      full_name,
    });
    
    return response;
  } catch (error) {
    // Re-throw with more context if needed
    throw error;
  }
}

/**
 * Login with email and password
 * @param {object} credentials - Login credentials
 * @param {string} credentials.email - User email
 * @param {string} credentials.password - User password
 * @returns {Promise<object>} Login response with tokens and user data
 * @throws {ApiError} If login fails
 */
export async function login(credentials) {
  const { email, password } = credentials;
  
  // Validate required fields
  if (!email || !password) {
    throw new Error('Email and password are required');
  }
  
  try {
    const response = await post('/auth/login', {
      email,
      password,
    });
    
    // Response structure: { access_token, refresh_token, expires_in, user }
    return response;
  } catch (error) {
    throw error;
  }
}

/**
 * Refresh access token using refresh token
 * @param {string} refreshToken - Refresh token
 * @returns {Promise<object>} New tokens
 * @throws {ApiError} If refresh fails
 */
export async function refresh(refreshToken) {
  if (!refreshToken) {
    throw new Error('Refresh token is required');
  }
  
  try {
    const response = await post('/auth/refresh', {
      refresh_token: refreshToken,
    });
    
    // Response structure: { access_token, refresh_token, expires_in }
    return response;
  } catch (error) {
    throw error;
  }
}
