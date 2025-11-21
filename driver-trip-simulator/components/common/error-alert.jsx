'use client';

/**
 * ErrorAlert Component
 * Reusable error alert using shadcn/ui Alert component
 */

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { AlertCircle, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

/**
 * ErrorAlert component
 * @param {object} props - Component props
 * @param {string} props.message - Error message to display (required)
 * @param {string} props.title - Optional error title
 * @param {function} props.onClose - Optional close handler
 * @param {string} props.className - Additional CSS classes
 * @returns {JSX.Element}
 */
export function ErrorAlert({ message, title, onClose, className }) {
  if (!message) return null;

  return (
    <Alert variant="destructive" className={cn('relative', className)}>
      <AlertCircle className="h-4 w-4" />
      {title && <AlertTitle>{title}</AlertTitle>}
      <AlertDescription>{message}</AlertDescription>
      {onClose && (
        <Button
          variant="ghost"
          size="icon"
          className="absolute right-2 top-2 h-6 w-6"
          onClick={onClose}
        >
          <X className="h-4 w-4" />
        </Button>
      )}
    </Alert>
  );
}

/**
 * InlineError component for form field errors
 * @param {object} props - Component props
 * @param {string} props.message - Error message
 * @returns {JSX.Element}
 */
export function InlineError({ message }) {
  if (!message) return null;

  return (
    <p className="text-sm text-destructive flex items-center gap-1">
      <AlertCircle className="h-3 w-3" />
      {message}
    </p>
  );
}
