// Command patch_aab_minsdk inspects or updates android:minSdkVersion inside
// an Android App Bundle (.aab) protobuf manifest (base/manifest/AndroidManifest.xml).
//
// Fyne CLI v1.7.x hardcodes MinSDK=21 when generating APK/AAB manifests and
// forbids manual <uses-sdk> declarations in AndroidManifest.xml. Google Play
// Console with Play Automatic Protection requires minSdkVersion >= 24.
// This tool rewrites the protobuf XmlNode attribute safely using protowire and
// strips stale META-INF signatures so the bundle can be cleanly signed with jarsigner.
package main

import (
	"archive/zip"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"google.golang.org/protobuf/encoding/protowire"
)

const (
	manifestEntryPath = "base/manifest/AndroidManifest.xml"
	androidNS         = "http://schemas.android.com/apk/res/android"
)

type xmlAttr struct {
	ns       string
	name     string
	rawValue string
	hasRaw   bool
}

func main() {
	aabPath := flag.String("aab", "", "Path to Android App Bundle (.aab)")
	minSDK := flag.Uint64("minsdk", 24, "Target android:minSdkVersion to enforce")
	verifyOnly := flag.Bool("verify-only", false, "Only verify minSdkVersion >= -minsdk without modifying file")
	flag.Parse()

	if strings.TrimSpace(*aabPath) == "" {
		fmt.Fprintln(os.Stderr, "error: -aab path is required")
		os.Exit(2)
	}
	if *minSDK == 0 || *minSDK > 1000 {
		fmt.Fprintf(os.Stderr, "error: invalid -minsdk %d (must be 1..1000)\n", *minSDK)
		os.Exit(2)
	}

	if *verifyOnly {
		foundSDK, err := inspectAABMinSDK(*aabPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "verify failed: %v\n", err)
			os.Exit(1)
		}
		if foundSDK < *minSDK {
			fmt.Fprintf(os.Stderr, "verify failed: minSdkVersion=%d < required %d in %s\n", foundSDK, *minSDK, *aabPath)
			os.Exit(1)
		}
		fmt.Printf("Verified %s: android:minSdkVersion=%d (>= %d)\n", *aabPath, foundSDK, *minSDK)
		return
	}

	oldSDK, changed, err := patchAABFile(*aabPath, *minSDK)
	if err != nil {
		fmt.Fprintf(os.Stderr, "patch failed: %v\n", err)
		os.Exit(1)
	}
	if changed {
		fmt.Printf("Patched %s: android:minSdkVersion %d -> %d (META-INF cleared for jarsigner signing)\n", *aabPath, oldSDK, *minSDK)
	} else {
		fmt.Printf("Unchanged %s: android:minSdkVersion already %d\n", *aabPath, oldSDK)
	}
}

