// chaincode/autoparts/autoparts.go
// AutoPartChain — Smart Contract untuk Sistem Pelacakan Rantai Pasok Suku Cadang Otomotif
// Hyperledger Fabric v2.5
// Anggota 2: Dinda Ayu Pratiwi (21101002)

package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ─────────────────────────────────────────────────────────────
// STRUCT DEFINISI DATA
// ─────────────────────────────────────────────────────────────

// AutoPart adalah data publik yang tercatat di ledger utama (channel)
type AutoPart struct {
	AssetID         string `json:"assetID"`         // Nomor seri unik komponen
	PartName        string `json:"partName"`        // Nama komponen (misal: Disc Brake)
	PartNumber      string `json:"partNumber"`      // Kode part resmi pabrikan
	Manufacturer    string `json:"manufacturer"`    // Nama pabrik asal (PT AutoCraft Mfg)
	CurrentOwner    string `json:"currentOwner"`    // Pemilik/penguasaan saat ini
	CurrentLocation string `json:"currentLocation"` // Lokasi fisik terkini
	Status          string `json:"status"`          // PRODUCED / IN_TRANSIT / DELIVERED / INSTALLED
	ProductionDate  string `json:"productionDate"`  // Tanggal produksi
	BatchNumber     string `json:"batchNumber"`     // Nomor batch produksi
	DocType         string `json:"docType"`         // Selalu "AutoPart" untuk Rich Query CouchDB
}

// AutoPartPrivateData adalah data sensitif yang hanya tersimpan di Private Data Collection
// Hanya dapat diakses oleh Org1 (PT AutoCraft Mfg)
type AutoPartPrivateData struct {
	AssetID           string  `json:"assetID"`
	ProductionCostIDR float64 `json:"productionCostIDR"` // Harga produksi (RAHASIA - hanya Org1)
	RawMaterialBatch  string  `json:"rawMaterialBatch"`  // Batch bahan baku (RAHASIA)
	QCInspectorID     string  `json:"qcInspectorID"`     // ID inspektor QC internal
}

// HistoryRecord merepresentasikan satu entri dalam riwayat transaksi
type HistoryRecord struct {
	TxID      string   `json:"txID"`
	Timestamp string   `json:"timestamp"`
	IsDeleted bool     `json:"isDeleted"`
	Value     AutoPart `json:"value"`
}

// AutoPartSmartContract adalah kontrak utama
type AutoPartSmartContract struct {
	contractapi.Contract
}

// ─────────────────────────────────────────────────────────────
// FUNGSI UTAMA CHAINCODE
// ─────────────────────────────────────────────────────────────

// CreateAsset mendaftarkan suku cadang baru ke ledger.
// Hanya dapat dipanggil oleh Org1 (PT AutoCraft Mfg - Produsen).
// Data sensitif (harga produksi) disimpan ke Private Data Collection terpisah.
func (s *AutoPartSmartContract) CreateAsset(ctx contractapi.TransactionContextInterface,
	assetID, partName, partNumber, manufacturer,
	currentLocation, productionDate, batchNumber string) error {

	// ── Cek apakah asset dengan ID ini sudah ada ──
	existingAsset, err := ctx.GetStub().GetState(assetID)
	if err != nil {
		return fmt.Errorf("gagal membaca state untuk ID %s: %v", assetID, err)
	}
	if existingAsset != nil {
		return fmt.Errorf("asset dengan ID %s sudah terdaftar di ledger", assetID)
	}

	// ── Verifikasi bahwa pemanggil adalah anggota Org1 ──
	clientMSPID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return fmt.Errorf("gagal mendapatkan MSPID klien: %v", err)
	}
	if clientMSPID != "AutoCraftMfgMSP" {
		return fmt.Errorf("akses ditolak: hanya AutoCraftMfgMSP (Org1) yang dapat mendaftarkan asset baru")
	}

	// ── Buat objek AutoPart publik ──
	part := AutoPart{
		AssetID:         assetID,
		PartName:        partName,
		PartNumber:      partNumber,
		Manufacturer:    manufacturer,
		CurrentOwner:    manufacturer, // Awalnya milik pabrik
		CurrentLocation: currentLocation,
		Status:          "PRODUCED",
		ProductionDate:  productionDate,
		BatchNumber:     batchNumber,
		DocType:         "AutoPart",
	}

	partJSON, err := json.Marshal(part)
	if err != nil {
		return fmt.Errorf("gagal marshal data asset: %v", err)
	}

	// ── Simpan data publik ke World State ──
	err = ctx.GetStub().PutState(assetID, partJSON)
	if err != nil {
		return fmt.Errorf("gagal menyimpan asset ke ledger: %v", err)
	}

	// ── Baca & simpan data PRIVATE dari transient map ──
	// Data sensitif dikirim via transient data (tidak terekam di log publik)
	transientMap, err := ctx.GetStub().GetTransient()
	if err != nil {
		return fmt.Errorf("gagal membaca transient data: %v", err)
	}

	if privateDataJSON, ok := transientMap["privateData"]; ok {
		var privateData AutoPartPrivateData
		if err := json.Unmarshal(privateDataJSON, &privateData); err != nil {
			return fmt.Errorf("gagal unmarshal private data: %v", err)
		}
		privateData.AssetID = assetID

		privateDataBytes, err := json.Marshal(privateData)
		if err != nil {
			return fmt.Errorf("gagal marshal private data: %v", err)
		}

		// Simpan ke koleksi private "AutoPartPrivateCollection" (hanya Org1)
		err = ctx.GetStub().PutPrivateData("AutoPartPrivateCollection", assetID, privateDataBytes)
		if err != nil {
			return fmt.Errorf("gagal menyimpan private data: %v", err)
		}
	}

	// ── Emit event untuk notifikasi client ──
	return ctx.GetStub().SetEvent("AssetCreated", []byte(assetID))
}

