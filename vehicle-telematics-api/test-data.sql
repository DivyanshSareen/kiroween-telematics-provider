-- Insert test data for vehicle telematics API testing
-- Using large random-like IDs for all entities

-- Insert fleets
INSERT INTO fleets (id, name) VALUES 
(50001, 'Downtown Delivery Fleet'),
(50002, 'Express Logistics Fleet');

-- Insert users (drivers)
INSERT INTO users (id, fleet_id, name, role) VALUES 
(67890, 50001, 'John Smith', 'driver'),
(67891, 50001, 'Jane Doe', 'driver'),
(67892, 50002, 'Mike Johnson', 'driver');

-- Insert vehicles
INSERT INTO vehicles (id, fleet_id, user_id, name, make, model, year, vin) VALUES 
(12345, 50001, 67890, 'Truck-01', 'Ford', 'F-150', 2022, '1FTFW1E84MFA12345'),
(12346, 50001, 67891, 'Van-02', 'Mercedes', 'Sprinter', 2023, 'WD3PE8CC5N5123456'),
(12347, 50002, 67892, 'Truck-03', 'Chevrolet', 'Silverado', 2021, '1GCUYDED5MZ123456');

-- Verify data
SELECT 'Fleets:' as table_name, COUNT(*) as count FROM fleets
UNION ALL
SELECT 'Users:', COUNT(*) FROM users
UNION ALL
SELECT 'Vehicles:', COUNT(*) FROM vehicles;
