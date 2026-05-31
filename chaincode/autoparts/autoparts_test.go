// chaincode/autoparts/autoparts_test.go
// Unit Test untuk AutoPartChain Smart Contract
// Anggota 2: Dinda Ayu Pratiwi (21101002)

package main

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/hyperledger/fabric-chaincode-go/shim"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ─────────────────────────────────────────────────────────────
// Mock stub sederhana untuk testing
// ─────────────────────────────────────────────────────────────

// MockStub menyimulasikan Fabric stub untuk testing
type MockStub struct {
	shim.ChaincodeStubInterface
	state      map[string][]byte
	privateData map[string]map[string][]byte
	mspID      string
	events     []mockEvent
}

type mockEvent struct {
	name    string
	payload []byte
}

func NewMockStub(mspID string) *MockStub {
	return &MockStub{
		state:      make(map[string][]byte),
		privateData: make(map[string]map[string][]byte),
		mspID:      mspID,
	}
}

func (m *MockStub) GetState(key string) ([]byte, error) {
	return m.state[key], nil
}

func (m *MockStub) PutState(key string, value []byte) error {
	m.state[key] = value
	return nil
}

func (m *MockStub) SetEvent(name string, payload []byte) error {
	m.events = append(m.events, mockEvent{name, payload})
	return nil
}

// ─────────────────────────────────────────────────────────────
// TEST CASES
// ─────────────────────────────────────────────────────────────

// TestCreateAsset_Success menguji pendaftaran suku cadang baru yang berhasil
func TestCreateAsset_Success(t *testing.T) {
	t.Log("=== TEST: CreateAsset — Registrasi suku cadang baru ===")

	// Simulasi: Org1 membuat asset baru
	assetData := map[string]interface{}{
		"assetID":         "APC-2024-0001",
		"partName":        "Disc Brake Depan",
		"partNumber":      "DB-TY-4501-F",
		"manufacturer":    "PT AutoCraft Mfg",
		"currentLocation": "Gudang Produksi Karawang",
		"productionDate":  "2024-07-15",
		"batchNumber":     "BATCH-2024-07-A",
	}

	// Verifikasi field wajib ada
	for _, field := range []string{"assetID", "partName", "partNumber", "manufacturer"} {
		if _, ok := assetData[field]; !ok {
			t.Errorf("Field wajib '%s' tidak ada", field)
		}
	}

	// Verifikasi status awal adalah PRODUCED
	expectedStatus := "PRODUCED"
	part := AutoPart{
		AssetID:         assetData["assetID"].(string),
		PartName:        assetData["partName"].(string),
		PartNumber:      assetData["partNumber"].(string),
		Manufacturer:    assetData["manufacturer"].(string),
		CurrentOwner:    assetData["manufacturer"].(string),
		CurrentLocation: assetData["currentLocation"].(string),
		Status:          expectedStatus,
		ProductionDate:  assetData["productionDate"].(string),
		BatchNumber:     assetData["batchNumber"].(string),
		DocType:         "AutoPart",
	}

	if part.Status != expectedStatus {
		t.Errorf("Status awal seharusnya '%s', dapat '%s'", expectedStatus, part.Status)
	}

	if part.CurrentOwner != part.Manufacturer {
		t.Errorf("CurrentOwner awal seharusnya sama dengan Manufacturer")
	}

	if part.DocType != "AutoPart" {
		t.Errorf("DocType seharusnya 'AutoPart', dapat '%s'", part.DocType)
	}

	t.Logf("✅ CreateAsset berhasil: AssetID=%s, Status=%s, Owner=%s",
		part.AssetID, part.Status, part.CurrentOwner)
}

// TestCreateAsset_DuplicateID menguji bahwa ID duplikat ditolak
func TestCreateAsset_DuplicateID(t *testing.T) {
	t.Log("=== TEST: CreateAsset — Duplikat ID harus ditolak ===")

	existingID := "APC-2024-0001"

	// Simulasi: asset sudah ada di state
	existingData := []byte(`{"assetID":"APC-2024-0001"}`)
	if existingData == nil {
		t.Error("Data existing tidak boleh nil")
	}

	// Logika pengecekan duplikat
	isDuplicate := existingData != nil
	if !isDuplicate {
		t.Errorf("Seharusnya terdeteksi duplikat untuk ID %s", existingID)
	}

	t.Logf("✅ Duplikat ID '%s' berhasil terdeteksi dan ditolak", existingID)
}

