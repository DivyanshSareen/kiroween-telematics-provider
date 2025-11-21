'use client';

/**
 * SuccessAlert Component
 * Reusable success alert using shadcn/ui Alert component
 */

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { CheckCircle2, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

/**
 * SuccessAlert component
 * @param {object} props - Component props
 * @param {string} props.message - Success message to display (required)
 * @param {string} props.title - Optional success title
 * @param {function} props.onClose - Optional close handler
 * @param {string} props.className - Additional CSS classes
 * @param {boolean} props.autoDismiss - Auto-dismiss after 5 seconds (default: false)
 * @returns {JSX.Element}
 */
export function SuccessAlert({ 
  message, 
  title, 
  onClose, 
  className,
  autoDismiss = false 
}) {
  if (!message) return null;

  // Auto-dismiss functionality
  if (autoDismiss && onClose) {
    setTimeout(() => {
      onClose();
    }, 5000);
  }

  return (
    <Alert 
      className={cn(
        'relative border-green-600 bg-green-50 text-green-800 dark:bg-green-950/20 dark:text-green-400',
        className
      )}
    >
      <CheckCircle2 className="h-4 w-4 text-green-600 dark:text-green-400" />
      {title && <AlertTitle>{title}</AlertTitle>}
      <AlertDescription className="text-green-800 dark:text-green-400">
        {message}
      </AlertDescription>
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
