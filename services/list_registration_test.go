package services

import (
	"fmt"
	"strings"
	"testing"

	"pvfine/internal/pvf"
)

func TestArchiveServiceRegisterFileToList(t *testing.T) {
	a := pvf.New()
	fileIndex := mustAddText(t, a, "equipment/character/new.equ", "[name]\n`新装备`", pvf.TypeScript)
	mustAddText(t, a, "equipment/character/old.equ", "[name]\n`旧装备`", pvf.TypeScript)
	mustAddText(t, a, "equipment/equipment.lst", "1008 `character/old.equ`", pvf.TypeScript)

	c := NewCore()
	if err := c.setArchive(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.closeArchive)
	service := NewArchiveService(c)

	options, err := service.ListRegistrationOptions(fileIndex)
	if err != nil {
		t.Fatal(err)
	}
	if len(options.Targets) == 0 {
		t.Fatal("no list registration targets")
	}
	var target *ListRegistrationTarget
	for _, candidate := range options.Targets {
		if candidate.ListPath == "equipment/equipment.lst" {
			target = candidate
			break
		}
	}
	if target == nil {
		t.Fatalf("equipment target missing: %#v", options.Targets)
	}
	if target.EntryPath != "character/new.equ" || target.SuggestedID != "1009" {
		t.Fatalf("target = %#v", target)
	}

	registration, err := service.RegisterFileToList(fileIndex, target.ListPath, target.SuggestedID)
	if err != nil {
		t.Fatal(err)
	}
	if registration.ListPath != target.ListPath || registration.EntryPath != target.EntryPath {
		t.Fatalf("registration = %#v", registration)
	}
	listIndex, ok := a.Find("equipment/equipment.lst")
	if !ok {
		t.Fatal("equipment list disappeared")
	}
	pairs, err := a.ListPairs(listIndex)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, pair := range pairs {
		if pair.ID == "1009" && strings.EqualFold(pair.Path, "character/new.equ") {
			found = true
		}
	}
	if !found {
		t.Fatalf("registered pair missing: %#v", pairs)
	}
	if _, err := service.RegisterFileToList(fileIndex, target.ListPath, "1010"); err == nil {
		t.Fatal("duplicate file registration succeeded")
	}
}

func TestArchiveServiceIndexHashTargetsRequirePaged110(t *testing.T) {
	c := NewCore()
	a := pvf.New()
	if err := c.setArchive(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.closeArchive)
	if _, err := NewArchiveService(c).IndexHashTargets(); err == nil {
		t.Fatal("non-Paged110 archive exposed indexhash targets")
	}
}

func TestArchiveServiceTopLevelListAutoDiscovery(t *testing.T) {
	a := pvf.New()
	fileIndex := mustAddText(t, a, "customtop/sub/item.act", "[name]\n`自定义项`", pvf.TypeScript)
	mustAddText(t, a, "customtop/customtop.lst", "10 `sub/old.act`", pvf.TypeScript)
	mustAddText(t, a, "pagedtop/unit.act", "[name]\n`分页顶层`", pvf.TypeScript)
	mustAddText(t, a, "list/pagedtop.lst", "20 `pagedtop/old.act`", pvf.TypeScript)
	mustAddText(t, a, "list/orphan.lst", "30 `orphan/old.act`", pvf.TypeScript)
	mustAddText(t, a, "equipment/equipment.lst", "100 `a.equ`", pvf.TypeScript)

	c := NewCore()
	if err := c.setArchive(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.closeArchive)
	service := NewArchiveService(c)

	options, err := service.ListRegistrationOptions(fileIndex)
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]int)
	for _, target := range options.Targets {
		seen[target.ListPath]++
	}
	if seen["customtop/customtop.lst"] != 1 {
		t.Fatalf("expected customtop/customtop.lst once, got targets=%#v", options.Targets)
	}
	if seen["list/pagedtop.lst"] != 1 {
		t.Fatalf("expected list/pagedtop.lst once, got targets=%#v", options.Targets)
	}
	if seen["list/orphan.lst"] != 0 {
		t.Fatalf("unexpected orphan list without matching top folder: targets=%#v", options.Targets)
	}
	if seen["equipment/equipment.lst"] != 1 {
		t.Fatalf("expected equipment/equipment.lst deduplicated once, got %d", seen["equipment/equipment.lst"])
	}
	if options.Targets[0].ListPath != "customtop/customtop.lst" || options.Targets[0].SuggestedID != "11" {
		t.Fatalf("top ranked target = %#v", options.Targets[0])
	}
}

