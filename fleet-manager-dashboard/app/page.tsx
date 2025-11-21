import Link from "next/link";
import { Truck, Users, MapPin, Route } from "lucide-react";

export default function Home() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-background to-muted">
      {/* Hero Section */}
      <div className="container mx-auto px-4 py-16 md:py-24">
        <div className="text-center max-w-4xl mx-auto">
          <h1 className="text-5xl md:text-6xl font-bold text-foreground mb-6">
            Fleet Manager Dashboard
          </h1>
          <p className="text-xl md:text-2xl text-muted-foreground mb-12">
            Comprehensive fleet management and real-time GPS tracking for your entire vehicle fleet
          </p>
          <div className="flex flex-col sm:flex-row gap-4 justify-center">
            <Link
              href="/dashboard"
              className="inline-flex items-center justify-center px-8 py-4 text-lg font-semibold text-white rounded-lg transition-colors shadow-lg hover:shadow-xl"
              style={{ backgroundColor: '#00A9CE' }}
            >
              Go to Dashboard
            </Link>
            <Link
              href="/login"
              className="inline-flex items-center justify-center px-8 py-4 text-lg font-semibold bg-card text-card-foreground border-2 rounded-lg hover:bg-accent hover:text-accent-foreground transition-colors shadow-md"
              style={{ borderColor: '#00A9CE' }}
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
          <div className="bg-card rounded-xl p-8 shadow-lg hover:shadow-xl transition-shadow border">
            <div className="w-14 h-14 bg-primary/10 rounded-lg flex items-center justify-center mb-6">
              <Truck className="w-8 h-8 text-primary" />
            </div>
            <h3 className="text-xl font-semibold text-card-foreground mb-3">
              Vehicle Management
            </h3>
            <p className="text-muted-foreground">
              Track and manage your entire fleet with detailed vehicle information, specifications, and assignment status
            </p>
          </div>

          {/* Driver Management */}
          <div className="bg-card rounded-xl p-8 shadow-lg hover:shadow-xl transition-shadow border">
            <div className="w-14 h-14 bg-accent/30 rounded-lg flex items-center justify-center mb-6">
              <Users className="w-8 h-8 text-accent-foreground" />
            </div>
            <h3 className="text-xl font-semibold text-card-foreground mb-3">
              Driver Management
            </h3>
            <p className="text-muted-foreground">
              Monitor driver activity, assignments, and performance with comprehensive driver profiles and tracking
            </p>
          </div>

          {/* GPS Tracking */}
          <div className="bg-card rounded-xl p-8 shadow-lg hover:shadow-xl transition-shadow border">
            <div className="w-14 h-14 bg-primary/10 rounded-lg flex items-center justify-center mb-6">
              <MapPin className="w-8 h-8 text-primary" />
            </div>
            <h3 className="text-xl font-semibold text-card-foreground mb-3">
              Real-time GPS Tracking
            </h3>
            <p className="text-muted-foreground">
              View live locations and historical GPS data with interactive maps and detailed tracking history
            </p>
          </div>

          {/* Trip Analytics */}
          <div className="bg-card rounded-xl p-8 shadow-lg hover:shadow-xl transition-shadow border">
            <div className="w-14 h-14 bg-accent/30 rounded-lg flex items-center justify-center mb-6">
              <Route className="w-8 h-8 text-accent-foreground" />
            </div>
            <h3 className="text-xl font-semibold text-card-foreground mb-3">
              Trip Analytics
            </h3>
            <p className="text-muted-foreground">
              Analyze trip data with detailed metrics including distance, duration, speed, and route visualization
            </p>
          </div>
        </div>
      </div>

      {/* Stats Section */}
      <div className="container mx-auto px-4 py-16">
        <div className="bg-card rounded-2xl shadow-xl p-12 border">
          <div className="grid md:grid-cols-3 gap-12 text-center">
            <div>
              <div className="text-4xl md:text-5xl font-bold text-primary mb-2">
                Real-time
              </div>
              <div className="text-muted-foreground text-lg">
                GPS Tracking
              </div>
            </div>
            <div>
              <div className="text-4xl md:text-5xl font-bold text-primary mb-2">
                Complete
              </div>
              <div className="text-muted-foreground text-lg">
                Fleet Visibility
              </div>
            </div>
            <div>
              <div className="text-4xl md:text-5xl font-bold text-primary mb-2">
                Detailed
              </div>
              <div className="text-muted-foreground text-lg">
                Trip Analytics
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Footer */}
      <footer className="container mx-auto px-4 py-8 text-center text-muted-foreground">
        <p>© 2024 Fleet Manager Dashboard. All rights reserved.</p>
      </footer>
    </div>
  );
}
