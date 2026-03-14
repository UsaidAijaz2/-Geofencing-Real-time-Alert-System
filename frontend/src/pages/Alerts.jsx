import React, { useEffect, useState } from 'react';
import { api } from '../utils/api';
import { toast } from 'react-toastify';
import { BellRing } from 'lucide-react';

export default function Alerts() {
  const [alerts, setAlerts] = useState([]);
  const [vehicles, setVehicles] = useState([]);
  const [geofences, setGeofences] = useState([]);
  
  const [form, setForm] = useState({ geofence_id: '', vehicle_id: '', event_type: 'entry' });

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [al, veh, geo] = await Promise.all([
        api.getAlerts(), api.getVehicles(), api.getGeofences()
      ]);
      setAlerts(al || []);
      setVehicles(veh || []);
      setGeofences(geo || []);
      
      if (geo?.length > 0) setForm(f => ({ ...f, geofence_id: geo[0].id }));
    } catch {
      toast.error('Failed to load system config data');
    }
  };

  const configure = async (e) => {
    e.preventDefault();
    try {
      if (!form.geofence_id) return toast.error('Geofence required');
      
      const payload = { ...form };
      if (!payload.vehicle_id) delete payload.vehicle_id; // Allow wildcard alerts if omitted

      await api.configureAlert(payload);
      toast.success('Alert Rule active!');
      loadData();
    } catch {
      toast.error('Failed to configure alert');
    }
  };

  return (
    <div className="page-container">
      <h1 className="page-title">Alert Configurations</h1>
      <p className="page-subtitle">Map vehicles to geographical boundaries to spawn WebSocket triggers.</p>

      <div className="grid-cols-2" style={{ gridTemplateColumns: '1fr 2fr' }}>
        
        {/* Rule Form */}
        <div className="glass-card">
          <h2 style={{ marginBottom: '1.5rem', display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
            <BellRing size={20} color="var(--primary)" /> New Alert Rule
          </h2>
          <form onSubmit={configure}>
            <div className="input-group">
              <label className="input-label">Target Geofence</label>
              <select required className="input-field" value={form.geofence_id} onChange={e => setForm({...form, geofence_id: e.target.value})}>
                <option value="" disabled>Select boundary...</option>
                {geofences.map(g => <option key={g.id} value={g.id}>{g.name}</option>)}
              </select>
            </div>
            
            <div className="input-group">
              <label className="input-label">Target Vehicle (Optional)</label>
              <select className="input-field" value={form.vehicle_id} onChange={e => setForm({...form, vehicle_id: e.target.value})}>
                <option value="">Any Vehicle (Wildcard)</option>
                {vehicles.map(v => <option key={v.id} value={v.id}>{v.vehicle_number} ({v.driver_name})</option>)}
              </select>
            </div>

            <div className="input-group">
              <label className="input-label">Trigger Condition</label>
              <select required className="input-field" value={form.event_type} onChange={e => setForm({...form, event_type: e.target.value})}>
                <option value="entry">On Entry</option>
                <option value="exit">On Exit</option>
                <option value="both">Both (Entry & Exit)</option>
              </select>
            </div>
            
            <button type="submit" className="btn btn-primary" style={{ width: '100%' }}>Activate Rule</button>
          </form>
        </div>

        {/* Directory Table */}
        <div className="glass-card" style={{ padding: 0, overflow: 'hidden' }}>
          <table className="data-table">
            <thead>
              <tr>
                <th>Watch Zone</th>
                <th>Target Asset</th>
                <th>Condition</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              {alerts.map(al => (
                <tr key={al.id}>
                  <td><strong>{al.geofence_name || al.geofence_id}</strong></td>
                  <td>{al.vehicle_number ? al.vehicle_number : <span style={{ color: 'var(--success)'}}>* All Vehicles</span>}</td>
                  <td>
                    <span className={`badge badge-${al.event_type === 'entry' ? 'danger' : (al.event_type === 'exit' ? 'warning' : 'info')}`}>
                      {al.event_type}
                    </span>
                  </td>
                  <td><span className="badge badge-success">Active</span></td>
                </tr>
              ))}
              {alerts.length === 0 && (
                <tr><td colSpan="4" style={{ textAlign: 'center', color: 'var(--text-muted)' }}>No alert rules currently active.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
