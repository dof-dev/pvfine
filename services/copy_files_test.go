package services

import (
	"bytes"
	"testing"

	"pvfine/internal/pvf"
)

func TestArchiveServiceCopyFilesUniqueNamingAndRawBytes(t *testing.T) {
	a := pvf.New()
	rawUTF16 := []byte{0xFF, 0xFE, 'a', 0x00, 'b', 0x00}
	strIdx := a.AddFile("string/sample.str", rawUTF16, pvf.TypeUnicode)
	noExtIdx := a.AddFile("docs/readme", []byte("hello"), pvf.TypeScript)

	c := NewCore()
	if err := c.setArchive(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.closeArchive)
	service := NewArchiveService(c)

	// First batch copy duplicates both files and deduplicates repeated indexes.
	nodes, err := service.CopyFiles([]int32{strIdx, strIdx, noExtIdx})
	if err != nil {
		t.Fatalf("CopyFiles failed: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("copied count = %d, want 2", len(nodes))
	}
	if nodes[0].Path != "string/sample_copy.str" || nodes[0].DataType != pvf.TypeUnicode || nodes[0].Size != int32(len(rawUTF16)) {
		t.Fatalf("first copy node = %#v", nodes[0])
	}
	if nodes[1].Path != "docs/readme_copy" || nodes[1].DataType != pvf.TypeScript {
		t.Fatalf("second copy node = %#v", nodes[1])
	}
	gotRaw, err := c.archive.RawBytes(nodes[0].FileIndex)
	if err != nil || !bytes.Equal(gotRaw, rawUTF16) {
		t.Fatalf("copied raw bytes = %x, err=%v, want %x", gotRaw, err, rawUTF16)
	}

	// Second copy of the same file increments to _copy2.
	second, err := service.CopyFiles([]int32{strIdx})
	if err != nil {
		t.Fatalf("second CopyFiles failed: %v", err)
	}
	if len(second) != 1 || second[0].Path != "string/sample_copy2.str" {
		t.Fatalf("second copy = %#v", second)
	}
}

func TestArchiveServiceCopyFilesAtomicValidation(t *testing.T) {
	a := pvf.New()
	validIdx := a.AddFile("equipment/test.equ", []byte("data"), pvf.TypeScript)
	beforeCount := a.FileCount()

	c := NewCore()
	if err := c.setArchive(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.closeArchive)
	service := NewArchiveService(c)

	if _, err := service.CopyFiles([]int32{validIdx, 9999}); err == nil {
		t.Fatal("expected error for out-of-range index")
	}
	if c.archive.FileCount() != beforeCount {
		t.Fatalf("archive mutated on failed CopyFiles: count=%d want=%d", c.archive.FileCount(), beforeCount)
	}
}
