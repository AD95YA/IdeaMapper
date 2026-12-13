package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func buildAttrProto(ns, name string, resID uint64, intVal *uint64) []byte {
	var attr []byte
	if ns != "" {
		attr = protowire.AppendTag(attr, 1, protowire.BytesType)
		attr = protowire.AppendString(attr, ns)
	}
	attr = protowire.AppendTag(attr, 2, protowire.BytesType)
	attr = protowire.AppendString(attr, name)
	if resID != 0 {
		attr = protowire.AppendTag(attr, 5, protowire.VarintType)
		attr = protowire.AppendVarint(attr, resID)
	}
	if intVal != nil {
		prim := protowire.AppendTag(nil, 6, protowire.VarintType)
		prim = protowire.AppendVarint(prim, *intVal)
		item := protowire.AppendTag(nil, 7, protowire.BytesType)
		item = protowire.AppendBytes(item, prim)
		attr = protowire.AppendTag(attr, 6, protowire.BytesType)
		attr = protowire.AppendBytes(attr, item)
	}
	return attr
}

func buildElementNode(name string, attrs [][]byte, children [][]byte) []byte {
	var elem []byte
	elem = protowire.AppendTag(elem, 3, protowire.BytesType)
	elem = protowire.AppendString(elem, name)
	for _, a := range attrs {
		elem = protowire.AppendTag(elem, 4, protowire.BytesType)
		elem = protowire.AppendBytes(elem, a)
	}
	for _, c := range children {
		elem = protowire.AppendTag(elem, 5, protowire.BytesType)
		elem = protowire.AppendBytes(elem, c)
	}
	var node []byte
	node = protowire.AppendTag(node, 1, protowire.BytesType)
	node = protowire.AppendBytes(node, elem)
	return node
}

func sampleManifestProto(minSDK, targetSDK uint64) []byte {
	pkgAttr := buildAttrProto("", "package", 0, nil)
	minAttr := buildAttrProto(androidNS, "minSdkVersion", 0x0101020c, &minSDK)
	targetAttr := buildAttrProto(androidNS, "targetSdkVersion", 0x01010270, &targetSDK)
	usesSDKNode := buildElementNode("uses-sdk", [][]byte{minAttr, targetAttr}, nil)
	appNode := buildElementNode("application", nil, nil)
	return buildElementNode("manifest", [][]byte{pkgAttr}, [][]byte{usesSDKNode, appNode})
}

func TestPatchManifestProto_UpdatesMinSDKAndPreservesSiblings(t *testing.T) {
	orig := sampleManifestProto(21, 36)

	updated, oldSDK, changed, err := patchManifestProto(orig, 24, false)
	if err != nil {
		t.Fatalf("patchManifestProto failed: %v", err)
	}
	if oldSDK != 21 || !changed {
		t.Fatalf("expected oldSDK=21, changed=true; got oldSDK=%d, changed=%v", oldSDK, changed)
	}

	_, verifiedSDK, _, err := patchManifestProto(updated, 0, true)
	if err != nil {
		t.Fatalf("inspect after patch failed: %v", err)
	}
	if verifiedSDK != 24 {
		t.Fatalf("expected verifiedSDK=24, got %d", verifiedSDK)
	}

	// Ensure multi-byte varint expansion (>= 128) cleanly updates outer protobuf lengths.
	expanded, old2, changed2, err := patchManifestProto(updated, 130, false)
	if err != nil {
		t.Fatalf("patchManifestProto varint expansion failed: %v", err)
	}
	if old2 != 24 || !changed2 {
		t.Fatalf("expected old2=24, changed2=true; got old2=%d, changed2=%v", old2, changed2)
	}
	_, verifiedExpanded, _, err := patchManifestProto(expanded, 0, true)
	if err != nil {
		t.Fatalf("inspect after expansion failed: %v", err)
	}
	if verifiedExpanded != 130 {
		t.Fatalf("expected verifiedExpanded=130, got %d", verifiedExpanded)
	}
}

func TestPatchManifestProto_ErrorsWhenUsesSDKMissing(t *testing.T) {
	noUsesSDK := buildElementNode("manifest", nil, [][]byte{buildElementNode("application", nil, nil)})
	if _, _, _, err := patchManifestProto(noUsesSDK, 24, false); err == nil {
		t.Fatal("expected error when <uses-sdk> is absent, got nil")
	}
}

func TestPatchAABFile_StripsMetaInfAndUpdatesManifest(t *testing.T) {
	tmpDir := t.TempDir()
	aabPath := filepath.Join(tmpDir, "test.aab")

	f, err := os.Create(aabPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	entries := map[string][]byte{
		"META-INF/MANIFEST.MF":   []byte("stale sig"),
		"META-INF/UPLOAD.RSA":    []byte("stale rsa"),
		"BundleConfig.pb":        []byte{0x0a, 0x02, 0x31, 0x38},
		manifestEntryPath:        sampleManifestProto(21, 36),
	}
	for name, content := range entries {
		w, werr := zw.Create(name)
		if werr != nil {
			t.Fatal(werr)
		}
		if _, werr := w.Write(content); werr != nil {
			t.Fatal(werr)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	oldSDK, changed, err := patchAABFile(aabPath, 24)
	if err != nil {
		t.Fatalf("patchAABFile failed: %v", err)
	}
	if oldSDK != 21 || !changed {
		t.Fatalf("expected oldSDK=21, changed=true; got oldSDK=%d, changed=%v", oldSDK, changed)
	}

	foundSDK, err := inspectAABMinSDK(aabPath)
	if err != nil {
		t.Fatalf("inspectAABMinSDK failed: %v", err)
	}
	if foundSDK != 24 {
		t.Fatalf("expected minSdkVersion=24, got %d", foundSDK)
	}

	zr, err := zip.OpenReader(aabPath)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, zf := range zr.File {
		if zf.Name == "META-INF/MANIFEST.MF" || zf.Name == "META-INF/UPLOAD.RSA" {
			t.Fatalf("expected stale signature entry %q to be stripped", zf.Name)
		}
	}
}
