// backend/app.js
// REST API Server — AutoPartChain
// Anggota 3: Muhammad Faiz (21101003)

'use strict';

const express = require('express');
const cors    = require('cors');
const { getContract } = require('./fabric/gateway');

const app  = express();
const PORT = process.env.PORT || 3000;

app.use(cors());
app.use(express.json());

// ═══════════════════════════════════════════════════════════
//  GET /health — Health Check
// ═══════════════════════════════════════════════════════════
app.get('/health', (req, res) => {
  res.json({
    status: 'OK',
    service: 'AutoPartChain REST API',
    version: '1.0.0',
    timestamp: new Date().toISOString()
  });
});

// ═══════════════════════════════════════════════════════════
//  POST /assets — Registrasi Suku Cadang Baru
// ═══════════════════════════════════════════════════════════
app.post('/assets', async (req, res) => {
  const { gateway, client, contract } = await getContract();
  try {
    const {
      assetID, partName, partNumber, manufacturer,
      currentLocation, productionDate, batchNumber,
      // Data sensitif (opsional)
      productionCostIDR, rawMaterialBatch, qcInspectorID
    } = req.body;

    // Validasi input wajib
    if (!assetID || !partName || !partNumber || !manufacturer) {
      return res.status(400).json({
        error: 'Field assetID, partName, partNumber, manufacturer wajib diisi'
      });
    }

    // Kirim transaksi ke chaincode
    await contract.submitTransaction(
      'CreateAsset',
      assetID, partName, partNumber, manufacturer,
      currentLocation || 'Gudang Pabrik',
      productionDate  || new Date().toISOString().split('T')[0],
      batchNumber     || 'BATCH-001'
    );

    res.status(201).json({
      success: true,
      message: `Suku cadang ${assetID} berhasil didaftarkan ke ledger`,
      assetID
    });
  } catch (error) {
    console.error('Error CreateAsset:', error);
    res.status(500).json({ error: error.message });
  } finally {
    gateway.close();
    client.close();
  }
});

// ═══════════════════════════════════════════════════════════
//  GET /assets/:id — Baca Data Asset Terkini
// ═══════════════════════════════════════════════════════════
app.get('/assets/:id', async (req, res) => {
  const { gateway, client, contract } = await getContract();
  try {
    const resultBytes = await contract.evaluateTransaction('ReadAsset', req.params.id);
    const asset = JSON.parse(Buffer.from(resultBytes).toString());
    res.json(asset);
  } catch (error) {
    console.error('Error ReadAsset:', error);
    if (error.message.includes('tidak ditemukan')) {
      return res.status(404).json({ error: `Asset ${req.params.id} tidak ditemukan` });
    }
    res.status(500).json({ error: error.message });
  } finally {
    gateway.close();
    client.close();
  }
});

// ═══════════════════════════════════════════════════════════
//  PUT /assets/:id/transfer — Update Kepemilikan & Lokasi
// ═══════════════════════════════════════════════════════════
app.put('/assets/:id/transfer', async (req, res) => {
  const { gateway, client, contract } = await getContract();
  try {
    const { newOwner, newLocation, newStatus } = req.body;

    if (!newOwner || !newLocation || !newStatus) {
      return res.status(400).json({
        error: 'Field newOwner, newLocation, newStatus wajib diisi'
      });
    }

    await contract.submitTransaction(
      'TransferAsset',
      req.params.id, newOwner, newLocation, newStatus
    );

    res.json({
      success: true,
      message: `Asset ${req.params.id} berhasil dipindahtangankan ke ${newOwner}`
    });
  } catch (error) {
    console.error('Error TransferAsset:', error);
    res.status(500).json({ error: error.message });
  } finally {
    gateway.close();
    client.close();
  }
});

// ═══════════════════════════════════════════════════════════
//  GET /assets/:id/history — Riwayat Audit Lengkap
// ═══════════════════════════════════════════════════════════
app.get('/assets/:id/history', async (req, res) => {
  const { gateway, client, contract } = await getContract();
  try {
    const resultBytes = await contract.evaluateTransaction('GetAssetHistory', req.params.id);
    const history = JSON.parse(Buffer.from(resultBytes).toString());
    res.json({
      assetID: req.params.id,
      totalRecords: history.length,
      history
    });
  } catch (error) {
    console.error('Error GetAssetHistory:', error);
    res.status(500).json({ error: error.message });
  } finally {
    gateway.close();
    client.close();
  }
});

// ═══════════════════════════════════════════════════════════
//  GET /assets?owner=xxx — Rich Query: Filter by Owner
//  GET /assets?status=xxx — Rich Query: Filter by Status
// ═══════════════════════════════════════════════════════════
app.get('/assets', async (req, res) => {
  const { gateway, client, contract } = await getContract();
  try {
    const { owner, status } = req.query;
    let resultBytes;

    if (owner) {
      resultBytes = await contract.evaluateTransaction('QueryAssetsByOwner', owner);
    } else if (status) {
      resultBytes = await contract.evaluateTransaction('QueryAssetsByStatus', status);
    } else {
      return res.status(400).json({
        error: 'Parameter query ?owner= atau ?status= dibutuhkan'
      });
    }

    const assets = JSON.parse(Buffer.from(resultBytes).toString());
    res.json({ count: assets?.length || 0, assets: assets || [] });
  } catch (error) {
    console.error('Error QueryAssets:', error);
    res.status(500).json({ error: error.message });
  } finally {
    gateway.close();
    client.close();
  }
});

// ─── Error handler global ──────────────────────────────────
app.use((err, req, res, next) => {
  console.error('Unhandled error:', err);
  res.status(500).json({ error: 'Internal server error' });
});

// ─── Start server ──────────────────────────────────────────
app.listen(PORT, () => {
  console.log(`✅ AutoPartChain REST API berjalan di http://localhost:${PORT}`);
  console.log(`   Endpoint tersedia:`);
  console.log(`   GET    /health`);
  console.log(`   POST   /assets`);
  console.log(`   GET    /assets/:id`);
  console.log(`   PUT    /assets/:id/transfer`);
  console.log(`   GET    /assets/:id/history`);
  console.log(`   GET    /assets?owner=xxx`);
  console.log(`   GET    /assets?status=xxx`);
});
