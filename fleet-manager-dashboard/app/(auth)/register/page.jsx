/**
 * Registration Page
 * Allows new fleet managers to create an account
 */

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { RegisterForm } from '@/components/auth/register-form';

export const metadata = {
  title: 'Register - Fleet Manager Dashboard',
  description: 'Create a new fleet manager account',
};

export default function RegisterPage() {
  return (
    <div className="min-h-screen flex items-center justify-center p-4 bg-gray-50">
      <div className="w-full max-w-md">
        <Card className="shadow-lg">
          <CardHeader className="text-center space-y-2 pb-6">
            <CardTitle className="text-3xl font-bold">Create Account</CardTitle>
            <CardDescription className="text-base">
              Register as a fleet manager to get started
            </CardDescription>
          </CardHeader>
          <CardContent className="px-6 pb-6">
            <RegisterForm />
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
