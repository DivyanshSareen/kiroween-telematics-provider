'use client';

/**
 * Authentication Context
 * Manages global authentication state and provides auth methods to all components
 */

import { createContext, useContext, useState, useEffect, useCallback } from 'react';
import * as authService from '@/lib/auth-service';
import * as tokenManager from '@/lib/token-manager';

const AuthContext = createContext(undefined);

/**
 * AuthProvider component
 * Wraps the application and provides authentication state and methods
 */
export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [isLoading, setIsLoading] = useState(true);

  /**
   * Initialize authentication state from stored tokens
   */
  useEffect(() => {
    const initAuth = () => {
      const accessToken = tokenManager.getAccessToken();
      
      if (accessToken && !tokenManager.isTokenExpired(accessToken)) {
        // Token exists and is valid, decode to get user info
        const decoded = decodeTokenPayload(accessToken);
        if (decoded) {
          setUser({
            id: decoded.user_id || decoded.sub,
            email: decoded.email,
            role: decoded.role,
            fleet_id: decoded.fleet_id,
            full_name: decoded.full_name,
            is_active: true,
          });
          setIsAuthenticated(true);
        }
      }
      
      setIsLoading(false);
    };

    initAuth();
  }, []);

  /**
   * Decode JWT token payload
   */
  const decodeTokenPayload = (token) => {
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
  };

  /**
   * Login with email and password
   */
  const login = useCallback(async (email, password) => {
    try {
      setIsLoading(true);
      
      const response = await authService.login({ email, password });
      
      // Store tokens
      tokenManager.setTokens(response.access_token, response.refresh_token);
      
      // Set user state
      setUser(response.user);
      setIsAuthenticated(true);
      
      return response;
    } catch (error) {
      setUser(null);
      setIsAuthenticated(false);
      throw error;
    } finally {
      setIsLoading(false);
    }
  }, []);

  /**
   * Register a new fleet manager
   */
  const register = useCallback(async (data) => {
    try {
      setIsLoading(true);
      
      const response = await authService.register(data);
      
      // Registration successful, but user needs to login
      return response;
    } catch (error) {
      throw error;
    } finally {
      setIsLoading(false);
    }
  }, []);

  /**
   * Logout and clear authentication state
   */
  const logout = useCallback(() => {
    tokenManager.clearTokens();
    setUser(null);
    setIsAuthenticated(false);
    
    // Redirect to login page
    if (typeof window !== 'undefined') {
      window.location.href = '/login';
    }
  }, []);

  /**
   * Refresh access token using refresh token
   */
  const refreshToken = useCallback(async () => {
    try {
      const currentRefreshToken = tokenManager.getRefreshToken();
      
      if (!currentRefreshToken) {
        throw new Error('No refresh token available');
      }
      
      const response = await authService.refresh(currentRefreshToken);
      
      // Update stored tokens
      tokenManager.setTokens(response.access_token, response.refresh_token);
      
      // Update user state if user data is included in response
      if (response.user) {
        setUser(response.user);
      }
      
      return response;
    } catch (error) {
      // Refresh failed, logout user
      console.error('Token refresh failed:', error);
      logout();
      throw error;
    }
  }, [logout]);

  /**
   * Automatic token refresh mechanism
   * Check every minute if token is expiring within 5 minutes
   */
  useEffect(() => {
    if (!isAuthenticated) return;

    const checkAndRefreshToken = async () => {
      const accessToken = tokenManager.getAccessToken();
      
      if (!accessToken) {
        logout();
        return;
      }
      
      // Check if token is expiring soon (within 5 minutes)
      if (tokenManager.isTokenExpiringSoon(accessToken)) {
        try {
          await refreshToken();
        } catch (error) {
          // Refresh failed, user will be logged out by refreshToken function
          console.error('Automatic token refresh failed:', error);
        }
      }
    };

    // Check immediately
    checkAndRefreshToken();

    // Set up interval to check every minute (60000ms)
    const intervalId = setInterval(checkAndRefreshToken, 60000);

    // Cleanup interval on unmount or when authentication state changes
    return () => clearInterval(intervalId);
  }, [isAuthenticated, refreshToken, logout]);

  const value = {
    user,
    isAuthenticated,
    isLoading,
    login,
    register,
    logout,
    refreshToken,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

/**
 * useAuth hook
 * Custom hook for easy context consumption
 * @returns {object} Authentication context value
 * @throws {Error} If used outside of AuthProvider
 */
export function useAuth() {
  const context = useContext(AuthContext);
  
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  
  return context;
}