func inspectAABMinSDK(aabPath string) (uint64, error) {
	zr, err := zip.OpenReader(aabPath)
	if err != nil {
		return 0, fmt.Errorf("open aab %q: %w", aabPath, err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		if f.Name != manifestEntryPath {
			continue
		}
		raw, err := readZipEntry(f)
		if err != nil {
			return 0, err
		}
		_, oldSDK, _, err := patchManifestProto(raw, 0, true)
		return oldSDK, err
	}
	return 0, fmt.Errorf("%s not found in %s", manifestEntryPath, aabPath)
}

func patchAABFile(aabPath string, targetSDK uint64) (oldSDK uint64, changed bool, err error) {
	zr, err := zip.OpenReader(aabPath)
	if err != nil {
		return 0, false, fmt.Errorf("open aab %q: %w", aabPath, err)
	}

	absPath, err := filepath.Abs(aabPath)
	if err != nil {
		_ = zr.Close()
		return 0, false, err
	}
	tmpFile, err := os.CreateTemp(filepath.Dir(absPath), "patch-aab-*.aab")
	if err != nil {
		_ = zr.Close()
		return 0, false, fmt.Errorf("create temp aab: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	zw := zip.NewWriter(tmpFile)
	manifestFound := false

	for _, f := range zr.File {
		// Any pre-existing JAR signatures become invalid once the manifest changes.
		if strings.HasPrefix(f.Name, "META-INF/") {
			continue
		}

		data, rerr := readZipEntry(f)
		if rerr != nil {
			_ = zw.Close()
			_ = tmpFile.Close()
			_ = zr.Close()
			return 0, false, rerr
		}

		if f.Name == manifestEntryPath {
			manifestFound = true
			updated, prevSDK, didChange, perr := patchManifestProto(data, targetSDK, false)
			if perr != nil {
				_ = zw.Close()
				_ = tmpFile.Close()
				_ = zr.Close()
				return 0, false, perr
			}
			oldSDK = prevSDK
			changed = didChange
			data = updated
		}

		hdr := f.FileHeader
		hdr.CRC32 = 0
		hdr.CompressedSize = 0
		hdr.CompressedSize64 = 0
		hdr.UncompressedSize = 0
		hdr.UncompressedSize64 = 0
		hdr.Flags &^= 0x8 // clear data descriptor bit; zip.Writer recalculates cleanly

		w, werr := zw.CreateHeader(&hdr)
		if werr != nil {
			_ = zw.Close()
			_ = tmpFile.Close()
			_ = zr.Close()
			return 0, false, fmt.Errorf("create zip entry %q: %w", f.Name, werr)
		}
		if _, werr = w.Write(data); werr != nil {
			_ = zw.Close()
			_ = tmpFile.Close()
			_ = zr.Close()
			return 0, false, fmt.Errorf("write zip entry %q: %w", f.Name, werr)
		}
	}

	if err := zr.Close(); err != nil {
		_ = zw.Close()
		_ = tmpFile.Close()
		return 0, false, err
	}
	if !manifestFound {
		_ = zw.Close()
		_ = tmpFile.Close()
		return 0, false, fmt.Errorf("%s not found in %s", manifestEntryPath, aabPath)
	}
	if err := zw.Close(); err != nil {
		_ = tmpFile.Close()
		return 0, false, fmt.Errorf("finalize zip: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return 0, false, fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Chmod(tmpPath, 0o644); err != nil {
		return 0, false, err
	}
	if err := os.Rename(tmpPath, absPath); err != nil {
		return 0, false, fmt.Errorf("replace %q: %w", aabPath, err)
	}
	cleanup = false
	return oldSDK, changed, nil
}

func readZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("open zip entry %q: %w", f.Name, err)
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("read zip entry %q: %w", f.Name, err)
	}
	return data, nil
}

// patchManifestProto traverses a serialized aapt.pb.XmlNode manifest, locates
// <manifest><uses-sdk android:minSdkVersion="..."/> and reads/updates its SDK version.
func patchManifestProto(data []byte, targetSDK uint64, inspectOnly bool) (out []byte, oldSDK uint64, changed bool, err error) {
	updated, foundSDK, found, err := rewriteXMLNode(data, targetSDK, inspectOnly, true)
	if err != nil {
		return nil, 0, false, err
	}
	if !found {
		return nil, 0, false, errors.New("android:minSdkVersion not found under <manifest><uses-sdk>")
	}
	if inspectOnly {
		return data, foundSDK, false, nil
	}
	return updated, foundSDK, foundSDK != targetSDK, nil
}

func rewriteXMLNode(msg []byte, targetSDK uint64, inspectOnly, isRoot bool) ([]byte, uint64, bool, error) {
	var out []byte
	var foundSDK uint64
	var found bool

	for len(msg) > 0 {
		num, typ, n := protowire.ConsumeTag(msg)
		if n < 0 {
			return nil, 0, false, protowire.ParseError(n)
		}
		rawField, m := consumeRawFieldValue(msg[n:], typ)
		if m < 0 {
			return nil, 0, false, protowire.ParseError(m)
		}

		// XmlNode.element = field 1 (bytes/message)
		if num == 1 && typ == protowire.BytesType {
			elemBytes, k := protowire.ConsumeBytes(rawField)
			if k < 0 {
				return nil, 0, false, protowire.ParseError(k)
			}
			newElem, sdk, ok, err := rewriteXMLElement(elemBytes, targetSDK, inspectOnly, isRoot)
			if err != nil {
				return nil, 0, false, err
			}
			if ok {
				found = true
				foundSDK = sdk
			}
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = protowire.AppendBytes(out, newElem)
			}
		} else if !inspectOnly {
			out = protowire.AppendTag(out, num, typ)
			out = append(out, rawField...)
		}

		msg = msg[n+m:]
	}
	return out, foundSDK, found, nil
}

func rewriteXMLElement(msg []byte, targetSDK uint64, inspectOnly, expectManifest bool) ([]byte, uint64, bool, error) {
	elemName, err := extractElementName(msg)
	if err != nil {
		return nil, 0, false, err
	}
	if expectManifest && elemName != "manifest" {
		return msg, 0, false, fmt.Errorf("unexpected root element %q (expected manifest)", elemName)
	}

	var out []byte
	var foundSDK uint64
	var found bool

	for len(msg) > 0 {
		num, typ, n := protowire.ConsumeTag(msg)
		if n < 0 {
			return nil, 0, false, protowire.ParseError(n)
		}
		rawField, m := consumeRawFieldValue(msg[n:], typ)
		if m < 0 {
			return nil, 0, false, protowire.ParseError(m)
		}

		switch {
		// XmlElement.child = field 5 (XmlNode); descend only inside <manifest>
		case elemName == "manifest" && num == 5 && typ == protowire.BytesType && !found:
			childBytes, k := protowire.ConsumeBytes(rawField)
			if k < 0 {
				return nil, 0, false, protowire.ParseError(k)
			}
			newChild, sdk, ok, err := rewriteXMLNode(childBytes, targetSDK, inspectOnly, false)
			if err != nil {
				return nil, 0, false, err
			}
			if ok {
				found = true
				foundSDK = sdk
			}
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = protowire.AppendBytes(out, newChild)
			}

		// XmlElement.attribute = field 4 (XmlAttribute) on <uses-sdk>
		case elemName == "uses-sdk" && num == 4 && typ == protowire.BytesType && !found:
			attrBytes, k := protowire.ConsumeBytes(rawField)
			if k < 0 {
				return nil, 0, false, protowire.ParseError(k)
			}
			meta, err := parseXMLAttrMeta(attrBytes)
			if err != nil {
				return nil, 0, false, err
			}
			if meta.name == "minSdkVersion" && (meta.ns == "" || meta.ns == androidNS) {
				newAttr, sdk, err := rewriteMinSDKAttr(attrBytes, targetSDK, inspectOnly)
				if err != nil {
					return nil, 0, false, err
				}
				found = true
				foundSDK = sdk
				rawField = protowire.AppendBytes(nil, newAttr)
			}
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = append(out, rawField...)
			}

		default:
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = append(out, rawField...)
			}
		}
		msg = msg[n+m:]
	}
	return out, foundSDK, found, nil
}