// TransferAsset memperbarui kepemilikan dan lokasi suku cadang.
// Dapat dipanggil oleh Org1 (saat pengiriman) maupun Org2 (saat penerimaan).
// Setiap pemanggilan otomatis terekam di riwayat ledger sebagai transaksi baru.
func (s *AutoPartSmartContract) TransferAsset(ctx contractapi.TransactionContextInterface,
	assetID, newOwner, newLocation, newStatus string) error {

	// ── Validasi status yang diperbolehkan ──
	validStatuses := map[string]bool{
		"PRODUCED":   true,
		"IN_TRANSIT": true,
		"DELIVERED":  true,
		"INSTALLED":  true,
	}
	if !validStatuses[newStatus] {
		return fmt.Errorf("status tidak valid: %s. Gunakan: PRODUCED | IN_TRANSIT | DELIVERED | INSTALLED", newStatus)
	}

	// ── Ambil data asset yang sudah ada ──
	partJSON, err := ctx.GetStub().GetState(assetID)
	if err != nil {
		return fmt.Errorf("gagal membaca asset %s: %v", assetID, err)
	}
	if partJSON == nil {
		return fmt.Errorf("asset dengan ID %s tidak ditemukan di ledger", assetID)
	}

	var part AutoPart
	if err = json.Unmarshal(partJSON, &part); err != nil {
		return fmt.Errorf("gagal unmarshal data asset: %v", err)
	}

	// ── Catat perpindahan ──
	previousOwner := part.CurrentOwner
	part.CurrentOwner = newOwner
	part.CurrentLocation = newLocation
	part.Status = newStatus

	updatedJSON, err := json.Marshal(part)
	if err != nil {
		return fmt.Errorf("gagal marshal data asset yang diperbarui: %v", err)
	}

	// ── Simpan kembali ke World State (versi baru akan tersimpan) ──
	if err = ctx.GetStub().PutState(assetID, updatedJSON); err != nil {
		return fmt.Errorf("gagal memperbarui asset di ledger: %v", err)
	}

	// ── Emit event perpindahan ──
	eventPayload := fmt.Sprintf(`{"assetID":"%s","from":"%s","to":"%s","location":"%s","status":"%s"}`,
		assetID, previousOwner, newOwner, newLocation, newStatus)
	return ctx.GetStub().SetEvent("AssetTransferred", []byte(eventPayload))
}

