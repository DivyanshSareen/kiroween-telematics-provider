'use client';

/**
 * Dashboard Main Page
 * Main overview for fleet manager dashboard
 */

import Link from 'next/link';
import { Truck, Users, Route, MapPin } from 'lucide-react';

export default function DashboardPage() {
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-3xl font-bold text-foreground">Dashboard</h2>
        <p className="text-muted-foreground mt-2">Welcome to your fleet management dashboard</p>
      </div>

      {/* Quick Access Cards */}
      <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-6">
        {/* Vehicles */}
        <Link
          href="/dashboard/vehicles"
          className="block bg-card rounded-lg shadow-md hover:shadow-lg transition-shadow p-6 border"
        >
          <div className="flex items-start gap-4">
            <div className="w-12 h-12 bg-primary/10 rounded-lg flex items-center justify-center flex-shrink-0">
              <Truck className="w-6 h-6 text-primary" />
            </div>
            <div>
              <h3 className="text-lg font-semibold text-card-foreground mb-1">Vehicles</h3>
              <p className="text-muted-foreground text-sm">
                View and manage your fleet vehicles
              </p>
            </div>
          </div>
        </Link>

        {/* Drivers */}
        <Link
          href="/dashboard/drivers"
          className="block bg-card rounded-lg shadow-md hover:shadow-lg transition-shadow p-6 border"
        >
          <div className="flex items-start gap-4">
            <div className="w-12 h-12 bg-accent/30 rounded-lg flex items-center justify-center flex-shrink-0">
              <Users className="w-6 h-6 text-accent-foreground" />
            </div>
            <div>
              <h3 className="text-lg font-semibold text-card-foreground mb-1">Drivers</h3>
              <p className="text-muted-foreground text-sm">
                Manage driver profiles and assignments
              </p>
            </div>
          </div>
        </Link>

        {/* Trips */}
        <Link
          href="/dashboard/trips"
          className="block bg-card rounded-lg shadow-md hover:shadow-lg transition-shadow p-6 border"
        >
          <div className="flex items-start gap-4">
            <div className="w-12 h-12 bg-primary/10 rounded-lg flex items-center justify-center flex-shrink-0">
              <Route className="w-6 h-6 text-primary" />
            </div>
            <div>
              <h3 className="text-lg font-semibold text-card-foreground mb-1">Trips</h3>
              <p className="text-muted-foreground text-sm">
                View trip history and analytics
              </p>
            </div>
          </div>
        </Link>
      </div>

      {/* Info Section */}
      <div className="bg-primary/5 border border-primary/20 rounded-lg p-6">
        <div className="flex items-start gap-3">
          <MapPin className="w-5 h-5 text-primary mt-0.5 flex-shrink-0" />
          <div>
            <h4 className="font-semibold text-card-foreground mb-1">Real-time GPS Tracking</h4>
            <p className="text-muted-foreground text-sm">
              Access GPS tracking from individual driver detail pages to view location history and routes.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
