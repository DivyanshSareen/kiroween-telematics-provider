'use client';

/**
 * Header Component
 * Displays app title, user name, and logout button
 */

import { useAuth } from '@/contexts/auth-context';
import { Button } from '@/components/ui/button';
import { LogOut } from 'lucide-react';

export function Header() {
  const { user, logout } = useAuth();

  const handleLogout = () => {
    logout();
  };

  return (
    <header className="border-b border-gray-200 bg-white shadow-sm">
      <div className="flex items-center justify-between h-16 px-6 max-w-7xl mx-auto">
        {/* App Title */}
        <div className="flex items-center">
          <h1 className="text-xl font-bold text-gray-900">
            Fleet Manager Dashboard
          </h1>
        </div>

        {/* User Info and Logout */}
        <div className="flex items-center gap-4">
          {user && (
            <div className="hidden sm:block text-sm text-gray-700">
              <span className="font-semibold">{user.full_name}</span>
              <span className="text-muted-foreground ml-2">({user.role})</span>
            </div>
          )}
          
          <Button
            variant="outline"
            size="sm"
            onClick={handleLogout}
            className="flex items-center gap-2 transition-all hover:bg-gray-100 hover:border-gray-300"
          >
            <LogOut className="h-4 w-4" />
            <span className="hidden sm:inline">Logout</span>
          </Button>
        </div>
      </div>
    </header>
  );
}
