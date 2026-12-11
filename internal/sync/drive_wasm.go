//go:build js && wasm

package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"time"

	"idea_app/internal/apperr"
	"idea_app/internal/diaglog"
	"idea_app/models"
)

// WasmDriveTransport implements compact Google Drive appDataFolder REST calls
// over browser fetch() (via net/http) without bloating the .wasm binary.
type WasmDriveTransport struct {
	BaseURL string
}

func newPlatformDriveTransport() DriveTransport {
	return &WasmDriveTransport{BaseURL: "https://www.googleapis.com"}
}

func (w *WasmDriveTransport) DownloadState(ctx context.Context, accessToken string) (*models.CloudSyncState, string, error) {
	base := w.BaseURL
	if base == "" {
		base = "https://www.googleapis.com"
	}

	q := url.QueryEscape(fmt.Sprintf("name = '%s' and trashed = false", CloudStateFileName))
	listURL := fmt.Sprintf("%s/drive/v3/files?spaces=appDataFolder&q=%s&fields=files(id,name)&pageSize=1", base, q)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, listURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", apperr.Classify("wasmDrive.List", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		ae := apperr.FromHTTPResponse("wasmDrive.List", resp.StatusCode, string(errBody))
		diaglog.Error("sync", "WASM Drive list HTTP error", "status", resp.StatusCode, "err", ae.Error())
		return nil, "", ae
	}

	var listBody struct {
		Files []struct {
			ID string `json:"id"`
		} `json:"files"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listBody); err != nil {
		return nil, "", err
	}
	if len(listBody.Files) == 0 {
		return nil, "", nil
	}

	fileID := listBody.Files[0].ID
	dlURL := fmt.Sprintf("%s/drive/v3/files/%s?alt=media", base, url.PathEscape(fileID))
	dlReq, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return nil, fileID, err
	}
	dlReq.Header.Set("Authorization", "Bearer "+accessToken)

	dlResp, err := client.Do(dlReq)
	if err != nil {
		return nil, fileID, apperr.Classify("wasmDrive.Download", err)
	}
	defer dlResp.Body.Close()

	if dlResp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(dlResp.Body, 2048))
		return nil, fileID, apperr.FromHTTPResponse("wasmDrive.Download", dlResp.StatusCode, string(errBody))
	}

	raw, err := io.ReadAll(io.LimitReader(dlResp.Body, 16<<20))
	if err != nil {
		return nil, fileID, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fileID, nil
	}

	var state models.CloudSyncState
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, fileID, err
	}
	return &state, fileID, nil
}

func (w *WasmDriveTransport) UploadState(ctx context.Context, accessToken, existingFileID string, state *models.CloudSyncState) (string, error) {
	base := w.BaseURL
	if base == "" {
		base = "https://www.googleapis.com"
	}

	payload, err := json.Marshal(state)
	if err != nil {
		return "", err
	}

	metaMap := map[string]interface{}{
		"name":     CloudStateFileName,
		"mimeType": "application/json",
	}
	method := http.MethodPost
	endpoint := fmt.Sprintf("%s/upload/drive/v3/files?uploadType=multipart", base)
	if existingFileID != "" {
		method = http.MethodPatch
		endpoint = fmt.Sprintf("%s/upload/drive/v3/files/%s?uploadType=multipart", base, url.PathEscape(existingFileID))
	} else {
		metaMap["parents"] = []string{"appDataFolder"}
	}
	metaBytes, _ := json.Marshal(metaMap)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	hMeta := make(textproto.MIMEHeader)
	hMeta.Set("Content-Type", "application/json; charset=UTF-8")
	partMeta, _ := mw.CreatePart(hMeta)
	_, _ = partMeta.Write(metaBytes)

	hData := make(textproto.MIMEHeader)
	hData.Set("Content-Type", "application/json")
	partData, _ := mw.CreatePart(hData)
	_, _ = partData.Write(payload)
	_ = mw.Close()

	req, err := http.NewRequestWithContext(ctx, method, endpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "multipart/related; boundary="+mw.Boundary())

	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", apperr.Classify("wasmDrive.Upload", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		ae := apperr.FromHTTPResponse("wasmDrive.Upload", resp.StatusCode, string(errBody))
		diaglog.Error("sync", "WASM Drive upload HTTP error", "status", resp.StatusCode, "err", ae.Error())
		return "", ae
	}

	var out struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out.ID, nil
}
