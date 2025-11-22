# Fleet Management & Telematics Platform

**Kiroween Hackathon Submission**

A comprehensive fleet management system with real-time GPS tracking, trip analytics, and driver simulation capabilities. Built with microservices architecture and modern web technologies.
<img width="1878" height="760" alt="image" src="https://github.com/user-attachments/assets/72090d4a-8fb1-4377-8907-e7c6421b4128" />

---

## 🎯 Overview

This platform provides end-to-end fleet management capabilities including vehicle tracking, driver management, trip insights, and real-time telematics data processing. The system is designed with a microservices architecture for scalability and maintainability.

## 🏗️ System Architecture

```mermaid
graph TB
    subgraph "Frontend Applications"
        FM[Fleet Manager Dashboard<br/>Next.js]
        DS[Driver Trip Simulator<br/>Next.js]
    end
    
    subgraph "Backend Services"
        AUTH[Fleet Auth Service<br/>Go]
        TELEM[Vehicle Telematics API<br/>Go]
        DASH[Fleet Dashboard API<br/>Go]
        INSIGHTS[Trip Insights Service<br/>Go]
    end
    
    subgraph "Data Layer"
        DB[(Supabase PostgreSQL)]
    end
    
    FM -->|Authentication| AUTH
    FM -->|Fleet Data| DASH
    FM -->|GPS Tracking| DASH
    
    DS -->|Authentication| AUTH
    DS -->|Send GPS Pings| TELEM
    
    AUTH -->|User Management| DB
    TELEM -->|Store GPS Data| DB
    DASH -->|Query Fleet Data| DB
    INSIGHTS -->|Process Trips| DB
    
    TELEM -.->|Triggers| INSIGHTS
    INSIGHTS -->|Trip Analytics| DB
    DASH -->|Read Trip Data| DB
    
    style FM fill:#4CAF50
    style DS fill:#4CAF50
    style AUTH fill:#2196F3
    style TELEM fill:#2196F3
    style DASH fill:#2196F3
    style INSIGHTS fill:#2196F3
    style DB fill:#FF9800
```

---

## 🚀 Live Deployments