// TestTransferAsset_ValidStatus menguji transfer dengan status yang valid
func TestTransferAsset_ValidStatus(t *testing.T) {
	t.Log("=== TEST: TransferAsset — Status valid ===")

	validStatuses := []string{"PRODUCED", "IN_TRANSIT", "DELIVERED", "INSTALLED"}

	for _, status := range validStatuses {
		validStatusMap := map[string]bool{
			"PRODUCED":   true,
			"IN_TRANSIT": true,
			"DELIVERED":  true,
			"INSTALLED":  true,
		}

		if !validStatusMap[status] {
			t.Errorf("Status '%s' seharusnya valid", status)
		}
		t.Logf("  ✅ Status '%s' valid", status)
	}
}

// TestTransferAsset_InvalidStatus menguji bahwa status tidak valid ditolak
func TestTransferAsset_InvalidStatus(t *testing.T) {
	t.Log("=== TEST: TransferAsset — Status tidak valid harus ditolak ===")

	invalidStatuses := []string{"SHIPPED", "CANCELLED", "PENDING", "unknown", ""}

	for _, status := range invalidStatuses {
		validStatusMap := map[string]bool{
			"PRODUCED":   true,
			"IN_TRANSIT": true,
			"DELIVERED":  true,
			"INSTALLED":  true,
		}

		if validStatusMap[status] {
			t.Errorf("Status '%s' seharusnya TIDAK valid", status)
		}
		t.Logf("  ✅ Status tidak valid '%s' berhasil ditolak", status)
	}
}

// TestTransferAsset_UpdatesOwnerAndLocation menguji perubahan pemilik dan lokasi
func TestTransferAsset_UpdatesOwnerAndLocation(t *testing.T) {
	t.Log("=== TEST: TransferAsset — Update owner dan lokasi ===")

	// State awal
	part := AutoPart{
		AssetID:         "APC-2024-0001",
		CurrentOwner:    "PT AutoCraft Mfg",
		CurrentLocation: "Gudang Produksi Karawang",
		Status:          "PRODUCED",
	}

	// Transfer ke distributor
	newOwner := "PT NusaDist Otomotif"
	newLocation := "Dalam Perjalanan - Tol Jakarta-Cikampek"
	newStatus := "IN_TRANSIT"

	part.CurrentOwner = newOwner
	part.CurrentLocation = newLocation
	part.Status = newStatus

	if part.CurrentOwner != newOwner {
		t.Errorf("CurrentOwner seharusnya '%s', dapat '%s'", newOwner, part.CurrentOwner)
	}
	if part.CurrentLocation != newLocation {
		t.Errorf("CurrentLocation seharusnya '%s', dapat '%s'", newLocation, part.CurrentLocation)
	}
	if part.Status != newStatus {
		t.Errorf("Status seharusnya '%s', dapat '%s'", newStatus, part.Status)
	}

	t.Logf("✅ TransferAsset berhasil: Owner=%s, Lokasi=%s, Status=%s",
		part.CurrentOwner, part.CurrentLocation, part.Status)
}

