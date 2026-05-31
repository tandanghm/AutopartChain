#!/bin/bash
# deployCC.sh — Skrip deploy chaincode autoparts_cc
# Hyperledger Fabric v2.5 Lifecycle

set -e

CHANNEL_NAME="autoparts-channel"
CC_NAME="autoparts_cc"
CC_SRC_PATH="../chaincode/autoparts"
CC_LANG="golang"
CC_VERSION="1.0"
CC_SEQUENCE=1
CC_COLLECTIONS_CONFIG="../chaincode/autoparts/collections_config.json"

export PATH=$PATH:$HOME/autopartchain/bin
export FABRIC_CFG_PATH=${PWD}

export ORDERER_CA=${PWD}/organizations/ordererOrganizations/autopartchain.com/orderers/orderer.autopartchain.com/msp/tlscacerts/tlsca.autopartchain.com-cert.pem
export PEER0_ORG1_CA=${PWD}/organizations/peerOrganizations/org1.autopartchain.com/peers/peer0.org1.autopartchain.com/tls/ca.crt
export PEER0_ORG2_CA=${PWD}/organizations/peerOrganizations/org2.autopartchain.com/peers/peer0.org2.autopartchain.com/tls/ca.crt

setOrg1() {
  export CORE_PEER_LOCALMSPID="AutoCraftMfgMSP"
  export CORE_PEER_ADDRESS=localhost:7051
  export CORE_PEER_TLS_ROOTCERT_FILE=${PEER0_ORG1_CA}
  export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org1.autopartchain.com/users/Admin@org1.autopartchain.com/msp
}

setOrg2() {
  export CORE_PEER_LOCALMSPID="NusaDistOtomotifMSP"
  export CORE_PEER_ADDRESS=localhost:9051
  export CORE_PEER_TLS_ROOTCERT_FILE=${PEER0_ORG2_CA}
  export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org2.autopartchain.com/users/Admin@org2.autopartchain.com/msp
}

echo "============================================================"
echo "  LANGKAH 1: Package chaincode"
echo "============================================================"
peer lifecycle chaincode package ${CC_NAME}.tar.gz \
  --path ${CC_SRC_PATH} \
  --lang ${CC_LANG} \
  --label ${CC_NAME}_${CC_VERSION}

echo "============================================================"
echo "  LANGKAH 2: Install di Org1 (peer0 & peer1)"
echo "============================================================"
setOrg1
peer lifecycle chaincode install ${CC_NAME}.tar.gz

export CORE_PEER_ADDRESS=localhost:7061
peer lifecycle chaincode install ${CC_NAME}.tar.gz

echo "============================================================"
echo "  LANGKAH 3: Install di Org2 (peer0 & peer1)"
echo "============================================================"
setOrg2
peer lifecycle chaincode install ${CC_NAME}.tar.gz

export CORE_PEER_ADDRESS=localhost:9061
peer lifecycle chaincode install ${CC_NAME}.tar.gz

echo "============================================================"
echo "  LANGKAH 4: Ambil Package ID"
echo "============================================================"
setOrg1
peer lifecycle chaincode queryinstalled

echo ""
echo ">> Masukkan Package ID dari output di atas:"
read -r CC_PACKAGE_ID
export CC_PACKAGE_ID

echo "============================================================"
echo "  LANGKAH 5: Approve oleh Org1"
echo "============================================================"
setOrg1
peer lifecycle chaincode approveformyorg \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.autopartchain.com \
  --tls --cafile "${ORDERER_CA}" \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME} \
  --version ${CC_VERSION} \
  --package-id ${CC_PACKAGE_ID} \
  --sequence ${CC_SEQUENCE} \
  --collections-config ${CC_COLLECTIONS_CONFIG}

echo "============================================================"
echo "  LANGKAH 6: Approve oleh Org2"
echo "============================================================"
setOrg2
peer lifecycle chaincode approveformyorg \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.autopartchain.com \
  --tls --cafile "${ORDERER_CA}" \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME} \
  --version ${CC_VERSION} \
  --package-id ${CC_PACKAGE_ID} \
  --sequence ${CC_SEQUENCE} \
  --collections-config ${CC_COLLECTIONS_CONFIG}

echo "============================================================"
echo "  LANGKAH 7: Cek commit readiness"
echo "============================================================"
setOrg1
peer lifecycle chaincode checkcommitreadiness \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME} \
  --version ${CC_VERSION} \
  --sequence ${CC_SEQUENCE} \
  --output json

echo "============================================================"
echo "  LANGKAH 8: Commit chaincode ke channel"
echo "============================================================"
peer lifecycle chaincode commit \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.autopartchain.com \
  --tls --cafile "${ORDERER_CA}" \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME} \
  --version ${CC_VERSION} \
  --sequence ${CC_SEQUENCE} \
  --collections-config ${CC_COLLECTIONS_CONFIG} \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles "${PEER0_ORG1_CA}" \
  --peerAddresses localhost:9051 \
  --tlsRootCertFiles "${PEER0_ORG2_CA}"

echo "============================================================"
echo "  LANGKAH 9: Verifikasi chaincode committed"
echo "============================================================"
peer lifecycle chaincode querycommitted \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME}

echo ""
echo "✅ Chaincode ${CC_NAME} berhasil di-deploy ke channel ${CHANNEL_NAME}"
