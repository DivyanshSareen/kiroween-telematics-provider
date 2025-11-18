'use client';

/**
 * CreateDriverDialog Component
 * Dialog for creating new driver accounts with form validation
 */

import { useState } from 'react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ErrorAlert, SuccessAlert } from '@/components/common';
import { createDriver } from '@/lib/driver-service';
import { UserPlus, Loader2, Copy, Check, Car } from 'lucide-react';

export default function CreateDriverDialog({ onDriverCreated }) {
  const [open, setOpen] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(false);
  const [driverData, setDriverData] = useState(null);
  const [copied, setCopied] = useState(false);

  // Form state
  const [formData, setFormData] = useState({
    username: '',
    full_name: '',
    phone_number: '',
  });

  // Form validation errors
  const [validationErrors, setValidationErrors] = useState({});

  // Reset form and state
  const resetForm = () => {
    setFormData({
      username: '',
      full_name: '',
      phone_number: '',
    });
    setValidationErrors({});
    setError(null);
    setSuccess(false);
    setDriverData(null);
    setCopied(false);
  };

  // Handle dialog open/close
  const handleOpenChange = (isOpen) => {
    setOpen(isOpen);
    if (!isOpen) {
      // Reset form when dialog closes
      setTimeout(resetForm, 200);
    }
  };

  // Handle input changes
  const handleInputChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
    // Clear validation error for this field
    if (validationErrors[name]) {
      setValidationErrors((prev) => ({
        ...prev,
        [name]: null,
      }));
    }
  };

  // Validate form
  const validateForm = () => {
    const errors = {};

    // Username validation: alphanumeric and underscores, 3-20 characters
    if (!formData.username) {
      errors.username = 'Username is required';
    } else if (!/^[a-zA-Z0-9_]{3,20}$/.test(formData.username)) {
      errors.username = 'Username must be 3-20 characters (letters, numbers, underscores only)';
    }

    // Full name validation
    if (!formData.full_name) {
      errors.full_name = 'Full name is required';
    } else if (formData.full_name.trim().length < 2) {
      errors.full_name = 'Full name must be at least 2 characters';
    }

    // Phone number validation: basic format check
    if (!formData.phone_number) {
      errors.phone_number = 'Phone number is required';
    } else if (!/^[\d\s\-\+\(\)]{10,}$/.test(formData.phone_number)) {
      errors.phone_number = 'Please enter a valid phone number (at least 10 digits)';
    }

    setValidationErrors(errors);
    return Object.keys(errors).length === 0;
  };

  // Handle form submission
  const handleSubmit = async (e) => {
    e.preventDefault();
    setError(null);

    // Validate form
    if (!validateForm()) {
      return;
    }

    setIsLoading(true);

    try {
      const response = await createDriver(formData);
      
      // Store driver data for success display
      setDriverData(response);
      setSuccess(true);

      // Notify parent component to update driver list
      if (onDriverCreated) {
        onDriverCreated(response.driver);
      }
    } catch (err) {
      setError(err.message || 'Failed to create driver. Please try again.');
    } finally {
      setIsLoading(false);
    }
  };

  // Copy password to clipboard
  const handleCopyPassword = async () => {
    if (driverData?.temporary_password) {
      try {
        await navigator.clipboard.writeText(driverData.temporary_password);
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
      } catch (err) {
        console.error('Failed to copy password:', err);
      }
    }
  };

  // Handle creating another driver
  const handleCreateAnother = () => {
    resetForm();
  };

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogTrigger asChild>
        <Button className="font-semibold transition-all hover:shadow-md">
          <UserPlus className="mr-2" />
          Create Driver
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-[600px] max-h-[90vh] overflow-y-auto">
        {!success ? (
          <>
            <DialogHeader>
              <DialogTitle>Create New Driver</DialogTitle>
              <DialogDescription>
                Add a new driver to your fleet. A temporary password will be generated.
              </DialogDescription>
            </DialogHeader>

            <form onSubmit={handleSubmit} className="space-y-5">
              <ErrorAlert 
                message={error}
                onClose={() => setError(null)}
              />

              <div className="space-y-2">
                <label htmlFor="username" className="text-sm font-medium text-gray-900">
                  Username
                </label>
                <Input
                  id="username"
                  name="username"
                  type="text"
                  placeholder="driver_username"
                  value={formData.username}
                  onChange={handleInputChange}
                  disabled={isLoading}
                  aria-invalid={!!validationErrors.username}
                  className="h-11 transition-colors focus:ring-2 focus:ring-primary/20"
                />
                {validationErrors.username && (
                  <p className="text-sm text-destructive font-medium">{validationErrors.username}</p>
                )}
              </div>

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
                  onChange={handleInputChange}
                  disabled={isLoading}
                  aria-invalid={!!validationErrors.full_name}
                  className="h-11 transition-colors focus:ring-2 focus:ring-primary/20"
                />
                {validationErrors.full_name && (
                  <p className="text-sm text-destructive font-medium">{validationErrors.full_name}</p>
                )}
              </div>

              <div className="space-y-2">
                <label htmlFor="phone_number" className="text-sm font-medium text-gray-900">
                  Phone Number
                </label>
                <Input
                  id="phone_number"
                  name="phone_number"
                  type="tel"
                  placeholder="+1 (555) 123-4567"
                  value={formData.phone_number}
                  onChange={handleInputChange}
                  disabled={isLoading}
                  aria-invalid={!!validationErrors.phone_number}
                  className="h-11 transition-colors focus:ring-2 focus:ring-primary/20"
                />
                {validationErrors.phone_number && (
                  <p className="text-sm text-destructive font-medium">{validationErrors.phone_number}</p>
                )}
              </div>

              <div className="flex justify-end gap-3 pt-4 border-t">
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => handleOpenChange(false)}
                  disabled={isLoading}
                  className="transition-all hover:bg-gray-100"
                >
                  Cancel
                </Button>
                <Button 
                  type="submit" 
                  disabled={isLoading}
                  className="font-semibold transition-all hover:shadow-md"
                >
                  {isLoading && <Loader2 className="animate-spin mr-2" />}
                  {isLoading ? 'Creating...' : 'Create Driver'}
                </Button>
              </div>
            </form>
          </>
        ) : (
          <>
            <DialogHeader>
              <DialogTitle className="text-green-600">Driver Created Successfully!</DialogTitle>
              <DialogDescription>
                Share the temporary password with the driver. They should change it on first login.
              </DialogDescription>
            </DialogHeader>

            <div className="space-y-6">
              {/* Temporary Password Display */}
              <div className="bg-green-50 border border-green-200 rounded-lg p-6 space-y-3">
                <p className="text-sm font-semibold text-green-900">Temporary Password</p>
                <div className="flex items-center gap-3">
                  <code className="text-2xl font-mono font-bold flex-1 select-all text-green-900 bg-white px-4 py-3 rounded border border-green-200">
                    {driverData.temporary_password}
                  </code>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    onClick={handleCopyPassword}
                    title="Copy password"
                    className="h-11 w-11 transition-all hover:bg-green-100 hover:border-green-300"
                  >
                    {copied ? <Check className="h-5 w-5 text-green-600" /> : <Copy className="h-5 w-5" />}
                  </Button>
                </div>
                <p className="text-xs text-green-800 font-medium">
                  {driverData.instructions || 'The driver should change this password on first login.'}
                </p>
              </div>

              {/* Driver Details */}
              <div className="space-y-3 bg-gray-50 rounded-lg p-4">
                <h4 className="font-semibold text-sm text-gray-900">Driver Details</h4>
                <div className="grid grid-cols-2 gap-4 text-sm">
                  <div>
                    <p className="text-muted-foreground text-xs mb-1">Username</p>
                    <p className="font-semibold text-gray-900">{driverData.driver.username}</p>
                  </div>
                  <div>
                    <p className="text-muted-foreground text-xs mb-1">Full Name</p>
                    <p className="font-semibold text-gray-900">{driverData.driver.full_name}</p>
                  </div>
                  <div className="col-span-2">
                    <p className="text-muted-foreground text-xs mb-1">Phone Number</p>
                    <p className="font-semibold text-gray-900">{driverData.driver.phone_number}</p>
                  </div>
                </div>
              </div>

              {/* Vehicle Assignment */}
              {driverData.vehicle && (
                <div className="space-y-3">
                  <h4 className="font-semibold text-sm flex items-center gap-2 text-gray-900">
                    <Car className="h-4 w-4 text-primary" />
                    Assigned Vehicle
                  </h4>
                  <div className="bg-blue-50 border border-blue-200 rounded-lg p-4 space-y-3">
                    <p className="font-semibold text-blue-900">
                      {driverData.vehicle.year} {driverData.vehicle.make} {driverData.vehicle.model}
                    </p>
                    <div className="grid grid-cols-2 gap-3 text-sm">
                      <div>
                        <p className="text-blue-700 text-xs mb-1">Vehicle Name</p>
                        <p className="font-medium text-blue-900">{driverData.vehicle.name}</p>
                      </div>
                      <div>
                        <p className="text-blue-700 text-xs mb-1">VIN</p>
                        <p className="font-mono text-xs text-blue-900">{driverData.vehicle.vin}</p>
                      </div>
                    </div>
                  </div>
                </div>
              )}

              {/* Action Buttons */}
              <div className="flex justify-end gap-3 pt-4 border-t">
                <Button
                  type="button"
                  variant="outline"
                  onClick={handleCreateAnother}
                  className="transition-all hover:bg-gray-100"
                >
                  Create Another Driver
                </Button>
                <Button
                  type="button"
                  onClick={() => handleOpenChange(false)}
                  className="font-semibold transition-all hover:shadow-md"
                >
                  Done
                </Button>
              </div>
            </div>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
