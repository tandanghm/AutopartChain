// backend/fabric/gateway.js
// Koneksi ke jaringan Hyperledger Fabric via gRPC
// Anggota 3: Muhammad Faiz (21101003)

'use strict';

const grpc = require('@grpc/grpc-js');
const { connect, hash, signers } = require('@hyperledger/fabric-gateway');
const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');

// ─── Konfigurasi koneksi ───────────────────────────────────
const CHANNEL_NAME   = 'autoparts-channel';
const CHAINCODE_NAME = 'autoparts_cc';

// Path ke sertifikat jaringan (sesuaikan dengan path aktual)
const CRYPTO_PATH     = path.resolve('..', 'network', 'organizations');
const ORG1_MSP_PATH   = path.join(CRYPTO_PATH, 'peerOrganizations', 'org1.autopartchain.com');
const PEER_ENDPOINT   = 'localhost:7051';
const PEER_HOST_ALIAS = 'peer0.org1.autopartchain.com';

// ─── Buat koneksi gRPC ke peer ─────────────────────────────
async function newGrpcConnection() {
  const tlsRootCert = fs.readFileSync(
    path.join(ORG1_MSP_PATH, 'peers', 'peer0.org1.autopartchain.com', 'tls', 'ca.crt')
  );
  const tlsCredentials = grpc.credentials.createSsl(tlsRootCert);
  return new grpc.Client(PEER_ENDPOINT, tlsCredentials, {
    'grpc.ssl_target_name_override': PEER_HOST_ALIAS,
  });
}

// ─── Buat identitas klien dari sertifikat X.509 ────────────
function newIdentity() {
  const certPath = path.join(
    ORG1_MSP_PATH, 'users', 'User1@org1.autopartchain.com', 'msp', 'signcerts',
    'cert.pem'
  );
  const credentials = fs.readFileSync(certPath);
  return { mspId: 'AutoCraftMfgMSP', credentials };
}

// ─── Buat signer dari kunci privat ────────────────────────
function newSigner() {
  const keyPath = path.join(
    ORG1_MSP_PATH, 'users', 'User1@org1.autopartchain.com', 'msp', 'keystore'
  );
  const keyFiles = fs.readdirSync(keyPath);
  const privateKeyPem = fs.readFileSync(path.join(keyPath, keyFiles[0]));
  const privateKey = crypto.createPrivateKey(privateKeyPem);
  return signers.newPrivateKeySigner(privateKey);
}

// ─── Fungsi utama: dapatkan koneksi & kontrak ──────────────
async function getContract() {
  const client  = await newGrpcConnection();
  const gateway = connect({
    client,
    identity: newIdentity(),
    signer:   newSigner(),
    hash:     hash.sha256,
    // Timeout konfigurasi untuk operasi berbeda
    evaluateOptions:     () => ({ deadline: Date.now() + 5000  }),   // 5 detik untuk query
    endorseOptions:      () => ({ deadline: Date.now() + 15000 }),   // 15 detik untuk endorse
    submitOptions:       () => ({ deadline: Date.now() + 5000  }),
    commitStatusOptions: () => ({ deadline: Date.now() + 60000 }), // 1 menit untuk commit
  });

  const network  = gateway.getNetwork(CHANNEL_NAME);
  const contract = network.getContract(CHAINCODE_NAME);

  return { gateway, client, contract };
}

module.exports = { getContract, CHANNEL_NAME, CHAINCODE_NAME };
