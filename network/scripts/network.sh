#!/bin/bash
# network.sh — Skrip utama manajemen jaringan AutoPartChain
# Hyperledger Fabric v2.5

set -e

# ── Variabel Global ──────────────────────────────────────────────
CHANNEL_NAME="autoparts-channel"
CHAINCODE_NAME="autoparts_cc"
CHAINCODE_PATH="./chaincode/autoparts"
CHAINCODE_LANG="golang"
CHAINCODE_VERSION="1.0"
CHAINCODE_SEQUENCE=1

export PATH=$PATH:$HOME/autopartchain/bin
export FABRIC_CFG_PATH=${PWD}/network

# Sertifikat CA
export ORDERER_CA=${PWD}/network/organizations/ordererOrganizations/autopartchain.com/orderers/orderer.autopartchain.com/msp/tlscacerts/tlsca.autopartchain.com-cert.pem
export PEER0_ORG1_CA=${PWD}/network/organizations/peerOrganizations/org1.autopartchain.com/peers/peer0.org1.autopartchain.com/tls/ca.crt
export PEER0_ORG2_CA=${PWD}/network/organizations/peerOrganizations/org2.autopartchain.com/peers/peer0.org2.autopartchain.com/tls/ca.crt
export ORDERER_ADMIN_TLS_CERT=${PWD}/network/organizations/ordererOrganizations/autopartchain.com/orderers/orderer.autopartchain.com/tls/server.crt
export ORDERER_ADMIN_TLS_KEY=${PWD}/network/organizations/ordererOrganizations/autopartchain.com/orderers/orderer.autopartchain.com/tls/server.key

# ── Fungsi: Set environment untuk Org1 ──────────────────────────
setOrg1() {
  export CORE_PEER_LOCALMSPID="AutoCraftMfgMSP"
  export CORE_PEER_ADDRESS=localhost:7051
  export CORE_PEER_TLS_ROOTCERT_FILE=${PEER0_ORG1_CA}
  export CORE_PEER_MSPCONFIGPATH=${PWD}/network/organizations/peerOrganizations/org1.autopartchain.com/users/Admin@org1.autopartchain.com/msp
  echo ">> Environment diatur untuk Org1 (AutoCraftMfgMSP)"
}

# ── Fungsi: Set environment untuk Org2 ──────────────────────────
setOrg2() {
  export CORE_PEER_LOCALMSPID="NusaDistOtomotifMSP"
  export CORE_PEER_ADDRESS=localhost:9051
  export CORE_PEER_TLS_ROOTCERT_FILE=${PEER0_ORG2_CA}
  export CORE_PEER_MSPCONFIGPATH=${PWD}/network/organizations/peerOrganizations/org2.autopartchain.com/users/Admin@org2.autopartchain.com/msp
  echo ">> Environment diatur untuk Org2 (NusaDistOtomotifMSP)"
}

# ── Fungsi: Generate kriptografi & genesis block ─────────────────
networkUp() {
  echo "============================================================"
  echo "  STEP 1: Generate kriptografi MSP"
  echo "============================================================"
  cd network
  cryptogen generate --config=./crypto-config.yaml --output="organizations"

  echo "============================================================"
  echo "  STEP 2: Generate genesis block"
  echo "============================================================"
  mkdir -p channel-artifacts
  configtxgen -profile AutoPartsGenesis \
    -outputBlock ./channel-artifacts/genesis.block \
    -channelID ${CHANNEL_NAME}

  echo "============================================================"
  echo "  STEP 3: Jalankan container Docker"
  echo "============================================================"
  docker compose up -d

  echo ">> Menunggu container siap (5 detik)..."
  sleep 5

  docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
  cd ..
}

# ── Fungsi: Buat channel & join semua peer ───────────────────────
createChannel() {
  echo "============================================================"
  echo "  Membuat channel: ${CHANNEL_NAME}"
  echo "============================================================"
  cd network

  # Buat channel di orderer
  osnadmin channel join \
    --channelID ${CHANNEL_NAME} \
    --config-block ./channel-artifacts/genesis.block \
    -o localhost:7053 \
    --ca-file "${ORDERER_CA}" \
    --client-cert "${ORDERER_ADMIN_TLS_CERT}" \
    --client-key "${ORDERER_ADMIN_TLS_KEY}"

  sleep 2

  # Join peer0.org1
  setOrg1
  peer channel join -b ./channel-artifacts/genesis.block

  # Join peer1.org1
  export CORE_PEER_ADDRESS=localhost:7061
  peer channel join -b ./channel-artifacts/genesis.block

  # Join peer0.org2
  setOrg2
  peer channel join -b ./channel-artifacts/genesis.block

  # Join peer1.org2
  export CORE_PEER_ADDRESS=localhost:9061
  peer channel join -b ./channel-artifacts/genesis.block

  echo ">> Semua peer berhasil join channel ${CHANNEL_NAME}"
  setOrg1
  peer channel list
  cd ..
}

# ── Fungsi: Hentikan & bersihkan jaringan ───────────────────────
networkDown() {
  echo "============================================================"
  echo "  Menghentikan jaringan AutoPartChain..."
  echo "============================================================"
  cd network
  docker compose down --volumes --remove-orphans
  rm -rf organizations channel-artifacts
  cd ..
  echo ">> Jaringan berhasil dihentikan dan dibersihkan."
}

# ── Parsing argument ─────────────────────────────────────────────
case "$1" in
  up)
    networkUp
    ;;
  createChannel)
    createChannel
    ;;
  down)
    networkDown
    ;;
  restart)
    networkDown
    networkUp
    createChannel
    ;;
  *)
    echo "Penggunaan: $0 {up|createChannel|down|restart}"
    exit 1
    ;;
esac