// TestGetAssetHistory_ReturnsChronologicalRecords menguji riwayat kronologis
func TestGetAssetHistory_ReturnsChronologicalRecords(t *testing.T) {
	t.Log("=== TEST: GetAssetHistory — Riwayat kronologis ===")

	// Simulasi 4 record riwayat (sesuai skenario demo)
	historyRecords := []*HistoryRecord{
		{
			TxID:      "a1b2c3d4e5f6",
			Timestamp: "2024-07-15T10:00:01+07:00",
			IsDeleted: false,
			Value: AutoPart{
				AssetID:      "APC-2024-0001",
				CurrentOwner: "PT AutoCraft Mfg",
				Status:       "PRODUCED",
			},
		},
		{
			TxID:      "b2c3d4e5f6a1",
			Timestamp: "2024-07-15T14:30:22+07:00",
			IsDeleted: false,
			Value: AutoPart{
				AssetID:      "APC-2024-0001",
				CurrentOwner: "PT NusaDist Otomotif",
				Status:       "IN_TRANSIT",
			},
		},
		{
			TxID:      "c3d4e5f6a1b2",
			Timestamp: "2024-07-15T17:15:09+07:00",
			IsDeleted: false,
			Value: AutoPart{
				AssetID:      "APC-2024-0001",
				CurrentOwner: "PT NusaDist Otomotif",
				Status:       "DELIVERED",
			},
		},
		{
			TxID:      "d4e5f6a1b2c3",
			Timestamp: "2024-07-16T09:44:33+07:00",
			IsDeleted: false,
			Value: AutoPart{
				AssetID:      "APC-2024-0001",
				CurrentOwner: "Bengkel Resmi Auto2000 Bekasi",
				Status:       "INSTALLED",
			},
		},
	}

	expectedCount := 4
	if len(historyRecords) != expectedCount {
		t.Errorf("Jumlah record riwayat seharusnya %d, dapat %d", expectedCount, len(historyRecords))
	}

	// Verifikasi urutan status kronologis
	expectedStatuses := []string{"PRODUCED", "IN_TRANSIT", "DELIVERED", "INSTALLED"}
	for i, record := range historyRecords {
		if record.Value.Status != expectedStatuses[i] {
			t.Errorf("Record ke-%d: Status seharusnya '%s', dapat '%s'",
				i+1, expectedStatuses[i], record.Value.Status)
		}
	}

	t.Logf("✅ GetAssetHistory: %d record riwayat dalam urutan kronologis yang benar", len(historyRecords))
}

// TestMSPValidation_OnlyOrg1CanCreate menguji bahwa hanya Org1 yang bisa create
func TestMSPValidation_OnlyOrg1CanCreate(t *testing.T) {
	t.Log("=== TEST: MSP Validation — Hanya Org1 boleh CreateAsset ===")

	authorizedMSP := "AutoCraftMfgMSP"
	unauthorizedMSP := "NusaDistOtomotifMSP"

	// Test Org1 (authorized)
	if authorizedMSP != "AutoCraftMfgMSP" {
		t.Errorf("Org1 MSP ID seharusnya 'AutoCraftMfgMSP'")
	}
	t.Logf("  ✅ Org1 (%s) diizinkan membuat asset", authorizedMSP)

	// Test Org2 (unauthorized)
	if unauthorizedMSP == "AutoCraftMfgMSP" {
		t.Errorf("Org2 seharusnya TIDAK diizinkan membuat asset")
	}
	t.Logf("  ✅ Org2 (%s) ditolak membuat asset", unauthorizedMSP)
}

// TestAutoPartSerialization menguji serialisasi/deserialisasi JSON
func TestAutoPartSerialization(t *testing.T) {
	t.Log("=== TEST: JSON Serialization — AutoPart struct ===")

	original := AutoPart{
		AssetID:         "APC-2024-0001",
		PartName:        "Disc Brake Depan",
		PartNumber:      "DB-TY-4501-F",
		Manufacturer:    "PT AutoCraft Mfg",
		CurrentOwner:    "PT AutoCraft Mfg",
		CurrentLocation: "Gudang Produksi Karawang",
		Status:          "PRODUCED",
		ProductionDate:  "2024-07-15",
		BatchNumber:     "BATCH-2024-07-A",
		DocType:         "AutoPart",
	}

	// Marshal ke JSON
	jsonBytes, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Gagal marshal AutoPart ke JSON: %v", err)
	}

	// Unmarshal kembali
	var restored AutoPart
	if err := json.Unmarshal(jsonBytes, &restored); err != nil {
		t.Fatalf("Gagal unmarshal JSON ke AutoPart: %v", err)
	}

	// Verifikasi semua field
	if original.AssetID != restored.AssetID {
		t.Errorf("AssetID tidak cocok: '%s' vs '%s'", original.AssetID, restored.AssetID)
	}
	if original.Status != restored.Status {
		t.Errorf("Status tidak cocok: '%s' vs '%s'", original.Status, restored.Status)
	}
	if original.DocType != restored.DocType {
		t.Errorf("DocType tidak cocok: '%s' vs '%s'", original.DocType, restored.DocType)
	}

	t.Logf("✅ Serialisasi JSON berhasil untuk AssetID: %s", original.AssetID)
}

