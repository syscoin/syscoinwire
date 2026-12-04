// Copyright (c) 2013-2016 The btcsuite developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package wire

import (
    "bytes"
    "fmt"
    "io"

    "github.com/btcsuite/btcd/wire"
)
const (
    HASH_SIZE = 32
    MAX_NEVM_BLOCK_SIZE = 33554432 // 32 MB
)

// NEVMAddressEntry represents an entry with an address and collateralHeight.
type NEVMAddressEntry struct {
    Address          []byte
    CollateralHeight uint32
}
// NEVMAddressUpdateEntry represents an update entry with old and new addresses.
type NEVMAddressUpdateEntry struct {
    OldAddress []byte
    NewAddress []byte
    CollateralHeight uint32
}
// NEVMRemoveEntry represents an entry with an address to be removed.
type NEVMRemoveEntry struct {
    Address []byte
}
// NEVMAddressDiff holds the differences in the NEVM address list for masternodes.
type NEVMAddressDiff struct {
    AddedMNNEVM   []NEVMAddressEntry
    UpdatedMNNEVM []NEVMAddressUpdateEntry
    RemovedMNNEVM []NEVMRemoveEntry
}

type NEVMBlockWire struct {
    NEVMBlockHash []byte
    TxRoot        []byte
    ReceiptRoot   []byte
    NEVMBlockData []byte
    SYSBlockHash  []byte
    VersionHashes [][]byte
    Diff          NEVMAddressDiff
    // BTCPrevHash is the auxpow parent prev-block hash selected by Syscoin chainlocks (CL receipt).
    // It is appended at the end of the wire payload.
    BTCPrevHash   []byte
}

type NEVMDisconnectBlockWire struct {
    SYSBlockHash  []byte
    Diff          NEVMAddressDiff
}


func (a *NEVMAddressEntry) Deserialize(r io.Reader) error {
    var err error
    a.Address, err = wire.ReadVarBytes(r, 0, HASH_SIZE, "Address")
    if err != nil {
        return err
    }
    a.CollateralHeight, err = binarySerializer.Uint32(r, littleEndian)
    if err != nil {
        return err
    }
    return nil
}

func (a *NEVMAddressEntry) Serialize(w io.Writer) error {
    err := wire.WriteVarBytes(w, 0, a.Address)
    if err != nil {
        return err
    }
    err = binarySerializer.PutUint32(w, littleEndian, a.CollateralHeight)
    if err != nil {
        return err
    }
    return nil
}

func (a *NEVMAddressUpdateEntry) Deserialize(r io.Reader) error {
    var err error
    a.OldAddress, err = wire.ReadVarBytes(r, 0, HASH_SIZE, "OldAddress")
    if err != nil {
        return err
    }
    a.NewAddress, err = wire.ReadVarBytes(r, 0, HASH_SIZE, "NewAddress")
    if err != nil {
        return err
    }
    a.CollateralHeight, err = binarySerializer.Uint32(r, littleEndian)
    if err != nil {
        return err
    }
    return nil
}

func (a *NEVMAddressUpdateEntry) Serialize(w io.Writer) error {
    err := wire.WriteVarBytes(w, 0, a.OldAddress)
    if err != nil {
        return err
    }
    err = wire.WriteVarBytes(w, 0, a.NewAddress)
    if err != nil {
        return err
    }
    err = binarySerializer.PutUint32(w, littleEndian, a.CollateralHeight)
    if err != nil {
        return err
    }
    return nil
}

func (a *NEVMRemoveEntry) Deserialize(r io.Reader) error {
    var err error
    a.Address, err = wire.ReadVarBytes(r, 0, HASH_SIZE, "Address")
    if err != nil {
        return err
    }
    return nil
}

func (a *NEVMRemoveEntry) Serialize(w io.Writer) error {
    err := wire.WriteVarBytes(w, 0, a.Address)
    if err != nil {
        return err
    }
    return nil
}

