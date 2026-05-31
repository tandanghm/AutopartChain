# AutoPartChain — Sistem Pelacakan Rantai Pasok Suku Cadang Otomotif
## Implementasi Enterprise Blockchain menggunakan Hyperledger Fabric v2.5

---

## Anggota Kelompok

| No | Nama | NIM | Peran |
|----|------|-----|-------|
| 1 | Rizky Firmansyah | 21101001 | Infrastruktur & DevOps |
| 2 | Dinda Ayu Pratiwi | 21101002 | Chaincode Developer (Smart Contract) |
| 3 | Muhammad Faiz | 21101003 | Backend Developer (SDK Integration) |
| 4 | Siti Nuraini | 21101004 | Frontend & QA Tester |

---

## Prasyarat

- Docker & Docker Compose v2.x
- Hyperledger Fabric v2.5 binaries
- Node.js v18+
- Go 1.21+

## Instalasi Cepat

```bash
# 1. Install Fabric binaries
curl -sSLO https://raw.githubusercontent.com/hyperledger/fabric/main/scripts/install-fabric.sh
chmod +x install-fabric.sh
./install-fabric.sh --fabric-version 2.5.0 docker binary

# 2. Jalankan jaringan
cd network/scripts
chmod +x network.sh deployCC.sh
./network.sh up
./network.sh createChannel

# 3. Deploy chaincode
./deployCC.sh

# 4. Jalankan backend
cd ../../backend
npm install
npm start

# 5. Jalankan frontend (terminal baru)
cd ../frontend
npm install
npm start
```

## Struktur Direktori

```
autopartchain/
├── network/
│   ├── configtx.yaml           # Konfigurasi channel & organisasi
│   ├── docker-compose.yaml     # Definisi container Fabric
│   ├── crypto-config.yaml      # Spesifikasi kriptografi MSP
│   └── scripts/
│       ├── network.sh          # Skrip utama manajemen jaringan
│       └── deployCC.sh         # Skrip deploy chaincode
├── chaincode/
│   └── autoparts/
│       ├── go.mod
│       ├── autoparts.go        # Logika bisnis utama (Smart Contract)
│       ├── autoparts_test.go   # Unit test chaincode
│       └── collections_config.json  # Private Data Collection
├── backend/
│   ├── package.json
│   ├── app.js                  # REST API server (Express)
│   ├── fabric/
│   │   └── gateway.js          # Koneksi ke jaringan Fabric
│   └── connection-profile/
│       ├── connection-org1.json
│       └── connection-org2.json
├── frontend/
│   ├── package.json
│   └── src/
│       ├── App.jsx
│       ├── components/
│       │   ├── AssetForm.jsx
│       │   ├── TransferPanel.jsx
│       │   └── HistoryView.jsx
│       └── services/
│           └── api.js
└── README.md
```

## API Endpoints

| Method | Path | Deskripsi |
|--------|------|-----------|
| GET | /health | Health check |
| POST | /assets | Registrasi suku cadang baru |
| GET | /assets/:id | Baca data asset |
| PUT | /assets/:id/transfer | Transfer kepemilikan |
| GET | /assets/:id/history | Riwayat audit |
| GET | /assets?owner=xxx | Query by owner |
| GET | /assets?status=xxx | Query by status |

## Status Asset

- `PRODUCED` — Baru diproduksi di pabrik
- `IN_TRANSIT` — Dalam perjalanan pengiriman
- `DELIVERED` — Diterima di gudang distributor
- `INSTALLED` — Terpasang di kendaraan akhir

## Lisensi

Proyek ini dibuat untuk keperluan akademik — Tugas Kelompok Pengembangan Berbasis Platform.
