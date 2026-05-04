package enginev1

// PayloadAttributesV4 extends PayloadAttributesV3 with the Amsterdam slotNumber
// field used by engine_forkchoiceUpdatedV4.
type PayloadAttributesV4 struct {
	Timestamp             uint64
	PrevRandao            []byte
	SuggestedFeeRecipient []byte
	Withdrawals           []*Withdrawal
	ParentBeaconBlockRoot []byte
	SlotNumber            uint64
}

// BlobCellsAndProofsV1 is the engine_getBlobsV4 response item. Nil entries in
// BlobCells and Proofs represent JSON null values for unavailable cells.
type BlobCellsAndProofsV1 struct {
	BlobCells [][]byte
	Proofs    [][]byte
}
