'use client';

/**
 * Dashboard Main Page
 * Main view for fleet manager dashboard
 */

import { useState } from 'react';
import DriverList from '@/components/drivers/driver-list';
import CreateDriverDialog from '@/components/drivers/create-driver-dialog';

export default function DashboardPage() {
  // Local state to store created drivers
  const [drivers, setDrivers] = useState([]);

  // Handle driver creation
  const handleDriverCreated = (newDriver) => {
    setDrivers((prev) => [...prev, newDriver]);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:justify-between sm:items-center gap-4">
        <h2 className="text-3xl font-bold text-gray-900">Dashboard</h2>
        <CreateDriverDialog onDriverCreated={handleDriverCreated} />
      </div>
      
      <DriverList drivers={drivers} />
    </div>
  );
}
