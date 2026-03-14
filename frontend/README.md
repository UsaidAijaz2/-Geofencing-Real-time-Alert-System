# Geofencing Live Map Dashboard (Frontend)

This is the official interactive frontend for the Real-Time Geofencing Platform. Built natively with React 18, Vite, and Leaflet Maps, it connects directly to the high-performance Go backend to manage geographical boundaries, vehicle fleets, and provide instant WebSocket alerts the moment a boundary is breached.

## ✨ Core Functionality

1. **Interactive Global Map (`Dashboard.jsx`)**
   - Renders a live Leaflet map styled over smooth dark-mode tiles.
   - **Draw Geofences:** Using the `+ Draw Geofence` action, administrators can drop points on the map to mathematically define a closed polygon. This data is converted behind the scenes to PostGIS SQL parameters.
   - **Simulate Pings:** Administrators can select an active truck/asset from a dropdown UI element on the map, and physically click anywhere to dispatch an automatic GPS ping (`POST /vehicles/location`) simulating vehicle movement.

2. **Always-On Alert Engine (`useAlertSocket.js`)**
   - The application automatically establishes a persistent, active TCP connection to `ws://localhost:8080/ws/alerts` the moment it opens.
   - If a backend worker detects a geospatial violation matching a known database Config Rule, a stunning UI toast notification will immediately sweep across the frontend screen without requiring any browser refresh!

3. **Fleet Hub (`Vehicles.jsx`)**
   - Register new assets and drivers.
   - View currently active fleet configurations.

4. **Alert Configuration Hub (`Alerts.jsx`)**
   - Form connections between specific Vehicles and specific Grid Zones.
   - Define exact parameters (e.g. "Only trigger alarm on Entry, not Exit").

5. **Historical Ledger (`History.jsx`)**
   - A paginated, filterable grid rendering the permanent database audit log of every entry and exit event the backend engine has ever fired.

---

## 🚀 How to Run the Frontend Locally

This frontend is designed to strictly connect to the Go API running on `localhost:8080`. 

**Make sure you have stood up the entire Backend Docker Cluster first!**

### Step 1: Install Dependencies
Ensure you are running Node.js 18+. From inside this folder (`/frontend`), pull the necessary UI libraries:
```bash
npm install
```

### Step 2: Spin up the Vite Engine
Launch the lightning-fast Vite development server:
```bash
npm run dev
```

### Step 3: Open the Dashboard
Your terminal will output a local network address, usually:
👉 **[http://localhost:5173](http://localhost:5173)**

Open that URL in your browser.

---

## 🎨 Design Philosophy
The entire application was built using a custom **Vanilla CSS** (`src/index.css`) framework relying on CSS Variables and modern flex-box layouts. No heavy Bootstrap or Tailwind CSS dependencies were utilized. 

The aesthetic is specifically customized for a **Premium Glassmorphism Dark Mode**, giving operators a clear, low-glare visual of their geographical boundaries late at night!
