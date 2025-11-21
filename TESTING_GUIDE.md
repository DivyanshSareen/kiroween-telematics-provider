# Testing Guide - Fleet Management Platform

This guide provides step-by-step instructions for testing the Fleet Management & Telematics Platform.

---

## 🔗 Application Links

### Fleet Manager Dashboard
**URL**: https://vercel.com/divyanshsareen1s-projects/kiroween-telematics-provider

Use this application to:
- View fleet overview and statistics
- Manage vehicles and drivers
- Track real-time GPS locations
- View trip history and analytics

### Driver Trip Simulator
**URL**: https://vercel.com/divyanshsareen1s-projects/driver-dashboard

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
Email: [TO BE ADDED]
Password: [TO BE ADDED]
```

**Role**: Fleet Manager  
**Permissions**: Full access to fleet management features

### Driver Account
```
Email: [TO BE ADDED]
Password: [TO BE ADDED]
```

**Role**: Driver  
**Permissions**: Access to trip simulation and personal trip history

---

## 🧪 Testing Scenarios

### Scenario 1: Fleet Manager - View Dashboard
1. Navigate to the Fleet Manager Dashboard
2. Log in using the Fleet Manager credentials
3. Verify the dashboard displays:
   - Total number of vehicles
   - Total number of drivers
   - Active trips count
   - Recent trip statistics

### Scenario 2: Fleet Manager - View Vehicles
1. From the dashboard, navigate to the Vehicles page
2. Verify the list of all vehicles is displayed
3. Click on a vehicle to view details
4. Verify vehicle information includes:
   - Vehicle ID and registration
   - Assigned driver
   - Current status
   - Recent trip history

### Scenario 3: Fleet Manager - View Drivers
1. Navigate to the Drivers page
2. Verify the list of all drivers is displayed
3. Click on a driver to view details
4. Verify driver information includes:
   - Driver name and contact
   - Assigned vehicle
   - Trip history
   - Performance metrics

### Scenario 4: Fleet Manager - View Trip History
1. Navigate to the Trips page
2. Verify the list of all trips is displayed with:
   - Trip date and time
   - Driver and vehicle information
   - Distance traveled
   - Duration
3. Click on a trip to view detailed route on map
4. Verify the route visualization shows:
   - Start and end points
   - Complete route path
   - GPS ping markers

### Scenario 5: Fleet Manager - Real-time Tracking
1. Navigate to the Real-time Tracking page
2. Select a vehicle from the dropdown
3. Verify the map displays:
   - Current vehicle location
   - Recent GPS pings
   - Movement trail
4. Observe real-time updates as new GPS data arrives

### Scenario 6: Driver - Simulate Trip
1. Navigate to the Driver Trip Simulator
2. Log in using the Driver credentials
3. Select a pre-defined route from the available options
4. Click "Start Trip" to begin simulation
5. Observe:
   - GPS pings being sent in real-time
   - Route visualization on the map
   - Trip progress indicators
6. Adjust simulation speed if needed
7. Click "End Trip" to complete the simulation

### Scenario 7: End-to-End Flow
1. **Driver Side**: Start a trip simulation using the Driver Simulator
2. **Fleet Manager Side**: Open the Real-time Tracking page
3. **Verify**: The Fleet Manager can see the driver's location updating in real-time
4. **Driver Side**: Complete the trip
5. **Fleet Manager Side**: Navigate to Trips page
6. **Verify**: The completed trip appears in the trip history with:
   - Correct distance calculation
   - Accurate duration
   - Complete route visualization

---

## 🐛 Known Issues / Limitations

[Add any known issues or limitations here]

---

## 📊 Expected Results

### GPS Data Flow
- GPS pings should be received within 1-2 seconds
- Real-time tracking should update every 5-10 seconds
- Trip detection should occur automatically after trip completion

### Trip Analytics
- Distance calculations should be accurate within 5%
- Trip duration should match simulation time
- Route visualization should show complete path

### Performance
- Dashboard should load within 2-3 seconds
- Map rendering should be smooth with no lag
- API responses should be under 500ms

---

## 🆘 Troubleshooting

### Issue: Cannot log in
- Verify credentials are entered correctly
- Check if backend services are running (may need 30s to wake from cold start on Render free tier)
- Clear browser cache and cookies
- Wait a moment and try again if services were sleeping

### Issue: GPS data not updating
- Verify Driver Simulator is sending pings
- Check network connectivity
- Refresh the Fleet Manager Dashboard
- Backend services may need time to wake up from cold start

### Issue: Trip not appearing in history
- Wait 30-60 seconds for trip processing
- Verify trip was completed (not just started)
- Check Trip Insights Service is running

### Issue: Map not loading
- Check browser console for errors
- Verify internet connection
- Try a different browser

---

## 📝 Feedback

If you encounter any issues or have suggestions, please document:
- Steps to reproduce
- Expected behavior
- Actual behavior
- Screenshots (if applicable)
- Browser and device information

---

**Last Updated**: [Date]
