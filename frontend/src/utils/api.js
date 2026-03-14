const API_BASE = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

export const api = {
  // Geofences
  getGeofences: async (category = '') => {
    const url = category ? `${API_BASE}/geofences?category=${category}` : `${API_BASE}/geofences`;
    const res = await fetch(url, {
      headers: { 'ngrok-skip-browser-warning': 'true' }
    });
    if (!res.ok) throw new Error('Failed to fetch geofences');
    const data = await res.json();
    return data.geofences || (Array.isArray(data) ? data : []);
  },
  createGeofence: async (data) => {
    const res = await fetch(`${API_BASE}/geofences`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        'ngrok-skip-browser-warning': 'true'
      },
      body: JSON.stringify(data),
    });
    if (!res.ok) throw new Error('Failed to create geofence');
    return res.json();
  },

  // Vehicles
  getVehicles: async () => {
    const res = await fetch(`${API_BASE}/vehicles`, {
      headers: { 'ngrok-skip-browser-warning': 'true' }
    });
    if (!res.ok) throw new Error('Failed to fetch vehicles');
    const data = await res.json();
    return data.vehicles || (Array.isArray(data) ? data : []);
  },
  createVehicle: async (data) => {
    const res = await fetch(`${API_BASE}/vehicles`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        'ngrok-skip-browser-warning': 'true'
      },
      body: JSON.stringify(data),
    });
    if (!res.ok) throw new Error('Failed to register vehicle');
    return res.json();
  },
  getVehicleLocation: async (id) => {
    const res = await fetch(`${API_BASE}/vehicles/location/${id}`, {
      headers: { 'ngrok-skip-browser-warning': 'true' }
    });
    if (!res.ok) throw new Error('Failed to fetch vehicle location');
    return res.json();
  },
  updateLocation: async (data) => {
    const res = await fetch(`${API_BASE}/vehicles/location`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        'ngrok-skip-browser-warning': 'true'
      },
      body: JSON.stringify(data),
    });
    if (!res.ok) throw new Error('Failed to send location update');
    return res.json();
  },

  // Alerts
  getAlerts: async () => {
    const res = await fetch(`${API_BASE}/alerts`, {
      headers: { 'ngrok-skip-browser-warning': 'true' }
    });
    if (!res.ok) throw new Error('Failed to fetch alerts');
    const data = await res.json();
    return data.alerts || (Array.isArray(data) ? data : []);
  },
  configureAlert: async (data) => {
    const res = await fetch(`${API_BASE}/alerts/configure`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        'ngrok-skip-browser-warning': 'true'
      },
      body: JSON.stringify(data),
    });
    if (!res.ok) throw new Error('Failed to configure alert');
    return res.json();
  },

  // History
  getHistory: async ({ vehicle_id = '', geofence_id = '', limit = 50 } = {}) => {
    const query = new URLSearchParams({ limit });
    if (vehicle_id) query.append('vehicle_id', vehicle_id);
    if (geofence_id) query.append('geofence_id', geofence_id);
    const res = await fetch(`${API_BASE}/violations/history?${query}`, {
      headers: { 'ngrok-skip-browser-warning': 'true' }
    });
    if (!res.ok) throw new Error('Failed to fetch history');
    const data = await res.json();
    return data.history || data.violations || (Array.isArray(data) ? data : []);
  }
};
