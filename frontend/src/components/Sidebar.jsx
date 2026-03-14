import React from 'react';
import { NavLink } from 'react-router-dom';
import { Map, Car, Bell, Clock } from 'lucide-react';

export default function Sidebar() {
  const routes = [
    { path: '/', name: 'Live Map Dashboard', icon: <Map size={20} /> },
    { path: '/vehicles', name: 'Fleet Vehicles', icon: <Car size={20} /> },
    { path: '/alerts', name: 'Alert Rules', icon: <Bell size={20} /> },
    { path: '/history', name: 'Violation History', icon: <Clock size={20} /> },
  ];

  return (
    <aside className="sidebar">
      <div className="sidebar-header">
        <Map size={24} /> GeoPulse
      </div>
      <nav className="nav-links">
        {routes.map((route) => (
          <NavLink
            key={route.path}
            to={route.path}
            className={({ isActive }) => `nav-item ${isActive ? 'active' : ''}`}
          >
            {route.icon}
            {route.name}
          </NavLink>
        ))}
      </nav>
      <div style={{ marginTop: 'auto', padding: '1rem', color: 'var(--text-muted)', fontSize: '0.8rem' }}>
        Geofencing Core Engine v1.0
      </div>
    </aside>
  );
}
