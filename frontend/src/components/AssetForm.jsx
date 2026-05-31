// frontend/src/components/AssetForm.jsx
// Form Registrasi Suku Cadang Baru
// Anggota 4: Siti Nuraini (21101004)

import { useState } from 'react';
import { createAsset } from '../services/api';

export default function AssetForm() {
  const [form, setForm] = useState({
    assetID: '', partName: '', partNumber: '', manufacturer: '',
    currentLocation: '', productionDate: '', batchNumber: ''
  });
  const [status,  setStatus]  = useState(null);
  const [loading, setLoading] = useState(false);

  const handleChange = e =>
    setForm(prev => ({ ...prev, [e.target.name]: e.target.value }));

  const handleSubmit = async () => {
    // Validasi input wajib
    if (!form.assetID || !form.partName || !form.partNumber || !form.manufacturer) {
      setStatus({ type: 'error', message: 'Field ID Asset, Nama Komponen, Kode Part, dan Produsen wajib diisi!' });
      return;
    }

    setLoading(true);
    setStatus(null);
    try {
      const result = await createAsset(form);
      setStatus({ type: 'success', message: result.message });
      // Reset form setelah berhasil
      setForm({
        assetID: '', partName: '', partNumber: '', manufacturer: '',
        currentLocation: '', productionDate: '', batchNumber: ''
      });
    } catch (err) {
      setStatus({ type: 'error', message: err.message });
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="form-panel">
      <h2>Daftarkan Suku Cadang Baru</h2>
      <p className="form-subtitle">
        Hanya dapat dilakukan oleh <strong>PT AutoCraft Mfg (Org1)</strong>
      </p>

      <div className="form-grid">
        {[
          { name: 'assetID',         label: 'ID Asset (No. Seri) *',  placeholder: 'APC-2024-0001' },
          { name: 'partName',        label: 'Nama Komponen *',         placeholder: 'Disc Brake Depan' },
          { name: 'partNumber',      label: 'Kode Part Pabrikan *',    placeholder: 'DB-TY-4501-F' },
          { name: 'manufacturer',    label: 'Nama Produsen *',         placeholder: 'PT AutoCraft Mfg' },
          { name: 'currentLocation', label: 'Lokasi Awal',             placeholder: 'Gudang Karawang' },
          { name: 'productionDate',  label: 'Tanggal Produksi',        placeholder: '2024-07-15', type: 'date' },
          { name: 'batchNumber',     label: 'Nomor Batch',             placeholder: 'BATCH-2024-07-A' },
        ].map(field => (
          <div className="form-field" key={field.name}>
            <label htmlFor={field.name}>{field.label}</label>
            <input
              id={field.name}
              type={field.type || 'text'}
              name={field.name}
              value={form[field.name]}
              onChange={handleChange}
              placeholder={field.placeholder}
            />
          </div>
        ))}
      </div>

      <button
        className="btn-primary"
        onClick={handleSubmit}
        disabled={loading}
      >
        {loading ? '⏳ Mendaftarkan ke Ledger...' : '✅ Daftarkan ke Blockchain'}
      </button>

      {status && (
        <div className={`alert alert-${status.type}`}>
          {status.type === 'success' ? '✅' : '❌'} {status.message}
        </div>
      )}
    </div>
  );
}
