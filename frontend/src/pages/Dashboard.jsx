import React, { useEffect, useState, useRef } from 'react';
import { MapContainer, TileLayer, Polygon, Marker, Popup, useMapEvents } from 'react-leaflet';
import { api } from '../utils/api';
import { toast } from 'react-toastify';
import L from 'leaflet';
import markerIcon2x from 'leaflet/dist/images/marker-icon-2x.png';
import markerIcon from 'leaflet/dist/images/marker-icon.png';
import markerShadow from 'leaflet/dist/images/marker-shadow.png';

// Fix standard leaflet icon issue in React
delete L.Icon.Default.prototype._getIconUrl;
L.Icon.Default.mergeOptions({
  iconRetinaUrl: markerIcon2x,
  iconUrl: markerIcon,
  shadowUrl: markerShadow,
});

function MapClickHandler({ setDrawingPoints, isDrawing, isSimulating, handlePing }) {
  useMapEvents({
    click(e) {
      if (isDrawing) {
        const { lat, lng } = e.latlng;
        setDrawingPoints(pts => [...pts, [lat, lng]]);
      } else if (isSimulating) {
        const { lat, lng } = e.latlng;
        handlePing(lat, lng);
      }
    },
  });
  return null;
}

export default function Dashboard() {
  const [geofences, setGeofences] = useState([]);
  const [vehicles, setVehicles] = useState([]);
  
  const [isDrawing, setIsDrawing] = useState(false);
  const [drawingPoints, setDrawingPoints] = useState([]);
  const [newName, setNewName] = useState('');

  const [simVehicleId, setSimVehicleId] = useState('');
  
  // Center roughly around SF, adjust based on your tests
  const center = [37.7749, -122.4194]; 

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [fencesRes, vehRes] = await Promise.all([
        api.getGeofences().catch(() => []),
        api.getVehicles().catch(() => [])
      ]);
      setGeofences(fencesRes);
      
      // Fetch locations for each vehicle
      const vehWithLocs = await Promise.all(
        vehRes.map(async (v) => {
          try {
            const locRes = await api.getVehicleLocation(v.id);
            return { ...v, location: locRes.current_location };
          } catch {
            return { ...v, location: null };
          }
        })
      );
      
      setVehicles(vehWithLocs);
      if (vehWithLocs.length > 0) setSimVehicleId(vehWithLocs[0].id);
    } catch (err) {
      toast.error('Could not load dashboard data');
    }
  };

  const startDrawing = () => {
    setIsDrawing(true);
    setDrawingPoints([]);
    setNewName('');
    toast.info('Click on the map to draw polygon points');
  };

  const finishDrawing = async () => {
    if (drawingPoints.length < 3) {
      toast.error('Need at least 3 points to form a polygon');
      return;
    }
    // Close the loop
    const closedPoints = [...drawingPoints, drawingPoints[0]];
    
    try {
      await api.createGeofence({
        name: newName || 'New Custom Zone',
        category: 'restricted_zone',
        description: 'Drawn from dashboard',
        coordinates: closedPoints
      });
      toast.success('Geofence Created!');
      setIsDrawing(false);
      setDrawingPoints([]);
      loadData();
    } catch (err) {
      toast.error('Failed to create geofence');
    }
  };

  const handlePing = async (lat, lng) => {
    if (!simVehicleId) return toast.error('No vehicle selected');
    try {
      const res = await api.updateLocation({
        vehicle_id: simVehicleId,
        latitude: lat,
        longitude: lng,
        timestamp: new Date().toISOString()
      });
      toast.success(`Vehicle pinged! (Currently in ${res.current_geofences?.length || 0} zones)`);
      
      // Immediate local update for snappy UI
      setVehicles(prev => prev.map(v => 
        v.id === simVehicleId 
          ? { ...v, location: { latitude: lat, longitude: lng } } 
          : v
      ));
    } catch (err) {
      toast.error('Failed to send location update');
    }
  };

  return (
    <div style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      
      {/* Top Header / Map Controls */}
      <div style={{ padding: '1.5rem', borderBottom: '1px solid var(--border-color)', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <h1 className="page-title">Live Map Dashboard</h1>
          <p className="page-subtitle" style={{marginBottom: 0}}>Interactive geofencing and real-time visualization.</p>
        </div>
        
        <div style={{ display: 'flex', gap: '1rem', alignItems: 'center' }}>
          
          {/* Simulation Controls */}
          {!isDrawing && vehicles.length > 0 && (
            <div style={{ display: 'flex', gap: '0.5rem', alignItems: 'center', background: 'rgba(255,255,255,0.05)', padding: '0.25rem 0.5rem', borderRadius: '8px' }}>
              <span style={{ fontSize: '0.8rem', color: 'var(--text-muted)' }}>Ping Asset:</span>
              <select className="input-field" style={{ padding: '0.4rem', width: '120px' }} value={simVehicleId} onChange={e => setSimVehicleId(e.target.value)}>
                {vehicles.map(v => <option key={v.id} value={v.id}>{v.vehicle_number}</option>)}
              </select>
            </div>
          )}

          {/* Polygon Controls */}
          {isDrawing ? (
            <div style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
              <input 
                className="input-field" 
                placeholder="Zone Name..." 
                value={newName} 
                onChange={e => setNewName(e.target.value)}
                style={{ width: '150px' }}
              />
              <button className="btn btn-primary" onClick={finishDrawing}>Save Zone</button>
              <button className="btn btn-outline" onClick={() => setIsDrawing(false)}>Cancel</button>
            </div>
          ) : (
            <button className="btn btn-primary" onClick={startDrawing}>+ Draw Geofence</button>
          )}
        </div>
      </div>

      {/* Map View */}
      <div style={{ flex: 1, position: 'relative' }}>
        <MapContainer center={center} zoom={13} style={{ height: '100%', width: '100%', background: '#0f172a' }}>
          <TileLayer
            attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
            url="https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png"
          />
          <MapClickHandler isDrawing={isDrawing} isSimulating={!isDrawing && simVehicleId} handlePing={handlePing} setDrawingPoints={setDrawingPoints} />
          
          {/* Render Active Geofences */}
          {geofences.map(fence => (
            <Polygon 
              key={fence.id} 
              positions={fence.coordinates}
              pathOptions={{ 
                color: fence.category === 'restricted_zone' ? '#ef4444' : '#3b82f6',
                fillOpacity: 0.2,
                weight: 2
              }}
              eventHandlers={{
                click: (e) => {
                  if (!isDrawing && simVehicleId) {
                    handlePing(e.latlng.lat, e.latlng.lng);
                  }
                },
              }}
            >
              <Popup>
                <strong>{fence.name}</strong><br/>
                Category: <i>{fence.category}</i>
              </Popup>
            </Polygon>
          ))}

          {/* Render Active Vehicles */}
          {vehicles.map(vehicle => vehicle.location && (
            <Marker 
              key={vehicle.id} 
              position={[vehicle.location.latitude, vehicle.location.longitude]}
            >
              <Popup>
                <strong>{vehicle.vehicle_number}</strong><br/>
                Driver: {vehicle.driver_name || 'N/A'}<br/>
                Type: {vehicle.vehicle_type}
              </Popup>
            </Marker>
          ))}

          {/* Render Active Draw Buffer */}
          {isDrawing && drawingPoints.length > 0 && (
            <Polygon 
              positions={drawingPoints} 
              pathOptions={{ color: '#f59e0b', dashArray: '5, 5', fillOpacity: 0.4 }} 
            />
          )}
        </MapContainer>
      </div>
      
    </div>
  );
}
