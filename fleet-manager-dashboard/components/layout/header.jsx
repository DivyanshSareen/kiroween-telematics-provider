'use client';

/**
 * Header Component
 * Displays app title, navigation links, user name, and logout button
 * Requirements: 10.1, 10.2, 10.3
 */

import { useAuth } from '@/contexts/auth-context';
import { usePathname } from 'next/navigation';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { LogOut, Car, Users, Route } from 'lucide-react';
import { cn } from '@/lib/utils';

export function Header() {
  const { user, logout } = useAuth();
  const pathname = usePathname();

  const handleLogout = () => {
    logout();
  };

  // Navigation items
  const navItems = [
    {
      name: 'Vehicles',
      href: '/dashboard/vehicles',
      icon: Car,
      isActive: pathname?.startsWith('/dashboard/vehicles'),
    },
    {
      name: 'Drivers',
      href: '/dashboard/drivers',
      icon: Users,
      isActive: pathname?.startsWith('/dashboard/drivers'),
    },
    {
      name: 'Trips',
      href: '/dashboard/trips',
      icon: Route,
      isActive: pathname?.startsWith('/dashboard/trips'),
    },
  ];

  return (
    <header className="border-b bg-card shadow-sm">
      <div className="max-w-7xl mx-auto px-4 sm:px-6">
        <div className="flex items-center justify-between h-16">
          {/* App Title */}
          <div className="flex items-center">
            <Link href="/dashboard" className="flex items-center">
              <h1 className="text-xl font-bold text-primary hover:text-primary/80 transition-colors">
                Fleet Manager Dashboard
              </h1>
            </Link>
          </div>

          {/* Navigation Links - Hidden on mobile, shown on tablet+ */}
          <nav className="hidden md:flex items-center gap-1">
            {navItems.map((item) => {
              const Icon = item.icon;
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={cn(
                    'flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium transition-colors',
                    item.isActive
                      ? 'bg-primary text-primary-foreground'
                      : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
                  )}
                >
                  <Icon className="h-4 w-4" />
                  <span>{item.name}</span>
                </Link>
              );
            })}
          </nav>

          {/* User Info and Logout */}
          <div className="flex items-center gap-4">
            {user && (
              <div className="hidden sm:block text-sm text-card-foreground">
                <span className="font-semibold">{user.full_name}</span>
                <span className="text-muted-foreground ml-2">({user.role})</span>
              </div>
            )}
            
            <Button
              variant="outline"
              size="sm"
              onClick={handleLogout}
              className="flex items-center gap-2"
            >
              <LogOut className="h-4 w-4" />
              <span className="hidden sm:inline">Logout</span>
            </Button>
          </div>
        </div>

        {/* Mobile Navigation - Shown only on mobile */}
        <nav className="md:hidden flex items-center gap-1 pb-3 overflow-x-auto">
          {navItems.map((item) => {
            const Icon = item.icon;
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  'flex items-center gap-2 px-3 py-2 rounded-md text-sm font-medium transition-colors whitespace-nowrap',
                  item.isActive
                    ? 'bg-primary text-primary-foreground'
                    : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
                )}
              >
                <Icon className="h-4 w-4" />
                <span>{item.name}</span>
              </Link>
            );
          })}
        </nav>
      </div>
    </header>
  );
}
