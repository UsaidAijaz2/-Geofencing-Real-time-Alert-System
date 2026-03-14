import React, { useEffect, useState } from 'react';
import { api } from '../utils/api';
import { toast } from 'react-toastify';
import { Clock } from 'lucide-react';
import { format } from 'date-fns';

export default function History() {
  const [history, setHistory] = useState([]);
  const [loading, setLoading] = useState(false);
  const [filters, setFilters] = useState({ vehicle_id: '', geofence_id: '', limit: 50 });
  
  const [vehicles, setVehicles] = useState([]);
  const [geofences, setGeofences] = useState([]);

  useEffect(() => {
    // Load filter options
    api.getVehicles().then(setVehicles).catch(() => {});
    api.getGeofences().then(setGeofences).catch(() => {});
    loadHistory();
  }, [filters]);

  const loadHistory = async () => {
    setLoading(true);
    try {
      const data = await api.getHistory(filters);
      setHistory(data || []);
    } catch {
      toast.error('Failed to load history');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="page-container" style={{ maxWidth: '1400px' }}>
      <h1 className="page-title">Violation History</h1>
      <p className="page-subtitle">Immutable audit log of all geographical entry/exit events triggered by the Worker engine.</p>
      
      <div className="glass-card" style={{ marginBottom: '1.5rem', display: 'flex', gap: '1rem', alignItems: 'end' }}>
        <div style={{ flex: 1 }}>
          <label className="input-label">Filter by Vehicle</label>
          <select className="input-field" value={filters.vehicle_id} onChange={e => setFilters({...filters, vehicle_id: e.target.value})}>
            <option value="">All Vehicles</option>
            {vehicles.map(v => <option key={v.id} value={v.id}>{v.vehicle_number}</option>)}
          </select>
        </div>
        <div style={{ flex: 1 }}>
          <label className="input-label">Filter by Geofence</label>
          <select className="input-field" value={filters.geofence_id} onChange={e => setFilters({...filters, geofence_id: e.target.value})}>
            <option value="">All Zones</option>
            {geofences.map(g => <option key={g.id} value={g.id}>{g.name}</option>)}
          </select>
        </div>
        <div>
          <button className="btn btn-outline" onClick={() => setFilters({ vehicle_id: '', geofence_id: '', limit: 50 })}>Clear Filters</button>
        </div>
      </div>

      <div className="glass-card" style={{ padding: 0, overflow: 'hidden' }}>
        <table className="data-table">
          <thead>
            <tr>
              <th>Timestamp</th>
              <th>Asset Identifier</th>
              <th>Event</th>
              <th>Boundary Zone</th>
              <th>Coordinates</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr><td colSpan="5" style={{ textAlign: 'center', padding: '2rem' }}>Processing historical ledger...</td></tr>
            ) : history.length === 0 ? (
              <tr><td colSpan="5" style={{ textAlign: 'center', padding: '2rem', color: 'var(--text-muted)' }}>No historical violations found matching criteria.</td></tr>
            ) : (
              history.map(record => (
                <tr key={record.id}>
                  <td style={{ color: 'var(--text-muted)' }}>
                    {format(new Date(record.timestamp), 'MMM dd, HH:mm:ss')}
                  </td>
                  <td><strong>{record.vehicle_number || record.vehicle_id}</strong></td>
                  <td>
                    <span className={`badge badge-${record.event_type === 'entry' ? 'danger' : 'warning'}`}>
                      {record.event_type}
                    </span>
                  </td>
                  <td>{record.geofence_name || record.geofence_id}</td>
                  <td style={{ fontSize: '0.85em', fontFamily: 'monospace', color: 'var(--text-muted)' }}>
                    [{record.latitude.toFixed(4)}, {record.longitude.toFixed(4)}]
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