### Frontend Applications
- **Fleet Manager Dashboard**: [https://fleet-manager-dashboard.vercel.app/](https://fleet-manager-dashboard.vercel.app/)
- **Driver Trip Simulator**: [https://driver-sim-dashboard.vercel.app/](https://driver-sim-dashboard.vercel.app/)

### Backend Services (Deployed on Render - Free Tier)
- **Fleet Auth Service**: [https://fleet-auth-service.onrender.com](https://fleet-auth-service.onrender.com) - Authentication & User Management
- **Vehicle Telematics API**: [https://vehicle-telematics-api.onrender.com](https://vehicle-telematics-api.onrender.com) - GPS Data Ingestion
- **Fleet Dashboard API**: [https://fleet-dashboard-api.onrender.com](https://fleet-dashboard-api.onrender.com) - Fleet Management Operations
- **Trip Insights Service**: [https://insight-generator-service.onrender.com](https://insight-generator-service.onrender.com) - Trip Analytics & Processing

**Note**: Services are hosted on Render's free tier and kept active with cron job pings to prevent cold starts.

### Database
- **Supabase PostgreSQL** - Centralized data storage

### API Documentation
- **Postman Collection**: [View API Documentation](https://www.postman.com/martian-trinity-154020/workspace/kiroween/folder/16401766-6c1d462b-2ff0-4ee2-8773-d35d54b4fdd9?action=share&creator=16401766&ctx=documentation)

---

## 🔑 Demo Credentials

### Fleet Manager Account
```
Email: regional_manager@gmail.com
Password: Manager123!
```

### Driver Accounts
```
Username: dwight
Password: Le3&FqhcNF9Y

Username: jim
Password: Oo9&wcrlezqO

Username: pam
Password: Ny3!Y#PnLt*a
```

---

## 📦 Components

### Backend Services

#### 1. Fleet Auth Service
**Technology**: Go (Golang)  
**Purpose**: Centralized authentication and user management

**Features**:
- JWT-based authentication
- Role-based access control (Fleet Manager, Driver)
- User registration and login
- Token validation and refresh
- Audit logging

**Key Endpoints**:
- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User authentication
- `POST /api/auth/validate` - Token validation
- `GET /api/users` - User management

---

#### 2. Vehicle Telematics API
**Technology**: Go (Golang)  
**Purpose**: High-throughput GPS data ingestion

**Features**:
- Real-time GPS ping ingestion
- Batch processing support
- Vehicle location tracking
- Optimized for high-volume writes
- Authentication middleware

**Key Endpoints**:
- `POST /api/gps/ping` - Submit GPS location
- `POST /api/gps/batch` - Batch GPS submissions
- `GET /api/health` - Service health check

---

#### 3. Fleet Dashboard API
**Technology**: Go (Golang)  
**Purpose**: Fleet management and data retrieval

**Features**:
- Vehicle management
- Driver management
- Trip history and details
- Real-time GPS tracking
- Fleet overview and statistics
- Pagination support

**Key Endpoints**:
- `GET /api/vehicles` - List vehicles
- `GET /api/drivers` - List drivers
- `GET /api/trips` - List trips
- `GET /api/gps/tracking/:vehicleId` - Real-time tracking
- `GET /api/fleet/overview` - Fleet statistics

---

#### 4. Trip Insights Service
**Technology**: Go (Golang)  
**Purpose**: Trip detection and analytics

**Features**:
- Automatic trip detection from GPS data
- Distance calculation
- Duration tracking
- Route reconstruction
- Trip metrics and insights

**Capabilities**:
- Processes GPS pings to identify trip boundaries
- Calculates trip distance using geospatial algorithms
- Generates trip summaries and analytics
- Stores processed trip data for dashboard consumption

---

### Frontend Applications

#### 1. Fleet Manager Dashboard
**Technology**: Next.js, React, Tailwind CSS, Leaflet Maps  
**Purpose**: Fleet management interface for managers

**Features**:
- Fleet overview with real-time statistics
- Vehicle management and tracking
- Driver management
- Trip history and details
- Interactive maps with route visualization
- Real-time GPS tracking
- Date range filtering
- Responsive design

**Key Pages**:
- Dashboard overview
- Vehicles list and details
- Drivers list and details
- Trips list and details
- Real-time driver tracking

---

#### 2. Driver Trip Simulator
**Technology**: Next.js, React, Tailwind CSS, Leaflet Maps  
**Purpose**: Simulate driver trips for testing and demonstration

**Features**:
- Driver authentication
- Pre-defined trip routes
- Real-time trip simulation
- GPS ping transmission
- Interactive map visualization
- Trip playback controls
- Speed adjustment

**Capabilities**:
- Simulates realistic driving patterns
- Sends GPS pings to Telematics API
- Visualizes route on interactive map
- Demonstrates end-to-end data flow

---

## 🗄️ Database Schema

**Platform**: Supabase (PostgreSQL 15 with PostGIS)

The database schema includes 7 main tables for managing fleets, users, vehicles, GPS data, trips, and audit logs. The schema supports multi-tenant architecture with fleet isolation, geospatial data for route tracking, and optimized indexes for high-performance queries.

📄 **[View init.sql](init.sql)** - Complete database initialization script to recreate the schema anywhere

---

## 🛠️ Technology Stack

### Backend
- **Language**: Go (Golang)
- **Framework**: Gorilla Mux (HTTP router)
- **Database**: PostgreSQL (Supabase)
- **Authentication**: JWT
- **Deployment**: Render (Free Tier with cron job keep-alive)

### Frontend
- **Framework**: Next.js 14
- **UI Library**: React
- **Component Library**: shadcn/ui
- **Styling**: Tailwind CSS
- **Maps**: Leaflet.js
- **Deployment**: Vercel

### Infrastructure
- **Database**: Supabase
- **Backend Hosting**: Render
- **Frontend Hosting**: Vercel
- **Version Control**: Git

---

## 🔄 Data Flow

1. **Driver Authentication**: Driver logs in via Driver Simulator → Fleet Auth Service validates credentials
2. **Trip Simulation**: Driver starts trip → Simulator sends GPS pings → Vehicle Telematics API stores data
3. **Trip Processing**: Trip Insights Service detects trip patterns → Calculates metrics → Stores trip records
4. **Fleet Monitoring**: Fleet Manager views dashboard → Fleet Dashboard API retrieves data → Displays on UI
5. **Real-time Tracking**: Manager tracks driver → Dashboard polls GPS data → Updates map in real-time

---

## 🚦 Getting Started

### Prerequisites
- Go 1.21+
- Node.js 18+
- PostgreSQL (or Supabase account)
- Render account (for backend deployment)
- Vercel account (for frontend deployment)

### Local Development

#### Backend Services
```bash
# Clone repository
git clone <repository-url>
cd kiroween-telematics-provider

# Set up environment variables
cp fleet-auth-service/.env.example fleet-auth-service/.env
cp vehicle-telematics-api/.env.example vehicle-telematics-api/.env
cp fleet-dashboard-api/.env.example fleet-dashboard-api/.env
cp trip-insights-service/.env.example trip-insights-service/.env

# Run Fleet Auth Service
cd fleet-auth-service
go mod download
go run cmd/server/main.go

# Run Vehicle Telematics API
cd vehicle-telematics-api
go mod download
go run cmd/server/main.go

# Run Fleet Dashboard API
cd fleet-dashboard-api
go mod download
go run cmd/server/main.go

# Run Trip Insights Service
cd trip-insights-service
go mod download
go run cmd/server/main.go
```

#### Frontend Applications
```bash
# Fleet Manager Dashboard
cd fleet-manager-dashboard
npm install
cp .env.example .env.local
npm run dev

# Driver Trip Simulator
cd driver-trip-simulator
npm install
cp .env.example .env.local
npm run dev
```

---

## 📊 Features Showcase

### Real-time GPS Tracking
Track vehicles in real-time with live map updates showing current location and route history.

### Trip Analytics
Automatic trip detection with detailed metrics including distance, duration, and route visualization.

### Fleet Management
Comprehensive vehicle and driver management with detailed profiles and activity history.

### Driver Simulation
Realistic trip simulation for testing and demonstration purposes with multiple pre-defined routes.

---

## 🎓 Project Highlights

- **Microservices Architecture**: Scalable, maintainable service separation
- **Real-time Processing**: High-throughput GPS data ingestion and processing
- **Modern Tech Stack**: Go backend services with Next.js frontends
- **Cloud Native**: Deployed on Render and Vercel with cost-effective free tier hosting
- **Comprehensive Features**: End-to-end fleet management capabilities
- **Interactive UI**: Real-time maps and responsive design
- **API Documentation**: Complete Postman collection for easy testing and integration

---

## 📝 License

MIT License - see [LICENSE](LICENSE) file for details

---

## 👥 Team

**Divyansh Sareen** - Full Stack Developer

---

## 🙏 Acknowledgments

Built for the Kiroween Hackathon using Kiro AI-assisted development.

---

**Note**: This is a demonstration project built for the Kiroween Hackathon. For production use, additional security hardening, monitoring, and scaling considerations would be required.