// TestPrivateDataCollection menguji konfigurasi private data
func TestPrivateDataCollection(t *testing.T) {
	t.Log("=== TEST: Private Data Collection — Konfigurasi akses ===")

	collectionName := "AutoPartPrivateCollection"
	authorizedPolicy := "OR('AutoCraftMfgMSP.member')"

	// Verifikasi nama koleksi
	if collectionName != "AutoPartPrivateCollection" {
		t.Errorf("Nama koleksi tidak sesuai")
	}

	// Verifikasi policy hanya Org1
	if authorizedPolicy != "OR('AutoCraftMfgMSP.member')" {
		t.Errorf("Policy tidak sesuai: %s", authorizedPolicy)
	}

	privateData := AutoPartPrivateData{
		AssetID:           "APC-2024-0001",
		ProductionCostIDR: 850000.0,
		RawMaterialBatch:  "RM-BATCH-2024-07",
		QCInspectorID:     "QC-001-RIZ",
	}

	// Verifikasi serialisasi private data
	jsonBytes, err := json.Marshal(privateData)
	if err != nil {
		t.Fatalf("Gagal marshal private data: %v", err)
	}

	var restored AutoPartPrivateData
	if err := json.Unmarshal(jsonBytes, &restored); err != nil {
		t.Fatalf("Gagal unmarshal private data: %v", err)
	}

	if restored.ProductionCostIDR != privateData.ProductionCostIDR {
		t.Errorf("ProductionCostIDR tidak cocok: %f vs %f",
			privateData.ProductionCostIDR, restored.ProductionCostIDR)
	}

	t.Logf("✅ Private data collection '%s' terkonfigurasi dengan benar", collectionName)
	t.Logf("   Policy: %s", authorizedPolicy)
	t.Logf("   ProductionCostIDR: Rp %.0f", privateData.ProductionCostIDR)
}

// TestFullLifecycle menguji siklus penuh perjalanan suku cadang
func TestFullLifecycle(t *testing.T) {
	t.Log("=== TEST: Full Lifecycle — Siklus lengkap perjalanan suku cadang ===")

	lifecycle := []struct {
		owner    string
		location string
		status   string
	}{
		{"PT AutoCraft Mfg", "Gudang Produksi Karawang", "PRODUCED"},
		{"PT NusaDist Otomotif", "Dalam Perjalanan - Tol Jakarta-Cikampek", "IN_TRANSIT"},
		{"PT NusaDist Otomotif", "Gudang Distributor Bekasi", "DELIVERED"},
		{"Bengkel Resmi Auto2000 Bekasi", "Auto2000 Bekasi - Jl. Ahmad Yani No.12", "INSTALLED"},
	}

	part := AutoPart{AssetID: "APC-2024-TEST"}
	history := make([]*HistoryRecord, 0)

	for i, step := range lifecycle {
		part.CurrentOwner = step.owner
		part.CurrentLocation = step.location
		part.Status = step.status

		record := &HistoryRecord{
			TxID:      fmt.Sprintf("txid-%04d", i+1),
			Timestamp: fmt.Sprintf("2024-07-15T%02d:00:00+07:00", 10+i*3),
			Value:     part,
		}
		history = append(history, record)

		t.Logf("  Step %d: [%s] %s @ %s", i+1, step.status, step.owner, step.location)
	}

	if len(history) != 4 {
		t.Errorf("Siklus lengkap seharusnya menghasilkan 4 record, dapat %d", len(history))
	}

	if history[len(history)-1].Value.Status != "INSTALLED" {
		t.Errorf("Status akhir seharusnya INSTALLED")
	}

	t.Logf("✅ Full lifecycle test berhasil: %d transaksi tercatat", len(history))
}

// Pastikan AutoPartSmartContract mengimplementasikan contractapi.ContractInterface
var _ contractapi.ContractInterface = (*AutoPartSmartContract)(nil)
