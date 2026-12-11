//go:build !(js && wasm)

package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"

	"idea_app/internal/apperr"
	"idea_app/internal/diaglog"
	"idea_app/models"
)

// NativeDriveTransport implements Google Drive appDataFolder sync using google.golang.org/api/drive/v3.
type NativeDriveTransport struct {
	Endpoint string // Optional custom endpoint for testing
}

func newPlatformDriveTransport() DriveTransport {
	return &NativeDriveTransport{}
}

func (n *NativeDriveTransport) newService(ctx context.Context, accessToken string) (*drive.Service, error) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken})
	httpClient := oauth2.NewClient(ctx, ts)

	opts := []option.ClientOption{option.WithHTTPClient(httpClient)}
	if n.Endpoint != "" {
		opts = append(opts, option.WithEndpoint(n.Endpoint))
	}
	return drive.NewService(ctx, opts...)
}

func (n *NativeDriveTransport) DownloadState(ctx context.Context, accessToken string) (*models.CloudSyncState, string, error) {
	srv, err := n.newService(ctx, accessToken)
	if err != nil {
		return nil, "", fmt.Errorf("init google drive v3 service: %w", err)
	}

	query := fmt.Sprintf("name = '%s' and trashed = false", CloudStateFileName)
	listRes, err := srv.Files.List().
		Spaces("appDataFolder").
		Q(query).
		Fields("files(id, name, modifiedTime)").
		PageSize(1).
		Context(ctx).
		Do()
	if err != nil {
		return nil, "", wrapGoogleDriveErr("drive.ListAppData", err)
	}
	if len(listRes.Files) == 0 {
		diaglog.Info("sync", "no remote cloud backup yet in Drive appDataFolder")
		return nil, "", nil
	}

	fileID := listRes.Files[0].Id
	diaglog.Info("sync", "downloading cloud state from Drive", "fileID", fileID)
	resp, err := srv.Files.Get(fileID).Context(ctx).Download()
	if err != nil {
		return nil, fileID, wrapGoogleDriveErr("drive.DownloadState", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodySnippet, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fileID, apperr.FromHTTPResponse("drive.DownloadState", resp.StatusCode, string(bodySnippet))
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fileID, fmt.Errorf("read drive state body: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fileID, nil
	}

	var state models.CloudSyncState
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, fileID, fmt.Errorf("decode drive cloud state: %w", err)
	}
	return &state, fileID, nil
}

func (n *NativeDriveTransport) UploadState(ctx context.Context, accessToken, existingFileID string, state *models.CloudSyncState) (string, error) {
	srv, err := n.newService(ctx, accessToken)
	if err != nil {
		return "", fmt.Errorf("init google drive v3 service: %w", err)
	}

	payload, err := json.Marshal(state)
	if err != nil {
		return "", fmt.Errorf("marshal cloud sync state: %w", err)
	}

	mediaOpt := googleapi.ContentType("application/json")
	if existingFileID != "" {
		meta := &drive.File{Name: CloudStateFileName, MimeType: "application/json"}
		updated, err := srv.Files.Update(existingFileID, meta).
			Media(bytes.NewReader(payload), mediaOpt).
			Context(ctx).
			Do()
		if err != nil {
			// If stale file ID returned 404, fall through to Create
			if !isNotFoundErr(err) {
				return "", fmt.Errorf("patch drive appData file %s: %w", existingFileID, err)
			}
		} else if updated != nil {
			return updated.Id, nil
		}
	}

	meta := &drive.File{
		Name:     CloudStateFileName,
		Parents:  []string{"appDataFolder"},
		MimeType: "application/json",
	}
	created, err := srv.Files.Create(meta).
		Media(bytes.NewReader(payload), mediaOpt).
		Context(ctx).
		Do()
	if err != nil {
		return "", wrapGoogleDriveErr("drive.CreateAppData", err)
	}
	diaglog.Info("sync", "created remote Drive cloud state", "fileID", created.Id)
	return created.Id, nil
}

func isNotFoundErr(err error) bool {
	if apiErr, ok := err.(*googleapi.Error); ok {
		return apiErr.Code == http.StatusNotFound
	}
	return false
}

func wrapGoogleDriveErr(op string, err error) error {
	if apiErr, ok := err.(*googleapi.Error); ok {
		ae := apperr.FromHTTPResponse(op, apiErr.Code, apiErr.Message)
		ae.Err = err
		diaglog.Error("sync", "Drive API HTTP error", "op", op, "status", apiErr.Code, "msg", apiErr.Message)
		return ae
	}
	return apperr.Classify(op, err)
}
