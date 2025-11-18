'use client';

/**
 * LoadingSpinner Component
 * Reusable loading spinner using Lucide Loader2 icon
 */

import { Loader2 } from 'lucide-react';
import { cn } from '@/lib/utils';

/**
 * LoadingSpinner component
 * @param {object} props - Component props
 * @param {string} props.size - Size variant: 'sm', 'md', 'lg' (default: 'md')
 * @param {string} props.className - Additional CSS classes
 * @param {string} props.text - Optional loading text to display
 * @returns {JSX.Element}
 */
export function LoadingSpinner({ size = 'md', className, text }) {
  const sizeClasses = {
    sm: 'h-4 w-4',
    md: 'h-6 w-6',
    lg: 'h-8 w-8',
  };

  return (
    <div className={cn('flex items-center justify-center gap-2', className)}>
      <Loader2 className={cn('animate-spin', sizeClasses[size])} />
      {text && <span className="text-sm text-muted-foreground">{text}</span>}
    </div>
  );
}

/**
 * FullPageSpinner component for page-level loading states
 * @param {object} props - Component props
 * @param {string} props.text - Optional loading text
 * @returns {JSX.Element}
 */
export function FullPageSpinner({ text = 'Loading...' }) {
  return (
    <div className="flex min-h-screen items-center justify-center">
      <LoadingSpinner size="lg" text={text} />
    </div>
  );
}