func extractElementName(msg []byte) (string, error) {
	for len(msg) > 0 {
		num, typ, n := protowire.ConsumeTag(msg)
		if n < 0 {
			return "", protowire.ParseError(n)
		}
		val, m := consumeRawFieldValue(msg[n:], typ)
		if m < 0 {
			return "", protowire.ParseError(m)
		}
		if num == 3 && typ == protowire.BytesType {
			b, k := protowire.ConsumeBytes(val)
			if k < 0 {
				return "", protowire.ParseError(k)
			}
			return string(b), nil
		}
		msg = msg[n+m:]
	}
	return "", nil
}

func parseXMLAttrMeta(msg []byte) (xmlAttr, error) {
	var meta xmlAttr
	for len(msg) > 0 {
		num, typ, n := protowire.ConsumeTag(msg)
		if n < 0 {
			return meta, protowire.ParseError(n)
		}
		val, m := consumeRawFieldValue(msg[n:], typ)
		if m < 0 {
			return meta, protowire.ParseError(m)
		}
		if typ == protowire.BytesType {
			b, k := protowire.ConsumeBytes(val)
			if k < 0 {
				return meta, protowire.ParseError(k)
			}
			switch num {
			case 1:
				meta.ns = string(b)
			case 2:
				meta.name = string(b)
			case 3:
				meta.rawValue = string(b)
				meta.hasRaw = true
			}
		}
		msg = msg[n+m:]
	}
	return meta, nil
}

