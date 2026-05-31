// frontend/src/components/TransferPanel.jsx
// Panel Transfer Kepemilikan Suku Cadang
// Anggota 4: Siti Nuraini (21101004)

import { useState } from 'react';
import { transferAsset } from '../services/api';

const STATUS_OPTIONS = [
  { value: 'IN_TRANSIT', label: '🚚 IN_TRANSIT — Dalam Pengiriman' },
  { value: 'DELIVERED',  label: '📦 DELIVERED — Diterima di Gudang' },
  { value: 'INSTALLED',  label: '🔧 INSTALLED — Terpasang di Kendaraan' },
];

export default function TransferPanel() {
  const [form, setForm] = useState({
    assetID:     '',
    newOwner:    '',
    newLocation: '',
    newStatus:   '',
  });
  const [status,  setStatus]  = useState(null);
  const [loading, setLoading] = useState(false);

  const handleChange = e =>
    setForm(prev => ({ ...prev, [e.target.name]: e.target.value }));

  const handleTransfer = async () => {
    if (!form.assetID || !form.newOwner || !form.newLocation || !form.newStatus) {
      setStatus({ type: 'error', message: 'Semua field wajib diisi!' });
      return;
    }

    setLoading(true);
    setStatus(null);
    try {
      const result = await transferAsset(form.assetID, {
        newOwner:    form.newOwner,
        newLocation: form.newLocation,
        newStatus:   form.newStatus,
      });
      setStatus({ type: 'success', message: result.message });
      setForm({ assetID: '', newOwner: '', newLocation: '', newStatus: '' });
    } catch (err) {
      setStatus({ type: 'error', message: err.message });
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="form-panel">
      <h2>Transfer Kepemilikan Suku Cadang</h2>
      <p className="form-subtitle">
        Update status logistik perjalanan komponen di rantai pasok
      </p>

      <div className="form-grid">
        <div className="form-field">
          <label htmlFor="assetID">ID Asset (No. Seri) *</label>
          <input
            id="assetID"
            type="text"
            name="assetID"
            value={form.assetID}
            onChange={handleChange}
            placeholder="APC-2024-0001"
          />
        </div>

        <div className="form-field">
          <label htmlFor="newOwner">Pemilik Baru *</label>
          <input
            id="newOwner"
            type="text"
            name="newOwner"
            value={form.newOwner}
            onChange={handleChange}
            placeholder="PT NusaDist Otomotif"
          />
        </div>

        <div className="form-field form-field-full">
          <label htmlFor="newLocation">Lokasi Tujuan *</label>
          <input
            id="newLocation"
            type="text"
            name="newLocation"
            value={form.newLocation}
            onChange={handleChange}
            placeholder="Gudang Distributor Bekasi"
          />
        </div>

        <div className="form-field form-field-full">
          <label htmlFor="newStatus">Status Baru *</label>
          <select
            id="newStatus"
            name="newStatus"
            value={form.newStatus}
            onChange={handleChange}
          >
            <option value="">-- Pilih Status --</option>
            {STATUS_OPTIONS.map(opt => (
              <option key={opt.value} value={opt.value}>{opt.label}</option>
            ))}
          </select>
        </div>
      </div>

      <button
        className="btn-primary btn-transfer"
        onClick={handleTransfer}
        disabled={loading}
      >
        {loading ? '⏳ Memproses Transfer...' : '🚚 Proses Transfer'}
      </button>

      {status && (
        <div className={`alert alert-${status.type}`}>
          {status.type === 'success' ? '✅' : '❌'} {status.message}
        </div>
      )}
    </div>
  );
}
