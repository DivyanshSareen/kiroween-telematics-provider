# Testing Guide - Fleet Management Platform

This guide provides step-by-step instructions for testing the Fleet Management & Telematics Platform.

---

## 🔗 Application Links

### Fleet Manager Dashboard
**URL**: https://fleet-manager-dashboard.vercel.app/

Use this application to:
- View fleet overview and statistics
- Manage vehicles and drivers
- Track real-time GPS locations
- View trip history and analytics

### Driver Trip Simulator
**URL**: https://driver-sim-dashboard.vercel.app/

Use this application to:
- Simulate driver trips
- Send GPS pings to the system
- Visualize routes on interactive maps
- Test end-to-end data flow

### API Documentation
**Postman Collection**: [View API Documentation](https://www.postman.com/martian-trinity-154020/workspace/kiroween/folder/16401766-6c1d462b-2ff0-4ee2-8773-d35d54b4fdd9?action=share&creator=16401766&ctx=documentation)

Use this to:
- Test backend API endpoints directly
- View request/response examples
- Understand API authentication flow
- Explore all available endpoints

**Note**: Backend services are hosted on Render's free tier and kept active with cron job pings. Initial requests may experience a brief cold start delay (~30 seconds).

---

## 🔑 Test Credentials

### Fleet Manager Account
```
Email: regional_manager@gmail.com
Password: Manager123!
```

**Role**: Fleet Manager  
**Permissions**: Full access to fleet management features

### Driver Accounts
```
Username: dwight
Password: Le3&FqhcNF9Y

Username: jim
Password: Oo9&wcrlezqO

Username: pam
Password: Ny3!Y#PnLt*a
```

**Role**: Driver  
**Permissions**: Access to trip simulation

