// frontend/src/components/HistoryView.jsx
// Tampilan Audit Trail — Timeline Riwayat Suku Cadang
// Anggota 4: Siti Nuraini (21101004)

import { useState } from 'react';
import { getAssetHistory } from '../services/api';

const STATUS_COLOR = {
  PRODUCED:   '#27ae60',
  IN_TRANSIT: '#f39c12',
  DELIVERED:  '#2980b9',
  INSTALLED:  '#8e44ad',
};

const STATUS_ICON = {
  PRODUCED:   '🏭',
  IN_TRANSIT: '🚚',
  DELIVERED:  '📦',
  INSTALLED:  '🔧',
};

export default function HistoryView() {
  const [assetID, setAssetID] = useState('');
  const [history, setHistory] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error,   setError]   = useState(null);

  const fetchHistory = async () => {
    if (!assetID.trim()) return;
    setLoading(true);
    setError(null);
    try {
      const data = await getAssetHistory(assetID.trim());
      setHistory(data);
    } catch (err) {
      setError(err.message);
      setHistory(null);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="history-panel">
      <h2>📋 Riwayat Audit Suku Cadang</h2>
      <p className="form-subtitle">
        Lacak perjalanan komponen dari pabrik hingga kendaraan akhir
      </p>

      <div className="search-bar">
        <input
          type="text"
          value={assetID}
          onChange={e => setAssetID(e.target.value)}
          placeholder="Masukkan ID Asset (contoh: APC-2024-0001)"
          onKeyDown={e => e.key === 'Enter' && fetchHistory()}
        />
        <button
          className="btn-secondary"
          onClick={fetchHistory}
          disabled={loading}
        >
          {loading ? '🔍 Mencari...' : '🔍 Cari Riwayat'}
        </button>
      </div>

      {error && (
        <div className="alert alert-error">❌ {error}</div>
      )}

      {history && (
        <div className="history-result">
          <div className="history-summary">
            <strong>Asset ID:</strong> {history.assetID}&nbsp;|&nbsp;
            <strong>Total Transaksi:</strong> {history.totalRecords}
          </div>

          <div className="timeline">
            {history.history.map((record, index) => (
              <div className="timeline-item" key={record.txID}>
                <div
                  className="timeline-marker"
                  style={{ backgroundColor: STATUS_COLOR[record.value.status] || '#95a5a6' }}
                >
                  {STATUS_ICON[record.value.status] || '●'}
                </div>

                <div className="timeline-content">
                  <div className="timeline-header">
                    <span className="tx-timestamp">🕐 {record.timestamp}</span>
                    <span
                      className="status-badge"
                      style={{ backgroundColor: STATUS_COLOR[record.value.status] || '#95a5a6' }}
                    >
                      {record.value.status}
                    </span>
                  </div>

                  <div className="timeline-details">
                    <p>👤 <strong>Pemilik:</strong> {record.value.currentOwner}</p>
                    <p>📍 <strong>Lokasi:</strong> {record.value.currentLocation}</p>
                    <p>🔗 <strong>TX ID:</strong>
                      <code className="txid">
                        {record.txID.substring(0, 24)}...
                      </code>
                    </p>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
