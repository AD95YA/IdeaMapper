package sync

import (
	"testing"
	"time"

	"idea_app/models"
)

func TestMergeCloudStates_ConcurrentLWWAndMetadataRecursion(t *testing.T) {
	tOld := time.Now().UTC().Add(-2 * time.Hour).Unix()
	tNew := time.Now().UTC().Add(-10 * time.Minute).Unix()

	local := &models.CloudSyncState{
		Ideas: []*models.Idea{
			{
				ID:           "idea-1",
				Title:        "Mobile Title (Older)",
				Description:  "Old desc",
				UpdatedAtUTC: tOld,
				MetaData: []*models.MetaData{
					{ID: "m-local", ParentID: "idea-1", ParentType: "Idea", Level: 1, Title: "Only Mobile", UpdatedAtUTC: tOld},
					{ID: "m-shared", ParentID: "idea-1", ParentType: "Idea", Level: 1, Title: "Shared Old", UpdatedAtUTC: tOld},
				},
			},
			{
				ID:           "idea-local-only",
				Title:        "Draft on Phone",
				UpdatedAtUTC: tNew,
			},
		},
	}

	remote := &models.CloudSyncState{
		Ideas: []*models.Idea{
			{
				ID:           "idea-1",
				Title:        "Desktop Title (Newer)",
				Description:  "Refined on desktop",
				UpdatedAtUTC: tNew,
				IsImportant:  true,
				MetaData: []*models.MetaData{
					{ID: "m-remote", ParentID: "idea-1", ParentType: "Idea", Level: 1, Title: "Only Desktop", UpdatedAtUTC: tNew},
					{ID: "m-shared", ParentID: "idea-1", ParentType: "Idea", Level: 1, Title: "Shared Newer", UpdatedAtUTC: tNew},
				},
			},
		},
	}

	merged := MergeCloudStates(local, remote)
	if len(merged.Ideas) != 2 {
		t.Fatalf("expected 2 merged ideas, got %d", len(merged.Ideas))
	}

	var idea1 *models.Idea
	for _, i := range merged.Ideas {
		if i.ID == "idea-1" {
			idea1 = i
		}
	}
	if idea1 == nil || idea1.Title != "Desktop Title (Newer)" || !idea1.IsImportant {
		t.Fatalf("expected newer desktop title to win LWW, got %+v", idea1)
	}
	if len(idea1.MetaData) != 3 {
		t.Fatalf("expected union of non-conflicting + LWW metadata (3 items), got %d", len(idea1.MetaData))
	}
	for _, m := range idea1.MetaData {
		if m.ID == "m-shared" && m.Title != "Shared Newer" {
			t.Fatalf("expected LWW metadata win for m-shared, got %q", m.Title)
		}
	}
}

func TestMergeCloudStates_TombstonesAndResurrection(t *testing.T) {
	t1 := int64(1000)
	t2 := int64(2000)
	t3 := int64(3000)

	// Device A still has idea-deleted (updated at t1) and resurrects idea-revived (updated at t3)
	local := &models.CloudSyncState{
		Ideas: []*models.Idea{
			{ID: "idea-deleted", Title: "Stale Copy", UpdatedAtUTC: t1},
			{ID: "idea-revived", Title: "Revived Edit", UpdatedAtUTC: t3},
		},
		Memories: []*models.Memory{
			{ID: "mem-gone", Title: "Gone Memory", UpdatedAtUTC: t1},
		},
		InterLinks: []*models.InterLink{
			{ID: "link-1", SourceID: "idea-deleted", SourceType: "Idea", TargetID: "mem-gone", TargetType: "Memory", UpdatedAtUTC: t1},
		},
	}

	// Device B deleted idea-deleted at t2 and idea-revived at t2
	remote := &models.CloudSyncState{
		Tombstones: []*models.Tombstone{
			{ID: "idea-deleted", EntityType: "Idea", DeletedAtUTC: t2},
			{ID: "idea-revived", EntityType: "Idea", DeletedAtUTC: t2},
			{ID: "mem-gone", EntityType: "Memory", DeletedAtUTC: t2},
		},
	}

	merged := MergeCloudStates(local, remote)

	if len(merged.Ideas) != 1 || merged.Ideas[0].ID != "idea-revived" {
		t.Fatalf("expected only idea-revived to survive tombstones, got %+v", merged.Ideas)
	}
	if len(merged.Memories) != 0 {
		t.Fatalf("expected mem-gone deleted via tombstone")
	}
	if len(merged.InterLinks) != 0 {
		t.Fatalf("expected link-1 pruned because both endpoints were deleted via tombstones")
	}
}