func TestArchiveServiceAICJobRangeRegistration(t *testing.T) {
	a := pvf.New()
	// Display name contains spaces and a trailing number ("APC 2") to verify
	// token-based parsing instead of whitespace splitting.
	fileIndex := mustAddText(t, a, "aicharacter/swordman/xilan.aic", "[minimum info]\n`西岚 - 剑圣 2`\t1\t2\t0\t1\t40\n[/minimum info]", pvf.TypeScript)
	mustAddText(t, a, "aicharacter/aicharacter.lst", "1 `swordman/a.aic`\n5001 `swordman/b.aic`\n5002 `swordman/c.aic`", pvf.TypeScript)

	c := NewCore()
	if err := c.setArchive(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.closeArchive)
	service := NewArchiveService(c)

	options, err := service.ListRegistrationOptions(fileIndex)
	if err != nil {
		t.Fatal(err)
	}
	if len(options.Targets) == 0 || options.Targets[0].ListPath != "aicharacter/aicharacter.lst" {
		t.Fatalf("targets = %#v", options.Targets)
	}
	// Job 1 owns [5001, 10000]; 5001 and 5002 are occupied -> smallest unused is 5003.
	if options.Targets[0].SuggestedID != "5003" || options.Targets[0].UnavailableReason != "" {
		t.Fatalf("target = %#v", options.Targets[0])
	}

	// Out-of-range id must be rejected.
	if _, err := service.RegisterFileToList(fileIndex, "aicharacter/aicharacter.lst", "2"); err == nil {
		t.Fatal("expected out-of-range id to be rejected")
	}

	// In-range id succeeds.
	reg, err := service.RegisterFileToList(fileIndex, "aicharacter/aicharacter.lst", "5010")
	if err != nil {
		t.Fatalf("in-range registration failed: %v", err)
	}
	if reg.ID != "5010" || reg.EntryPath != "swordman/xilan.aic" {
		t.Fatalf("registration = %#v", reg)
	}
}

func TestArchiveServiceAICJobRangeFull(t *testing.T) {
	a := pvf.New()
	fileIndex := mustAddText(t, a, "aicharacter/swordman/full.aic", "[minimum info]\n`满员测试`\t0\t2\n[/minimum info]", pvf.TypeScript)
	var sb strings.Builder
	for id := 1; id <= aicJobIDRangeSize; id++ {
		fmt.Fprintf(&sb, "%d `swordman/u%d.aic`\n", id, id)
	}
	mustAddText(t, a, "aicharacter/aicharacter.lst", sb.String(), pvf.TypeScript)

	c := NewCore()
	if err := c.setArchive(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.closeArchive)
	service := NewArchiveService(c)

	options, err := service.ListRegistrationOptions(fileIndex)
	if err != nil {
		t.Fatal(err)
	}
	target := options.Targets[0]
	if target.SuggestedID != "" || !strings.Contains(target.UnavailableReason, "无可用编号") {
		t.Fatalf("expected full range unavailable target, got %#v", target)
	}
	if _, err := service.RegisterFileToList(fileIndex, "aicharacter/aicharacter.lst", "5001"); err == nil || !strings.Contains(err.Error(), "无可用编号") {
		t.Fatalf("expected full range error, got %v", err)
	}
}
