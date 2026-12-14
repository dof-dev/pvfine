package pvf

import "bytes"

type stringPoolMigration struct {
	migratedStrings int
}

func hasASCIIPoolStrings(raw []byte) bool {
	for _, b := range raw {
		if b != 0 {
			return true
		}
	}
	return false
}

func (a *Archive) needsStringPoolNormalization() bool {
	if !a.ContentRules().UTF16Only || len(a.strA) == 0 {
		return false
	}
	// Never migrate an unknown paged client's populated ASCII pool blindly.
	if a.format.id == FormatPaged && hasASCIIPoolStrings(a.strA) {
		return false
	}
	return true
}

// normalizeStringPools repairs archives written by older versions of
// the editor. Retail Paged110 archives keep all referenced strings in sTrW;
// an older save could append new ASCII strings to sTrA and leave even offsets
// in file entries and TypeScript payloads. The client accepts the container but
// can crash when it resolves one of those newly added item scripts.
func (a *Archive) normalizeStringPools() error {
	_, _, err := a.normalizeStringPoolsWithRollback()
	return err
}

func (a *Archive) normalizeStringPoolsWithRollback() (*stringPoolMigration, func(), error) {
	if !a.needsStringPoolNormalization() {
		return nil, nil, nil
	}

	type itemOffsetEdit struct {
		index            int
		nameOff, pathOff int32
	}
	type overlayEdit struct {
		index   int32
		hadPrev bool
		prev    []byte
	}

	origStrA := a.strA
	origStrWLen := len(a.strW)
	origStrWNil := a.strW == nil
	origPoolsDirty := a.poolsDirty
	origMutationsLen := len(a.mutations)
	var itemEdits []itemOffsetEdit
	var overlayEdits []overlayEdit

	rollback := func() {
		a.cacheMu.Lock()
		a.strA = origStrA
		if origStrWNil && origStrWLen == 0 {
			a.strW = nil
		} else {
			a.strW = a.strW[:origStrWLen]
		}
		a.strAIdx = nil
		a.strWIdx = nil
		a.resolveCache = map[int32]string{}
		a.resolveCacheOrder = nil
		a.resolveCacheBytes = 0
		a.poolsDirty = origPoolsDirty
		a.cacheMu.Unlock()

		for _, edit := range itemEdits {
			a.items[edit.index].nameOff = edit.nameOff
			a.items[edit.index].pathOff = edit.pathOff
		}
		for _, edit := range overlayEdits {
			if edit.hadPrev {
				a.overlay[edit.index] = edit.prev
			} else {
				delete(a.overlay, edit.index)
			}
		}
		if origMutationsLen <= len(a.mutations) {
			a.mutations = a.mutations[:origMutationsLen]
		}
	}

	a.cacheMu.Lock()
	a.ensureStringIndexesLocked()
	remap := make(map[int32]int32)
	for pos := 0; pos < len(a.strA); {
		end := bytes.IndexByte(a.strA[pos:], 0)
		valueEnd := len(a.strA)
		if end >= 0 {
			valueEnd = pos + end
		}
		if valueEnd > pos {
			value := string(a.strA[pos:valueEnd])
			oldOffset := int32(pos << 1)
			newOffset, exists := a.strWIdx[value]
			if !exists {
				newOffset = a.appendUTF16StringLocked(value)
			}
			remap[oldOffset] = newOffset
		}
		if end < 0 {
			break
		}
		pos = valueEnd + 1
	}
	a.strA = nil
	a.strAIdx = map[string]int32{}
	a.resolveCache = map[int32]string{}
	a.resolveCacheOrder = nil
	a.resolveCacheBytes = 0
	a.poolsDirty = true
	a.cacheMu.Unlock()

	remapOffset := func(offset int32) (int32, bool) {
		mapped, ok := remap[offset]
		return mapped, ok
	}
	for index := range a.items {
		item := &a.items[index]
		origName, origPath := item.nameOff, item.pathOff
		changed := false
		if mapped, ok := remapOffset(item.nameOff); ok {
			item.nameOff = mapped
			changed = true
		}
		if mapped, ok := remapOffset(item.pathOff); ok {
			item.pathOff = mapped
			changed = true
		}
		if changed {
			itemEdits = append(itemEdits, itemOffsetEdit{index: index, nameOff: origName, pathOff: origPath})
		}
	}

	for index := range a.items {
		if a.items[index].typ != TypeScript {
			continue
		}
		raw, err := a.RawBytes(int32(index))
		if err != nil {
			rollback()
			return nil, nil, err
		}
		if len(raw) == 0 || len(raw)%5 != 0 {
			continue
		}
		updated := append([]byte(nil), raw...)
		changed := false
		for pos := 0; pos+5 <= len(updated); pos += 5 {
			tokenType := updated[pos]
			if tokenType != 3 && tokenType != 5 && tokenType != 6 &&
				tokenType != 7 && tokenType != 8 && tokenType != 10 {
				continue
			}
			oldOffset := int32(uint32(updated[pos+1]) |
				uint32(updated[pos+2])<<8 |
				uint32(updated[pos+3])<<16 |
				uint32(updated[pos+4])<<24)
			mapped, ok := remapOffset(oldOffset)
			if !ok {
				continue
			}
			updated[pos+1] = byte(mapped)
			updated[pos+2] = byte(mapped >> 8)
			updated[pos+3] = byte(mapped >> 16)
			updated[pos+4] = byte(mapped >> 24)
			changed = true
		}
		if changed {
			prev, hadPrev := a.overlay[int32(index)]
			if err := a.SetRawBytes(int32(index), updated); err != nil {
				rollback()
				return nil, nil, err
			}
			overlayEdits = append(overlayEdits, overlayEdit{index: int32(index), hadPrev: hadPrev, prev: prev})
		}
	}
	return &stringPoolMigration{migratedStrings: len(remap)}, rollback, nil
}