func rewriteMinSDKAttr(msg []byte, targetSDK uint64, inspectOnly bool) ([]byte, uint64, error) {
	var out []byte
	var oldSDK uint64
	var hasCompiled bool
	var hasRawString bool

	for len(msg) > 0 {
		num, typ, n := protowire.ConsumeTag(msg)
		if n < 0 {
			return nil, 0, protowire.ParseError(n)
		}
		rawField, m := consumeRawFieldValue(msg[n:], typ)
		if m < 0 {
			return nil, 0, protowire.ParseError(m)
		}

		switch {
		// XmlAttribute.value = field 3 (string)
		case num == 3 && typ == protowire.BytesType:
			b, k := protowire.ConsumeBytes(rawField)
			if k < 0 {
				return nil, 0, protowire.ParseError(k)
			}
			if parsed, perr := strconv.ParseUint(string(b), 10, 64); perr == nil {
				oldSDK = parsed
				hasRawString = true
			}
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = protowire.AppendString(out, strconv.FormatUint(targetSDK, 10))
			}

		// XmlAttribute.compiled_item = field 6 (aapt.pb.Item)
		case num == 6 && typ == protowire.BytesType:
			itemBytes, k := protowire.ConsumeBytes(rawField)
			if k < 0 {
				return nil, 0, protowire.ParseError(k)
			}
			newItem, sdk, ok, err := rewriteItemIntDec(itemBytes, targetSDK, inspectOnly)
			if err != nil {
				return nil, 0, err
			}
			if ok {
				hasCompiled = true
				oldSDK = sdk
			}
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = protowire.AppendBytes(out, newItem)
			}

		default:
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = append(out, rawField...)
			}
		}

		msg = msg[n+m:]
	}

	if !hasCompiled && !hasRawString {
		// Ensure compiled_item exists if attribute lacked it.
		if inspectOnly {
			return nil, 0, errors.New("minSdkVersion attribute missing compiled_item and numeric value")
		}
		prim := protowire.AppendTag(nil, 6, protowire.VarintType)
		prim = protowire.AppendVarint(prim, targetSDK)
		item := protowire.AppendTag(nil, 7, protowire.BytesType)
		item = protowire.AppendBytes(item, prim)
		out = protowire.AppendTag(out, 6, protowire.BytesType)
		out = protowire.AppendBytes(out, item)
		return out, 0, nil
	}

	return out, oldSDK, nil
}

func rewriteItemIntDec(msg []byte, targetSDK uint64, inspectOnly bool) ([]byte, uint64, bool, error) {
	var out []byte
	var oldSDK uint64
	var found bool

	for len(msg) > 0 {
		num, typ, n := protowire.ConsumeTag(msg)
		if n < 0 {
			return nil, 0, false, protowire.ParseError(n)
		}
		rawField, m := consumeRawFieldValue(msg[n:], typ)
		if m < 0 {
			return nil, 0, false, protowire.ParseError(m)
		}

		// Item.prim = field 7 (aapt.pb.Primitive)
		if num == 7 && typ == protowire.BytesType {
			primBytes, k := protowire.ConsumeBytes(rawField)
			if k < 0 {
				return nil, 0, false, protowire.ParseError(k)
			}
			newPrim, sdk, ok, err := rewritePrimitiveIntDec(primBytes, targetSDK, inspectOnly)
			if err != nil {
				return nil, 0, false, err
			}
			if ok {
				found = true
				oldSDK = sdk
			}
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = protowire.AppendBytes(out, newPrim)
			}
		} else if !inspectOnly {
			out = protowire.AppendTag(out, num, typ)
			out = append(out, rawField...)
		}

		msg = msg[n+m:]
	}
	return out, oldSDK, found, nil
}

func rewritePrimitiveIntDec(msg []byte, targetSDK uint64, inspectOnly bool) ([]byte, uint64, bool, error) {
	var out []byte
	var oldSDK uint64
	var found bool

	for len(msg) > 0 {
		num, typ, n := protowire.ConsumeTag(msg)
		if n < 0 {
			return nil, 0, false, protowire.ParseError(n)
		}
		rawField, m := consumeRawFieldValue(msg[n:], typ)
		if m < 0 {
			return nil, 0, false, protowire.ParseError(m)
		}

		// Primitive.int_decimal_value = field 6 (varint)
		if num == 6 && typ == protowire.VarintType {
			v, k := protowire.ConsumeVarint(rawField)
			if k < 0 {
				return nil, 0, false, protowire.ParseError(k)
			}
			found = true
			oldSDK = v
			if !inspectOnly {
				out = protowire.AppendTag(out, num, typ)
				out = protowire.AppendVarint(out, targetSDK)
			}
		} else if !inspectOnly {
			out = protowire.AppendTag(out, num, typ)
			out = append(out, rawField...)
		}

		msg = msg[n+m:]
	}
	return out, oldSDK, found, nil
}

// consumeRawFieldValue returns the exact slice of b belonging to one field value.
func consumeRawFieldValue(b []byte, typ protowire.Type) ([]byte, int) {
	switch typ {
	case protowire.VarintType:
		_, n := protowire.ConsumeVarint(b)
		if n < 0 {
			return nil, n
		}
		return b[:n], n
	case protowire.Fixed32Type:
		_, n := protowire.ConsumeFixed32(b)
		if n < 0 {
			return nil, n
		}
		return b[:n], n
	case protowire.Fixed64Type:
		_, n := protowire.ConsumeFixed64(b)
		if n < 0 {
			return nil, n
		}
		return b[:n], n
	case protowire.BytesType:
		_, n := protowire.ConsumeBytes(b)
		if n < 0 {
			return nil, n
		}
		return b[:n], n
	default:
		return nil, -1
	}
}
