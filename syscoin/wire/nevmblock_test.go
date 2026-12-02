package wire

import (
	"bytes"
	"crypto/rand"
	"io"
	"reflect"
	"testing"
)

func randomBytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func TestNEVMBlockWire_SerializeDeserialize(t *testing.T) {
	original := NEVMBlockWire{
		NEVMBlockHash: randomBytes(HASH_SIZE),
		TxRoot:        randomBytes(HASH_SIZE),
		ReceiptRoot:   randomBytes(HASH_SIZE),
		NEVMBlockData: randomBytes(MAX_NEVM_BLOCK_SIZE),
		SYSBlockHash:  randomBytes(HASH_SIZE),
		VersionHashes: [][]byte{
			randomBytes(HASH_SIZE),
			randomBytes(HASH_SIZE),
		},
		BTCPrevHash: randomBytes(HASH_SIZE),
		Diff: NEVMAddressDiff{
			AddedMNNEVM: []NEVMAddressEntry{
				{Address: randomBytes(HASH_SIZE), CollateralHeight: 0},
			},
			UpdatedMNNEVM: []NEVMAddressUpdateEntry{
				{OldAddress: randomBytes(HASH_SIZE), NewAddress: randomBytes(HASH_SIZE), CollateralHeight: 4294967295},
			},
			RemovedMNNEVM: []NEVMRemoveEntry{
				{Address: randomBytes(HASH_SIZE)},
			},
		},
	}

	var buf bytes.Buffer
	if err := original.Serialize(&buf); err != nil {
		t.Fatalf("Serialize failed: %v", err)
	}

	var deserialized NEVMBlockWire
	if err := deserialized.Deserialize(&buf); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}

	if !reflect.DeepEqual(original, deserialized) {
		t.Errorf("Mismatch after deserialize. Got %+v, want %+v", deserialized, original)
	}
}

func TestNEVMDisconnectBlockWire_SerializeDeserialize(t *testing.T) {
	original := NEVMDisconnectBlockWire{
		SYSBlockHash: randomBytes(HASH_SIZE),
		Diff: NEVMAddressDiff{
			AddedMNNEVM:   []NEVMAddressEntry{{Address: randomBytes(HASH_SIZE), CollateralHeight: 123456}},
			UpdatedMNNEVM: []NEVMAddressUpdateEntry{{OldAddress: randomBytes(HASH_SIZE), NewAddress: randomBytes(HASH_SIZE), CollateralHeight: 654321}},
			RemovedMNNEVM: []NEVMRemoveEntry{{Address: randomBytes(HASH_SIZE)}},
		},
	}

	var buf bytes.Buffer
	if err := original.Serialize(&buf); err != nil {
		t.Fatalf("Serialize failed: %v", err)
	}

	var deserialized NEVMDisconnectBlockWire
	if err := deserialized.Deserialize(&buf); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}

	if !reflect.DeepEqual(original, deserialized) {
		t.Errorf("Mismatch after deserialize. Got %+v, want %+v", deserialized, original)
	}
}

func TestNEVMShortStreamLeavesDiffUnchanged(t *testing.T) {
	original := NEVMAddressDiff{RemovedMNNEVM: []NEVMRemoveEntry{{Address: []byte{1}}}}
	for _, data := range [][]byte{{1}, {0, 1}, {0, 0, 1}} {
		for _, reader := range []io.Reader{bytes.NewReader(data), io.LimitReader(bytes.NewReader(data), int64(len(data)))} {
			diff := original
			if err := diff.Deserialize(reader); err == nil || !reflect.DeepEqual(diff, original) {
				t.Fatalf("short stream changed address diff: %v, %v", diff, err)
			}
		}
	}
}

func TestNEVMBlockDataStream(t *testing.T) {
	for _, data := range [][]byte{{0}, {3, 1, 2, 3}, {3, 1, 2}} {
		for _, reader := range []io.Reader{bytes.NewReader(data), io.LimitReader(bytes.NewReader(data), int64(len(data)))} {
			got, err := readNEVMBlockData(reader)
			if int(data[0]) != len(data)-1 {
				if err == nil {
					t.Fatal("truncated data accepted")
				}
			} else if err != nil || !bytes.Equal(got, data[1:]) {
				t.Fatalf("data %x: got %x, %v", data, got, err)
			}
		}
	}
}