// Core bounds CompactSize values at 32 Mi. Check the minimum encoding
// against a framed reader, and grow the slice only as elements arrive.
func readNEVMVector[T any](r io.Reader, minBytes uint64, read func(*T, io.Reader) error) ([]T, error) {
	count, err := wire.ReadVarInt(r, 0)
	if err != nil {
		return nil, err
	}
	if count > 0x02000000 {
		return nil, fmt.Errorf("NEVM vector count %d exceeds CompactSize limit", count)
	}
	if frame, ok := r.(interface{ Len() int }); ok && count > uint64(frame.Len())/minBytes {
		return nil, io.ErrUnexpectedEOF
	}
	entries := make([]T, 0, min(count, 64))
	for i := uint64(0); i < count; i++ {
		var entry T
		if err := read(&entry, r); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func readNEVMBlockData(r io.Reader) ([]byte, error) {
	size, err := wire.ReadVarInt(r, 0)
	if err != nil {
		return nil, err
	}
	if size > MAX_NEVM_BLOCK_SIZE {
		return nil, fmt.Errorf("NEVM block size %d exceeds maximum", size)
	}
	if frame, ok := r.(interface{ Len() int }); ok {
		if size > uint64(frame.Len()) {
			return nil, io.ErrUnexpectedEOF
		}
		data := make([]byte, size)
		_, err = io.ReadFull(r, data)
		return data, err
	}
	if size == 0 {
		return []byte{}, nil
	}
	var data bytes.Buffer
	if _, err = io.CopyN(&data, r, int64(size)); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

func (d *NEVMAddressDiff) Deserialize(r io.Reader) error {
	// A variable-length address occupies at least its CompactSize prefix.
	added, err := readNEVMVector(r, 5, (*NEVMAddressEntry).Deserialize)
	if err != nil {
		return err
	}
	updated, err := readNEVMVector(r, 6, (*NEVMAddressUpdateEntry).Deserialize)
	if err != nil {
		return err
	}
	removed, err := readNEVMVector(r, 1, (*NEVMRemoveEntry).Deserialize)
	if err != nil {
		return err
	}
	*d = NEVMAddressDiff{AddedMNNEVM: added, UpdatedMNNEVM: updated, RemovedMNNEVM: removed}
	return nil
}

func (d *NEVMAddressDiff) Serialize(w io.Writer) error {
    var err error

    // Serialize AddedMNNEVM
    err = wire.WriteVarInt(w, 0, uint64(len(d.AddedMNNEVM)))
    if err != nil {
        return err
    }
    for i := range d.AddedMNNEVM {
        err = d.AddedMNNEVM[i].Serialize(w)
        if err != nil {
            return err
        }
    }

    // Serialize UpdatedMNNEVM
    err = wire.WriteVarInt(w, 0, uint64(len(d.UpdatedMNNEVM)))
    if err != nil {
        return err
    }
    for i := range d.UpdatedMNNEVM {
        err = d.UpdatedMNNEVM[i].Serialize(w)
        if err != nil {
            return err
        }
    }

    // Serialize RemovedMNNEVM
    err = wire.WriteVarInt(w, 0, uint64(len(d.RemovedMNNEVM)))
    if err != nil {
        return err
    }
    for i := range d.RemovedMNNEVM {
        err = d.RemovedMNNEVM[i].Serialize(w)
        if err != nil {
            return err
        }
    }

    return nil
}

func (a *NEVMBlockWire) Deserialize(r io.Reader) error {
    var err error

    // Deserialize NEVMBlockHash
    a.NEVMBlockHash = make([]byte, HASH_SIZE)
    _, err = io.ReadFull(r, a.NEVMBlockHash)
    if err != nil {
        return err
    }

    // Deserialize TxRoot
    a.TxRoot = make([]byte, HASH_SIZE)
    _, err = io.ReadFull(r, a.TxRoot)
    if err != nil {
        return err
    }

    // Deserialize ReceiptRoot
    a.ReceiptRoot = make([]byte, HASH_SIZE)
    _, err = io.ReadFull(r, a.ReceiptRoot)
    if err != nil {
        return err
    }

    // Deserialize NEVMBlockData
    a.NEVMBlockData, err = readNEVMBlockData(r)
    if err != nil {
        return err
    }

    // Deserialize SYSBlockHash
    a.SYSBlockHash = make([]byte, HASH_SIZE)
    _, err = io.ReadFull(r, a.SYSBlockHash)
    if err != nil {
        return err
    }

    // Deserialize VersionHashes
    a.VersionHashes, err = readNEVMVector(r, 1, func(hash *[]byte, r io.Reader) error {
        data, err := wire.ReadVarBytes(r, 0, HASH_SIZE, "VersionHash")
        *hash = data
        return err
    })
    if err != nil {
        return err
    }

    // Deserialize Diff
    a.Diff = NEVMAddressDiff{}
    err = a.Diff.Deserialize(r)
    if err != nil {
        return err
    }

    // Deserialize BTCPrevHash (fixed 32 bytes, trailing)
    a.BTCPrevHash = make([]byte, HASH_SIZE)
    _, err = io.ReadFull(r, a.BTCPrevHash)
    if err != nil {
        return err
    }

    return nil
}


func (a *NEVMBlockWire) Serialize(w io.Writer) error {
	var err error

	// NEVMBlockHash
	if _, err = w.Write(a.NEVMBlockHash[:]); err != nil {
		return err
	}

	// TxRoot
	if _, err = w.Write(a.TxRoot[:]); err != nil {
		return err
	}

	// ReceiptRoot
	if _, err = w.Write(a.ReceiptRoot[:]); err != nil {
		return err
	}

	// NEVMBlockData
	if err = wire.WriteVarBytes(w, 0, a.NEVMBlockData); err != nil {
		return err
	}

	// SYSBlockHash
	if _, err = w.Write(a.SYSBlockHash[:]); err != nil {
		return err
	}

	// VersionHashes (slice of byte slices)
	if err = wire.WriteVarInt(w, 0, uint64(len(a.VersionHashes))); err != nil {
		return err
	}
	for _, vh := range a.VersionHashes {
		if err = wire.WriteVarBytes(w, 0, vh); err != nil {
			return err
		}
	}

	// Diff
	if err = a.Diff.Serialize(w); err != nil {
		return err
	}

	// BTCPrevHash (fixed 32 bytes, trailing)
	if len(a.BTCPrevHash) == 0 {
		a.BTCPrevHash = make([]byte, HASH_SIZE)
	}
	if _, err = w.Write(a.BTCPrevHash[:]); err != nil {
		return err
	}

	return nil
}

func (a *NEVMDisconnectBlockWire) Deserialize(r io.Reader) error {
    var err error

    // Deserialize SYSBlockHash
    a.SYSBlockHash = make([]byte, HASH_SIZE)
    _, err = io.ReadFull(r, a.SYSBlockHash)
    if err != nil {
        return err
    }

    // Deserialize Diff
    a.Diff = NEVMAddressDiff{}
    err = a.Diff.Deserialize(r)
    if err != nil {
        return err
    }

    return nil
}
func (a *NEVMDisconnectBlockWire) Serialize(w io.Writer) error {
    var err error

    // Serialize SYSBlockHash
    _, err = w.Write(a.SYSBlockHash[:])
    if err != nil {
        return err
    }

    // Serialize Diff
    err = a.Diff.Serialize(w)
    if err != nil {
        return err
    }

    return nil
}

