import React, { useEffect, useState } from 'react';
import { api } from '../utils/api';
import { toast } from 'react-toastify';
import { Truck } from 'lucide-react';

export default function Vehicles() {
  const [vehicles, setVehicles] = useState([]);
  const [form, setForm] = useState({ vehicle_number: '', driver_name: '', vehicle_type: 'truck', phone: '' });

  useEffect(() => { loadVehicles(); }, []);

  const loadVehicles = async () => {
    try {
      const data = await api.getVehicles();
      setVehicles(data || []);
    } catch {
      toast.error('Failed to load vehicles');
    }
  };

  const register = async (e) => {
    e.preventDefault();
    try {
      await api.createVehicle(form);
      toast.success('Vehicle registered!');
      setForm({ vehicle_number: '', driver_name: '', vehicle_type: 'truck', phone: '' });
      loadVehicles();
    } catch {
      toast.error('Failed to register vehicle');
    }
  };

  return (
    <div className="page-container">
      <h1 className="page-title">Fleet Vehicles</h1>
      <p className="page-subtitle">Manage registered assets running on the geofence engine.</p>
      
      <div className="grid-cols-2" style={{ gridTemplateColumns: '1fr 2fr' }}>
        
        {/* Registration Form */}
        <div className="glass-card">
          <h2 style={{ marginBottom: '1.5rem', display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
            <Truck size={20} color="var(--primary)" /> Register Asset
          </h2>
          <form onSubmit={register}>
            <div className="input-group">
              <label className="input-label">Vehicle Number (Plate)</label>
              <input required className="input-field" value={form.vehicle_number} onChange={e => setForm({...form, vehicle_number: e.target.value})} placeholder="e.g. TRK-01" />
            </div>
            <div className="input-group">
              <label className="input-label">Driver Name</label>
              <input required className="input-field" value={form.driver_name} onChange={e => setForm({...form, driver_name: e.target.value})} placeholder="e.g. John Doe" />
            </div>
            <div className="input-group">
              <label className="input-label">Asset Type</label>
              <select className="input-field" value={form.vehicle_type} onChange={e => setForm({...form, vehicle_type: e.target.value})}>
                <option value="truck">Heavy Truck</option>
                <option value="van">Delivery Van</option>
                <option value="car">Scout Car</option>
              </select>
            </div>
            <div className="input-group">
              <label className="input-label">Driver Phone</label>
              <input className="input-field" value={form.phone} onChange={e => setForm({...form, phone: e.target.value})} placeholder="555-0100" />
            </div>
            <button type="submit" className="btn btn-primary" style={{ width: '100%' }}>Register Vehicle</button>
          </form>
        </div>

        {/* Directory Table */}
        <div className="glass-card" style={{ padding: 0, overflow: 'hidden' }}>
          <table className="data-table">
            <thead>
              <tr>
                <th>Identifier</th>
                <th>Driver</th>
                <th>Type</th>
                <th>Contact</th>
              </tr>
            </thead>
            <tbody>
              {vehicles.map(v => (
                <tr key={v.id}>
                  <td><strong>{v.vehicle_number}</strong></td>
                  <td>{v.driver_name}</td>
                  <td style={{ textTransform: 'capitalize' }}>{v.vehicle_type}</td>
                  <td>{v.phone || 'N/A'}</td>
                </tr>
              ))}
              {vehicles.length === 0 && (
                <tr><td colSpan="4" style={{ textAlign: 'center', color: 'var(--text-muted)' }}>No vehicles registered yet.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
