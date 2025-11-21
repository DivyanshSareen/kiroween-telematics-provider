'use client';

import { createContext, useContext, useState, useEffect, useCallback } from 'react';
import * as authService from '@/lib/auth-service';
import * as tokenManager from '@/lib/token-manager';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [isLoading, setIsLoading] = useState(true);

  // Initialize auth state from stored tokens
  useEffect(() => {
    const initializeAuth = () => {
      const accessToken = tokenManager.getAccessToken();
      
      if (accessToken && !tokenManager.isTokenExpired(accessToken)) {
        const userData = tokenManager.getUserFromToken(accessToken);
        if (userData) {
          setUser(userData);
          setIsAuthenticated(true);
        }
      } else {
        tokenManager.clearTokens();
      }
      
      setIsLoading(false);
    };

    initializeAuth();
  }, []);

  // Automatic token refresh mechanism
  useEffect(() => {
    if (!isAuthenticated) {
      return;
    }

    const checkAndRefreshToken = async () => {
      const accessToken = tokenManager.getAccessToken();
      
      if (!accessToken) {
        handleLogout();
        return;
      }

      // Check if token is expiring soon (within 5 minutes)
      if (tokenManager.isTokenExpiringSoon(accessToken, 5)) {
        try {
          await handleRefreshToken();
        } catch (error) {
          console.error('Auto-refresh failed:', error);
          handleLogout();
        }
      }
    };

    // Check every minute
    const intervalId = setInterval(checkAndRefreshToken, 60000);

    // Initial check
    checkAndRefreshToken();

    return () => clearInterval(intervalId);
  }, [isAuthenticated]);

  const handleLogin = useCallback(async (username, password) => {
    try {
      const response = await authService.login(username, password);
      
      // Store tokens
      tokenManager.setTokens(response.access_token, response.refresh_token);
      
      // Extract user info from token
      const userData = tokenManager.getUserFromToken(response.access_token);
      
      setUser(userData);
      setIsAuthenticated(true);
      
      return response;
    } catch (error) {
      throw error;
    }
  }, []);

  const handleRefreshToken = useCallback(async () => {
    const refreshToken = tokenManager.getRefreshToken();
    
    if (!refreshToken) {
      throw new Error('No refresh token available');
    }

    try {
      const response = await authService.refresh(refreshToken);
      
      // Update tokens
      tokenManager.setTokens(response.access_token, response.refresh_token);
      
      // Update user info from new token
      const userData = tokenManager.getUserFromToken(response.access_token);
      setUser(userData);
      
      return response;
    } catch (error) {
      // If refresh fails, clear tokens and logout
      tokenManager.clearTokens();
      setUser(null);
      setIsAuthenticated(false);
      throw error;
    }
  }, []);

  const handleLogout = useCallback(() => {
    tokenManager.clearTokens();
    setUser(null);
    setIsAuthenticated(false);
  }, []);

  const value = {
    user,
    isAuthenticated,
    isLoading,
    login: handleLogin,
    logout: handleLogout,
    refreshToken: handleRefreshToken,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  
  return context;
}
