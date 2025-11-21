'use client';

/**
 * DateRangeSelector Component
 * Displays date range input fields with validation
 * Requirements: 7.1, 7.2, 7.8
 */

import { useState, useEffect } from 'react';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { Calendar } from 'lucide-react';

/**
 * Get date string in YYYY-MM-DD format
 */
function formatDateForInput(date) {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

/**
 * Calculate max date allowed based on start date and maxDays
 */
function getMaxEndDate(startDate, maxDays) {
  if (!startDate) return null;
  
  const start = new Date(startDate);
  const maxEnd = new Date(start);
  maxEnd.setDate(maxEnd.getDate() + maxDays);
  return formatDateForInput(maxEnd);
}

/**
 * Calculate min date allowed based on end date and maxDays
 */
function getMinStartDate(endDate, maxDays) {
  if (!endDate) return null;
  
  const end = new Date(endDate);
  const minStart = new Date(end);
  minStart.setDate(minStart.getDate() - maxDays);
  return formatDateForInput(minStart);
}

export default function DateRangeSelector({ onDateRangeChange, maxDays = 5 }) {
  // Initialize with last 5 days (4 days ago to today, including today)
  const getDefaultDates = () => {
    const today = new Date();
    const fourDaysAgo = new Date(today);
    fourDaysAgo.setDate(fourDaysAgo.getDate() - 4);
    
    return {
      start: formatDateForInput(fourDaysAgo),
      end: formatDateForInput(today)
    };
  };
  
  const defaultDates = getDefaultDates();
  const [startDate, setStartDate] = useState(defaultDates.start);
  const [endDate, setEndDate] = useState(defaultDates.end);
  const [error, setError] = useState('');
  
  // Calculate max/min dates for validation
  const today = formatDateForInput(new Date());
  const maxEndDate = today; // Can't select future dates
  const minStartDate = getMinStartDate(endDate, maxDays);
  
  // Calculate the earliest allowed start date (5 days ago from today)
  const earliestStartDate = (() => {
    const date = new Date();
    date.setDate(date.getDate() - maxDays);
    return formatDateForInput(date);
  })();

  /**
   * Calculate the difference in days between two dates
   */
  const getDaysDifference = (start, end) => {
    const startTime = new Date(start).getTime();
    const endTime = new Date(end).getTime();
    const diffTime = endTime - startTime;
    const diffDays = diffTime / (1000 * 60 * 60 * 24);
    return diffDays;
  };

  /**
   * Validate the date range
   */
  const validateDateRange = (start, end) => {
    if (!start || !end) {
      return 'Both start and end dates are required';
    }

    const startTime = new Date(start).getTime();
    const endTime = new Date(end).getTime();

    if (isNaN(startTime) || isNaN(endTime)) {
      return 'Invalid date format';
    }

    if (endTime < startTime) {
      return 'End date must be after start date';
    }

    const daysDiff = getDaysDifference(start, end);
    
    if (daysDiff > maxDays) {
      return `Date range cannot exceed ${maxDays} days`;
    }

    return null;
  };

  /**
   * Convert date string to RFC3339 format
   * @param {string} dateStr - Date string in YYYY-MM-DD format
   * @param {boolean} isEndDate - Whether this is an end date (sets time to 23:59:59)
   * @returns {string} RFC3339 formatted date string
   */
  const toRFC3339 = (dateStr, isEndDate = false) => {
    const date = new Date(dateStr);
    
    if (isEndDate) {
      // Set to end of day (23:59:59)
      date.setHours(23, 59, 59, 999);
    } else {
      // Set to start of day (00:00:00)
      date.setHours(0, 0, 0, 0);
    }
    
    return date.toISOString();
  };

  /**
   * Handle form submission
   */
  const handleSubmit = (e) => {
    e.preventDefault();
    
    const validationError = validateDateRange(startDate, endDate);
    
    if (validationError) {
      setError(validationError);
      return;
    }

    setError('');
    
    if (onDateRangeChange) {
      // Convert dates to RFC3339 format before passing to parent
      const startDateRFC3339 = toRFC3339(startDate, false);
      const endDateRFC3339 = toRFC3339(endDate, true);
      onDateRangeChange(startDateRFC3339, endDateRFC3339);
    }
  };

  /**
   * Handle start date change
   */
  const handleStartDateChange = (e) => {
    const newStartDate = e.target.value;
    setStartDate(newStartDate);
    setError('');
    
    // If end date is now more than maxDays away, adjust it
    if (endDate) {
      const daysDiff = getDaysDifference(newStartDate, endDate);
      if (daysDiff > maxDays) {
        const newEnd = new Date(newStartDate);
        newEnd.setDate(newEnd.getDate() + maxDays);
        setEndDate(formatDateForInput(newEnd));
      }
    }
  };

  /**
   * Handle end date change
   */
  const handleEndDateChange = (e) => {
    const newEndDate = e.target.value;
    setEndDate(newEndDate);
    setError('');
    
    // If start date is now more than maxDays away, adjust it
    if (startDate) {
      const daysDiff = getDaysDifference(startDate, newEndDate);
      if (daysDiff > maxDays) {
        const newStart = new Date(newEndDate);
        newStart.setDate(newStart.getDate() - maxDays);
        setStartDate(formatDateForInput(newStart));
      }
    }
  };

  return (
    <div className="bg-card rounded-lg border shadow-sm p-6">
      <form onSubmit={handleSubmit} className="space-y-4">
        <div className="flex items-center gap-2 mb-4">
          <Calendar className="h-5 w-5 text-primary" />
          <h3 className="text-lg font-semibold text-card-foreground">
            Select Date Range
          </h3>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label
              htmlFor="start-date"
              className="block text-sm font-medium text-card-foreground mb-1"
            >
              Start Date
            </label>
            <Input
              id="start-date"
              type="date"
              value={startDate}
              onChange={handleStartDateChange}
              min={earliestStartDate}
              max={endDate}
              required
              className="w-full"
            />
          </div>

          <div>
            <label
              htmlFor="end-date"
              className="block text-sm font-medium text-card-foreground mb-1"
            >
              End Date
            </label>
            <Input
              id="end-date"
              type="date"
              value={endDate}
              onChange={handleEndDateChange}
              min={startDate}
              max={maxEndDate}
              required
              className="w-full"
            />
          </div>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-md p-3">
            <p className="text-sm text-red-800">{error}</p>
          </div>
        )}

        <div className="flex justify-end">
          <Button type="submit" className="w-full sm:w-auto">
            Apply Date Range
          </Button>
        </div>

        <p className="text-xs text-muted-foreground mt-2">
          Maximum date range: {maxDays} days. Defaults to last {maxDays} days. Data limited to last {maxDays} days only.
        </p>
      </form>
    </div>
  );
}
