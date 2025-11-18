'use client';

/**
 * RegisterForm Component
 * Handles fleet manager registration with validation and password strength indicator
 */

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/contexts/auth-context';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ErrorAlert, SuccessAlert } from '@/components/common';
import { Loader2 } from 'lucide-react';

/**
 * Calculate password strength
 * @param {string} password - Password to evaluate
 * @returns {object} Strength score and label
 */
function calculatePasswordStrength(password) {
  if (!password) return { score: 0, label: '', color: '' };
  
  let score = 0;
  
  // Length check
  if (password.length >= 8) score++;
  if (password.length >= 12) score++;
  
  // Character variety checks
  if (/[a-z]/.test(password)) score++;
  if (/[A-Z]/.test(password)) score++;
  if (/[0-9]/.test(password)) score++;
  if (/[^a-zA-Z0-9]/.test(password)) score++;
  
  // Map score to label and color
  if (score <= 2) return { score, label: 'Weak', color: 'text-red-600' };
  if (score <= 4) return { score, label: 'Medium', color: 'text-yellow-600' };
  return { score, label: 'Strong', color: 'text-green-600' };
}

/**
 * Validate password requirements
 * @param {string} password - Password to validate
 * @returns {object} Validation result
 */
function validatePassword(password) {
  const errors = [];
  
  if (password.length < 8) {
    errors.push('At least 8 characters');
  }
  if (!/[a-z]/.test(password)) {
    errors.push('One lowercase letter');
  }
  if (!/[A-Z]/.test(password)) {
    errors.push('One uppercase letter');
  }
  if (!/[0-9]/.test(password)) {
    errors.push('One number');
  }
  if (!/[^a-zA-Z0-9]/.test(password)) {
    errors.push('One special character');
  }
  
  return {
    isValid: errors.length === 0,
    errors,
  };
}

/**
 * Validate email format
 * @param {string} email - Email to validate
 * @returns {boolean} Is valid email
 */
function validateEmail(email) {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return emailRegex.test(email);
}

