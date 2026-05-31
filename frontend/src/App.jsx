// frontend/src/App.jsx
// Komponen Utama Aplikasi AutoPartChain DApp
// Anggota 4: Siti Nuraini (21101004)

import { useState } from 'react';
import AssetForm     from './components/AssetForm';
import TransferPanel from './components/TransferPanel';
import HistoryView   from './components/HistoryView';
import './App.css';

export default function App() {
  const [activeTab, setActiveTab] = useState('register');

  return (
    <div className="app-container">
      <header className="app-header">
        <h1>⚙️ AutoPartChain</h1>
        <p>Sistem Pelacakan Rantai Pasok Suku Cadang Otomotif</p>
        <p className="powered-by">Powered by Hyperledger Fabric v2.5</p>
      </header>

      <nav className="tab-nav">
        {[
          { id: 'register', label: '📦 Daftarkan Komponen' },
          { id: 'transfer', label: '🚚 Transfer Kepemilikan' },
          { id: 'history',  label: '📋 Riwayat Audit' },
        ].map(tab => (
          <button
            key={tab.id}
            className={`tab-btn ${activeTab === tab.id ? 'active' : ''}`}
            onClick={() => setActiveTab(tab.id)}
          >
            {tab.label}
          </button>
        ))}
      </nav>

      <main className="tab-content">
        {activeTab === 'register' && <AssetForm />}
        {activeTab === 'transfer' && <TransferPanel />}
        {activeTab === 'history'  && <HistoryView />}
      </main>

      <footer>
        <p>AutoPartChain v1.0 | Konsorsium: PT AutoCraft Mfg × PT NusaDist Otomotif</p>
      </footer>
    </div>
  );
}