// GetAssetHistory mengambil seluruh riwayat perubahan state suatu asset
// dari ledger secara kronologis. Berguna untuk audit trail dan verifikasi
// keaslian rantai pasok suku cadang.
func (s *AutoPartSmartContract) GetAssetHistory(ctx contractapi.TransactionContextInterface,
	assetID string) ([]*HistoryRecord, error) {

	// ── Panggil GetHistoryForKey dari Fabric API ──
	historyIterator, err := ctx.GetStub().GetHistoryForKey(assetID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil riwayat untuk asset %s: %v", assetID, err)
	}
	defer historyIterator.Close()

	var records []*HistoryRecord

	// ── Iterasi seluruh riwayat transaksi ──
	for historyIterator.HasNext() {
		modification, err := historyIterator.Next()
		if err != nil {
			return nil, fmt.Errorf("gagal iterasi riwayat: %v", err)
		}

		record := &HistoryRecord{
			TxID: modification.TxId,
			Timestamp: time.Unix(modification.Timestamp.Seconds, int64(modification.Timestamp.Nanos)).
				Format("2006-01-02T15:04:05Z07:00"),
			IsDeleted: modification.IsDelete,
		}

		// ── Parse data state saat transaksi terjadi ──
		if !modification.IsDelete {
			var part AutoPart
			if err := json.Unmarshal(modification.Value, &part); err != nil {
				return nil, fmt.Errorf("gagal unmarshal nilai historis: %v", err)
			}
			record.Value = part
		}

		records = append(records, record)
	}

	return records, nil
}

// ─────────────────────────────────────────────────────────────
// FUNGSI TAMBAHAN
// ─────────────────────────────────────────────────────────────

// ReadAsset mengambil state terkini sebuah asset berdasarkan ID
func (s *AutoPartSmartContract) ReadAsset(ctx contractapi.TransactionContextInterface,
	assetID string) (*AutoPart, error) {

	partJSON, err := ctx.GetStub().GetState(assetID)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca asset: %v", err)
	}
	if partJSON == nil {
		return nil, fmt.Errorf("asset %s tidak ditemukan", assetID)
	}

	var part AutoPart
	if err = json.Unmarshal(partJSON, &part); err != nil {
		return nil, err
	}
	return &part, nil
}

// QueryAssetsByOwner menggunakan Rich Query CouchDB untuk mencari berdasarkan pemilik
func (s *AutoPartSmartContract) QueryAssetsByOwner(ctx contractapi.TransactionContextInterface,
	owner string) ([]*AutoPart, error) {

	// CouchDB Mango Query — hanya berjalan dengan CouchDB sebagai state database
	queryString := fmt.Sprintf(`{
		"selector": {
			"docType": "AutoPart",
			"currentOwner": "%s"
		},
		"sort": [{"productionDate": "desc"}]
	}`, owner)

	resultsIterator, err := ctx.GetStub().GetQueryResult(queryString)
	if err != nil {
		return nil, fmt.Errorf("gagal menjalankan rich query: %v", err)
	}
	defer resultsIterator.Close()

	var parts []*AutoPart
	for resultsIterator.HasNext() {
		queryResult, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		var part AutoPart
		if err = json.Unmarshal(queryResult.Value, &part); err != nil {
			return nil, err
		}
		parts = append(parts, &part)
	}

	return parts, nil
}

// QueryAssetsByStatus menggunakan Rich Query untuk filter berdasarkan status logistik
func (s *AutoPartSmartContract) QueryAssetsByStatus(ctx contractapi.TransactionContextInterface,
	status string) ([]*AutoPart, error) {

	queryString := fmt.Sprintf(`{
		"selector": {
			"docType": "AutoPart",
			"status": "%s"
		}
	}`, status)

	resultsIterator, err := ctx.GetStub().GetQueryResult(queryString)
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var parts []*AutoPart
	for resultsIterator.HasNext() {
		result, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}
		var part AutoPart
		if err = json.Unmarshal(result.Value, &part); err != nil {
			return nil, err
		}
		parts = append(parts, &part)
	}

	return parts, nil
}

// GetPrivateData mengambil data sensitif dari Private Data Collection
// Hanya dapat diakses oleh Org1 (PT AutoCraft Mfg)
func (s *AutoPartSmartContract) GetPrivateData(ctx contractapi.TransactionContextInterface,
	assetID string) (*AutoPartPrivateData, error) {

	privateDataBytes, err := ctx.GetStub().GetPrivateData("AutoPartPrivateCollection", assetID)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca private data: %v", err)
	}
	if privateDataBytes == nil {
		return nil, fmt.Errorf("private data untuk asset %s tidak ditemukan", assetID)
	}

	var privateData AutoPartPrivateData
	if err = json.Unmarshal(privateDataBytes, &privateData); err != nil {
		return nil, err
	}
	return &privateData, nil
}

// main — entry point chaincode
func main() {
	chaincode, err := contractapi.NewChaincode(&AutoPartSmartContract{})
	if err != nil {
		panic(fmt.Sprintf("Gagal membuat chaincode: %v", err))
	}
	if err = chaincode.Start(); err != nil {
		panic(fmt.Sprintf("Gagal menjalankan chaincode: %v", err))
	}
}