export function RegisterForm() {
  const router = useRouter();
  const { register } = useAuth();
  
  const [formData, setFormData] = useState({
    email: '',
    password: '',
    fleet_name: '',
    full_name: '',
  });
  
  const [errors, setErrors] = useState({});
  const [isLoading, setIsLoading] = useState(false);
  const [apiError, setApiError] = useState('');
  const [success, setSuccess] = useState(false);
  
  const passwordStrength = calculatePasswordStrength(formData.password);
  
  /**
   * Handle input change
   */
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
    
    // Clear field error when user starts typing
    if (errors[name]) {
      setErrors(prev => ({ ...prev, [name]: '' }));
    }
    
    // Clear API error when user makes changes
    if (apiError) {
      setApiError('');
    }
  };
  
  /**
   * Validate form fields
   */
  const validateForm = () => {
    const newErrors = {};
    
    // Email validation
    if (!formData.email) {
      newErrors.email = 'Email is required';
    } else if (!validateEmail(formData.email)) {
      newErrors.email = 'Invalid email format';
    }
    
    // Password validation
    if (!formData.password) {
      newErrors.password = 'Password is required';
    } else {
      const passwordValidation = validatePassword(formData.password);
      if (!passwordValidation.isValid) {
        newErrors.password = `Password must contain: ${passwordValidation.errors.join(', ')}`;
      }
    }
    
    // Fleet name validation
    if (!formData.fleet_name) {
      newErrors.fleet_name = 'Fleet name is required';
    } else if (formData.fleet_name.length < 2) {
      newErrors.fleet_name = 'Fleet name must be at least 2 characters';
    }
    
    // Full name validation
    if (!formData.full_name) {
      newErrors.full_name = 'Full name is required';
    } else if (formData.full_name.length < 2) {
      newErrors.full_name = 'Full name must be at least 2 characters';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  /**
   * Handle form submission
   */
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    // Clear previous errors
    setApiError('');
    
    // Validate form
    if (!validateForm()) {
      return;
    }
    
    setIsLoading(true);
    
    try {
      await register(formData);
      
      // Show success message
      setSuccess(true);
      
      // Redirect to login after 2 seconds
      setTimeout(() => {
        router.push('/login');
      }, 2000);
    } catch (error) {
      setApiError(error.message || 'Registration failed. Please try again.');
    } finally {
      setIsLoading(false);
    }
  };
  
  // Show success state
  if (success) {
    return (
      <div className="space-y-4">
        <SuccessAlert 
          message="Registration successful! Redirecting to login..."
        />
      </div>
    );
  }
  
  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      {/* API Error Alert */}
      <ErrorAlert 
        message={apiError}
        onClose={() => setApiError('')}
      />
      
      {/* Email Field */}
      <div className="space-y-2">
        <label htmlFor="email" className="text-sm font-medium text-gray-900">
          Email
        </label>
        <Input
          id="email"
          name="email"
          type="email"
          placeholder="manager@fleet.com"
          value={formData.email}
          onChange={handleChange}
          aria-invalid={!!errors.email}
          disabled={isLoading}
          className="h-11 transition-colors focus:ring-2 focus:ring-primary/20"
        />
        {errors.email && (
          <p className="text-sm text-destructive font-medium">{errors.email}</p>
        )}
      </div>
      
      {/* Password Field */}
      <div className="space-y-2">
        <label htmlFor="password" className="text-sm font-medium text-gray-900">
          Password
        </label>
        <Input
          id="password"
          name="password"
          type="password"
          placeholder="••••••••"
          value={formData.password}
          onChange={handleChange}
          aria-invalid={!!errors.password}
          disabled={isLoading}
          className="h-11 transition-colors focus:ring-2 focus:ring-primary/20"
        />
        
        {/* Password Strength Indicator */}
        {formData.password && (
          <div className="space-y-1 pt-1">
            <div className="flex items-center gap-2">
              <div className="flex-1 h-2 bg-gray-200 rounded-full overflow-hidden">
                <div
                  className={`h-full transition-all duration-300 ${
                    passwordStrength.score <= 2
                      ? 'bg-red-600'
                      : passwordStrength.score <= 4
                      ? 'bg-yellow-600'
                      : 'bg-green-600'
                  }`}
                  style={{ width: `${(passwordStrength.score / 6) * 100}%` }}
                />
              </div>
              <span className={`text-xs font-semibold ${passwordStrength.color}`}>
                {passwordStrength.label}
              </span>
            </div>
          </div>
        )}
        
        {errors.password && (
          <p className="text-sm text-destructive font-medium">{errors.password}</p>
        )}
      </div>
      
      {/* Fleet Name Field */}
      <div className="space-y-2">
        <label htmlFor="fleet_name" className="text-sm font-medium text-gray-900">
          Fleet Name
        </label>
        <Input
          id="fleet_name"
          name="fleet_name"
          type="text"
          placeholder="Acme Transport Co."
          value={formData.fleet_name}
          onChange={handleChange}
          aria-invalid={!!errors.fleet_name}
          disabled={isLoading}
          className="h-11 transition-colors focus:ring-2 focus:ring-primary/20"
        />
        {errors.fleet_name && (
          <p className="text-sm text-destructive font-medium">{errors.fleet_name}</p>
        )}
      </div>
      
      {/* Full Name Field */}
      <div className="space-y-2">
        <label htmlFor="full_name" className="text-sm font-medium text-gray-900">
          Full Name
        </label>
        <Input
          id="full_name"
          name="full_name"
          type="text"
          placeholder="John Doe"
          value={formData.full_name}
          onChange={handleChange}
          aria-invalid={!!errors.full_name}
          disabled={isLoading}
          className="h-11 transition-colors focus:ring-2 focus:ring-primary/20"
        />
        {errors.full_name && (
          <p className="text-sm text-destructive font-medium">{errors.full_name}</p>
        )}
      </div>
      
      {/* Submit Button */}
      <Button
        type="submit"
        className="w-full h-11 font-semibold transition-all hover:shadow-md"
        disabled={isLoading}
      >
        {isLoading ? (
          <>
            <Loader2 className="h-4 w-4 animate-spin mr-2" />
            Creating Account...
          </>
        ) : (
          'Create Account'
        )}
      </Button>
      
      {/* Link to Login */}
      <div className="text-center text-sm pt-2">
        <span className="text-muted-foreground">Already have an account? </span>
        <a
          href="/login"
          className="text-primary hover:underline font-semibold transition-colors hover:text-primary/80"
        >
          Sign in
        </a>
      </div>
    </form>
  );
}
