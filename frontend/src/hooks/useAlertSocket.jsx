import { useEffect, useState } from 'react';
import { toast } from 'react-toastify';

export function useAlertSocket() {
  const [alerts, setAlerts] = useState([]);
  const [isConnected, setIsConnected] = useState(false);

  useEffect(() => {
    const apiBase = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';
    const wsProtocol = apiBase.startsWith('https') ? 'wss' : 'ws';
    const wsHost = apiBase.replace(/^https?:\/\//, '');
    const wsUrl = `${wsProtocol}://${wsHost}/ws/alerts`;

    const ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      console.log('Connected to Alert WebSocket');
      setIsConnected(true);
    };

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        console.log('Incoming Real-time Alert:', data);
        
        // Add to history
        setAlerts((prev) => [data, ...prev].slice(0, 50)); 
        
        // Fire rich visual Toast Notification
        toast.error(
          <div>
            <strong>🚨 {data.event_type.toUpperCase()} ALERT</strong>
            <div style={{ fontSize: '0.9em', marginTop: '4px' }}>
              Vehicle: <b>{data.vehicle.vehicle_number}</b><br/>
              Geofence: <b>{data.geofence.name}</b>
            </div>
          </div>, 
          {
            icon: false,
            style: { background: 'rgba(220, 38, 38, 0.9)', color: '#fff' }
          }
        );

      } catch (err) {
        console.error('Failed to parse WS message', err);
      }
    };

    ws.onclose = () => {
      console.log('Disconnected from Alert WebSocket');
      setIsConnected(false);
      // Optional: Logic to automatically reconnect after timeout
    };

    ws.onerror = (error) => {
      console.error('WebSocket Error:', error);
    };

    return () => {
      ws.close();
    };
  }, []);

  return { alerts, isConnected };
}
