import Link from "next/link";
import { Truck, Users, MapPin, Route } from "lucide-react";

export default function Home() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-950 dark:to-slate-900">
      {/* Hero Section */}
      <div className="container mx-auto px-4 py-16 md:py-24">
        <div className="text-center max-w-4xl mx-auto">
          <h1 className="text-5xl md:text-6xl font-bold text-slate-900 dark:text-white mb-6">
            Fleet Manager Dashboard
          </h1>
          <p className="text-xl md:text-2xl text-slate-600 dark:text-slate-300 mb-12">
            Comprehensive fleet management and real-time GPS tracking for your entire vehicle fleet
          </p>
          <div className="flex flex-col sm:flex-row gap-4 justify-center">
            <Link
              href="/dashboard"
              className="inline-flex items-center justify-center px-8 py-4 text-lg font-semibold text-white bg-slate-900 dark:bg-white dark:text-slate-900 rounded-lg hover:bg-slate-800 dark:hover:bg-slate-100 transition-colors"
            >
              Go to Dashboard
            </Link>
            <Link
              href="/login"
              className="inline-flex items-center justify-center px-8 py-4 text-lg font-semibold text-slate-900 dark:text-white bg-white dark:bg-slate-800 border-2 border-slate-200 dark:border-slate-700 rounded-lg hover:bg-slate-50 dark:hover:bg-slate-700 transition-colors"
            >
              Sign In
            </Link>
          </div>
        </div>
      </div>

      {/* Features Section */}
      <div className="container mx-auto px-4 py-16">
        <div className="grid md:grid-cols-2 lg:grid-cols-4 gap-8">
          {/* Vehicle Management */}
          <div className="bg-white dark:bg-slate-800 rounded-xl p-8 shadow-lg hover:shadow-xl transition-shadow">
            <div className="w-14 h-14 bg-blue-100 dark:bg-blue-900 rounded-lg flex items-center justify-center mb-6">
              <Truck className="w-8 h-8 text-blue-600 dark:text-blue-400" />
            </div>
            <h3 className="text-xl font-semibold text-slate-900 dark:text-white mb-3">
              Vehicle Management
            </h3>
            <p className="text-slate-600 dark:text-slate-300">
              Track and manage your entire fleet with detailed vehicle information, specifications, and assignment status
            </p>
          </div>

          {/* Driver Management */}
          <div className="bg-white dark:bg-slate-800 rounded-xl p-8 shadow-lg hover:shadow-xl transition-shadow">
            <div className="w-14 h-14 bg-green-100 dark:bg-green-900 rounded-lg flex items-center justify-center mb-6">
              <Users className="w-8 h-8 text-green-600 dark:text-green-400" />
            </div>
            <h3 className="text-xl font-semibold text-slate-900 dark:text-white mb-3">
              Driver Management
            </h3>
            <p className="text-slate-600 dark:text-slate-300">
              Monitor driver activity, assignments, and performance with comprehensive driver profiles and tracking
            </p>
          </div>

          {/* GPS Tracking */}
          <div className="bg-white dark:bg-slate-800 rounded-xl p-8 shadow-lg hover:shadow-xl transition-shadow">
            <div className="w-14 h-14 bg-purple-100 dark:bg-purple-900 rounded-lg flex items-center justify-center mb-6">
              <MapPin className="w-8 h-8 text-purple-600 dark:text-purple-400" />
            </div>
            <h3 className="text-xl font-semibold text-slate-900 dark:text-white mb-3">
              Real-time GPS Tracking
            </h3>
            <p className="text-slate-600 dark:text-slate-300">
              View live locations and historical GPS data with interactive maps and detailed tracking history
            </p>
          </div>

          {/* Trip Analytics */}
          <div className="bg-white dark:bg-slate-800 rounded-xl p-8 shadow-lg hover:shadow-xl transition-shadow">
            <div className="w-14 h-14 bg-orange-100 dark:bg-orange-900 rounded-lg flex items-center justify-center mb-6">
              <Route className="w-8 h-8 text-orange-600 dark:text-orange-400" />
            </div>
            <h3 className="text-xl font-semibold text-slate-900 dark:text-white mb-3">
              Trip Analytics
            </h3>
            <p className="text-slate-600 dark:text-slate-300">
              Analyze trip data with detailed metrics including distance, duration, speed, and route visualization
            </p>
          </div>
        </div>
      </div>

      {/* Stats Section */}
      <div className="container mx-auto px-4 py-16">
        <div className="bg-white dark:bg-slate-800 rounded-2xl shadow-xl p-12">
          <div className="grid md:grid-cols-3 gap-12 text-center">
            <div>
              <div className="text-4xl md:text-5xl font-bold text-slate-900 dark:text-white mb-2">
                Real-time
              </div>
              <div className="text-slate-600 dark:text-slate-300 text-lg">
                GPS Tracking
              </div>
            </div>
            <div>
              <div className="text-4xl md:text-5xl font-bold text-slate-900 dark:text-white mb-2">
                Complete
              </div>
              <div className="text-slate-600 dark:text-slate-300 text-lg">
                Fleet Visibility
              </div>
            </div>
            <div>
              <div className="text-4xl md:text-5xl font-bold text-slate-900 dark:text-white mb-2">
                Detailed
              </div>
              <div className="text-slate-600 dark:text-slate-300 text-lg">
                Trip Analytics
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Footer */}
      <footer className="container mx-auto px-4 py-8 text-center text-slate-600 dark:text-slate-400">
        <p>© 2024 Fleet Manager Dashboard. All rights reserved.</p>
      </footer>
    </div>
  );
}
