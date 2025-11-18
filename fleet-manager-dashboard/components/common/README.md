# Common Components

Reusable UI components for loading states, error handling, and success feedback.

## Components

### LoadingSpinner

A reusable loading spinner using Lucide's Loader2 icon.

**Usage:**
```jsx
import { LoadingSpinner } from '@/components/common';

// Basic usage
<LoadingSpinner />

// With size variants
<LoadingSpinner size="sm" />  // Small (16px)
<LoadingSpinner size="md" />  // Medium (24px) - default
<LoadingSpinner size="lg" />  // Large (32px)

// With text
<LoadingSpinner text="Loading data..." />
```

### FullPageSpinner

A full-page loading spinner for page-level loading states.

**Usage:**
```jsx
import { FullPageSpinner } from '@/components/common';

<FullPageSpinner text="Loading dashboard..." />
```

### ErrorAlert

A reusable error alert component using shadcn/ui Alert.

**Usage:**
```jsx
import { ErrorAlert } from '@/components/common';

// Basic usage
<ErrorAlert message="Something went wrong" />

// With title and close handler
<ErrorAlert 
  title="Error"
  message="Failed to save data"
  onClose={() => setError(null)}
/>
```

### InlineError

A compact inline error message for form fields.

**Usage:**
```jsx
import { InlineError } from '@/components/common';

<InlineError message={errors.email} />
```

### SuccessAlert

A success alert component with green styling.

**Usage:**
```jsx
import { SuccessAlert } from '@/components/common';

// Basic usage
<SuccessAlert message="Operation completed successfully" />

// With auto-dismiss
<SuccessAlert 
  message="Driver created!"
  autoDismiss={true}
  onClose={() => setSuccess(false)}
/>

// With title
<SuccessAlert 
  title="Success"
  message="Your changes have been saved"
/>
```

## Form Loading States

All forms should implement loading states by:

1. Disabling form inputs when loading
2. Showing a spinner in the submit button
3. Displaying appropriate button text

**Example:**
```jsx
<Button type="submit" disabled={isLoading}>
  {isLoading ? (
    <>
      <Loader2 className="h-4 w-4 animate-spin" />
      Saving...
    </>
  ) : (
    'Save'
  )}
</Button>
```

## Best Practices

1. **Always provide feedback**: Show loading states for operations that take time
2. **Clear error messages**: Use specific, actionable error messages
3. **Dismissible alerts**: Allow users to close error/success messages
4. **Consistent styling**: Use these components throughout the app for consistency
5. **Accessibility**: All components include proper ARIA attributes
