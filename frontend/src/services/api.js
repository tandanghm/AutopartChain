// frontend/src/services/api.js
// Layer komunikasi dengan REST API Backend
// Anggota 4: Siti Nuraini (21101004)

const BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:3000';

// ── Fungsi helper untuk fetch dengan error handling ──────────
async function apiFetch(path, options = {}) {
  const response = await fetch(`${BASE_URL}${path}`, {
    headers: { 'Content-Type': 'application/json', ...options.headers },
    ...options,
  });

  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error || `HTTP Error ${response.status}`);
  }

  return data;
}

// ── Registrasi suku cadang baru ──────────────────────────────
export async function createAsset(assetData) {
  return apiFetch('/assets', {
    method: 'POST',
    body: JSON.stringify(assetData),
  });
}

// ── Baca data asset terkini ──────────────────────────────────
export async function getAsset(assetID) {
  return apiFetch(`/assets/${assetID}`);
}

// ── Transfer kepemilikan & lokasi ────────────────────────────
export async function transferAsset(assetID, transferData) {
  return apiFetch(`/assets/${assetID}/transfer`, {
    method: 'PUT',
    body: JSON.stringify(transferData),
  });
}

// ── Ambil riwayat audit asset ────────────────────────────────
export async function getAssetHistory(assetID) {
  return apiFetch(`/assets/${assetID}/history`);
}

// ── Query asset berdasarkan pemilik (Rich Query CouchDB) ─────
export async function queryAssetsByOwner(owner) {
  const encodedOwner = encodeURIComponent(owner);
  return apiFetch(`/assets?owner=${encodedOwner}`);
}

// ── Query asset berdasarkan status logistik ──────────────────
export async function queryAssetsByStatus(status) {
  return apiFetch(`/assets?status=${status}`);
}
