package sync

import (
	"sort"
	"time"

	"idea_app/models"
)

// MergeCloudStates deterministically reconciles local and remote knowledge graphs
// using per-node Last-Write-Wins (UpdatedAtUTC) and Tombstones (DeletedAtUTC).
func MergeCloudStates(local, remote *models.CloudSyncState) *models.CloudSyncState {
	if local == nil && remote == nil {
		return &models.CloudSyncState{SchemaVersion: 3, LastSyncUTC: time.Now().UTC().Unix()}
	}
	if local == nil {
		local = &models.CloudSyncState{}
	}
	if remote == nil {
		remote = &models.CloudSyncState{}
	}

	// 1. Consolidate tombstones (newest DeletedAtUTC wins per ID)
	tombstones := make(map[string]*models.Tombstone)
	addTombstones := func(list []*models.Tombstone) {
		for _, ts := range list {
			if ts == nil || ts.ID == "" {
				continue
			}
			if cur, exists := tombstones[ts.ID]; !exists || ts.DeletedAtUTC > cur.DeletedAtUTC {
				cp := *ts
				tombstones[ts.ID] = &cp
			}
		}
	}
	addTombstones(local.Tombstones)
	addTombstones(remote.Tombstones)

	// Record implicit tombstones from items carrying DeletedAtUTC > 0
	recordDeletedIdeas := func(list []*models.Idea) {
		for _, item := range list {
			if item != nil && item.DeletedAtUTC > 0 {
				if cur, exists := tombstones[item.ID]; !exists || item.DeletedAtUTC > cur.DeletedAtUTC {
					tombstones[item.ID] = &models.Tombstone{ID: item.ID, EntityType: "Idea", DeletedAtUTC: item.DeletedAtUTC}
				}
			}
		}
	}
	recordDeletedMemories := func(list []*models.Memory) {
		for _, item := range list {
			if item != nil && item.DeletedAtUTC > 0 {
				if cur, exists := tombstones[item.ID]; !exists || item.DeletedAtUTC > cur.DeletedAtUTC {
					tombstones[item.ID] = &models.Tombstone{ID: item.ID, EntityType: "Memory", DeletedAtUTC: item.DeletedAtUTC}
				}
			}
		}
	}
	recordDeletedLinks := func(list []*models.InterLink) {
		for _, item := range list {
			if item != nil && item.DeletedAtUTC > 0 {
				if cur, exists := tombstones[item.ID]; !exists || item.DeletedAtUTC > cur.DeletedAtUTC {
					tombstones[item.ID] = &models.Tombstone{ID: item.ID, EntityType: "InterLink", DeletedAtUTC: item.DeletedAtUTC}
				}
			}
		}
	}
	recordDeletedIdeas(local.Ideas)
	recordDeletedIdeas(remote.Ideas)
	recordDeletedMemories(local.Memories)
	recordDeletedMemories(remote.Memories)
	recordDeletedLinks(local.InterLinks)
	recordDeletedLinks(remote.InterLinks)

	// 2. Merge Ideas (LWW + recursive MetaData merge)
	ideasMap := make(map[string]*models.Idea)
	mergeIdeas := func(list []*models.Idea) {
		for _, item := range list {
			if item == nil || item.ID == "" || item.DeletedAtUTC > 0 {
				continue
			}
			cur, exists := ideasMap[item.ID]
			if !exists {
				cp := *item
				cp.MetaData = mergeMetaSlices(nil, item.MetaData, tombstones)
				ideasMap[item.ID] = &cp
				continue
			}
			winner := cur
			loser := item
			if item.UpdatedAtUTC > cur.UpdatedAtUTC {
				winner = item
				loser = cur
			}
			cp := *winner
			cp.MetaData = mergeMetaSlices(loser.MetaData, winner.MetaData, tombstones)
			ideasMap[item.ID] = &cp
		}
	}
	mergeIdeas(local.Ideas)
	mergeIdeas(remote.Ideas)

	var finalIdeas []*models.Idea
	for id, idea := range ideasMap {
		if ts, deleted := tombstones[id]; deleted {
			if ts.DeletedAtUTC >= idea.UpdatedAtUTC {
				continue
			}
			// Edited strictly after deletion -> resurrect
			delete(tombstones, id)
		}
		finalIdeas = append(finalIdeas, idea)
	}
	sort.Slice(finalIdeas, func(i, j int) bool { return finalIdeas[i].ID < finalIdeas[j].ID })

	// 3. Merge Memories (LWW + recursive MetaData merge)
	memMap := make(map[string]*models.Memory)
	mergeMemories := func(list []*models.Memory) {
		for _, item := range list {
			if item == nil || item.ID == "" || item.DeletedAtUTC > 0 {
				continue
			}
			cur, exists := memMap[item.ID]
			if !exists {
				cp := *item
				cp.MetaData = mergeMetaSlices(nil, item.MetaData, tombstones)
				memMap[item.ID] = &cp
				continue
			}
			winner := cur
			loser := item
			if item.UpdatedAtUTC > cur.UpdatedAtUTC {
				winner = item
				loser = cur
			}
			cp := *winner
			cp.MetaData = mergeMetaSlices(loser.MetaData, winner.MetaData, tombstones)
			memMap[item.ID] = &cp
		}
	}
	mergeMemories(local.Memories)
	mergeMemories(remote.Memories)

	var finalMemories []*models.Memory
	for id, mem := range memMap {
		if ts, deleted := tombstones[id]; deleted {
			if ts.DeletedAtUTC >= mem.UpdatedAtUTC {
				continue
			}
			delete(tombstones, id)
		}
		finalMemories = append(finalMemories, mem)
	}
	sort.Slice(finalMemories, func(i, j int) bool { return finalMemories[i].ID < finalMemories[j].ID })

	// Track active root IDs to avoid orphan InterLinks after endpoint deletion
	activeNodes := make(map[string]bool, len(finalIdeas)+len(finalMemories))
	for _, i := range finalIdeas {
		activeNodes[i.ID] = true
	}
	for _, m := range finalMemories {
		activeNodes[m.ID] = true
	}

	// 4. Merge InterLinks (LWW)
	linksMap := make(map[string]*models.InterLink)
	mergeLinks := func(list []*models.InterLink) {
		for _, l := range list {
			if l == nil || l.ID == "" || l.DeletedAtUTC > 0 {
				continue
			}
			cur, exists := linksMap[l.ID]
			if !exists {
				cp := *l
				linksMap[l.ID] = &cp
				continue
			}
			if l.UpdatedAtUTC > cur.UpdatedAtUTC {
				cp := *l
				if cp.LinkMetaData == nil {
					cp.LinkMetaData = cur.LinkMetaData
				}
				linksMap[l.ID] = &cp
			}
		}
	}
	mergeLinks(local.InterLinks)
	mergeLinks(remote.InterLinks)

	var finalLinks []*models.InterLink
	for id, l := range linksMap {
		if ts, deleted := tombstones[id]; deleted && ts.DeletedAtUTC >= l.UpdatedAtUTC {
			continue
		}
		// Prune link if either endpoint was explicitly deleted by a tombstone
		if _, srcDel := tombstones[l.SourceID]; srcDel && !activeNodes[l.SourceID] {
			continue
		}
		if _, tgtDel := tombstones[l.TargetID]; tgtDel && !activeNodes[l.TargetID] {
			continue
		}
		delete(tombstones, id)
		finalLinks = append(finalLinks, l)
	}
	sort.Slice(finalLinks, func(i, j int) bool { return finalLinks[i].ID < finalLinks[j].ID })

	// 5. Serialize merged tombstones
	var finalTombstones []*models.Tombstone
	for _, ts := range tombstones {
		finalTombstones = append(finalTombstones, ts)
	}
	sort.Slice(finalTombstones, func(i, j int) bool { return finalTombstones[i].ID < finalTombstones[j].ID })

	return &models.CloudSyncState{
		SchemaVersion: 3,
		LastSyncUTC:   time.Now().UTC().Unix(),
		Ideas:         finalIdeas,
		Memories:      finalMemories,
		InterLinks:    finalLinks,
		Tombstones:    finalTombstones,
	}
}

func mergeMetaSlices(a, b []*models.MetaData, tombstones map[string]*models.Tombstone) []*models.MetaData {
	merged := make(map[string]*models.MetaData)
	insert := func(list []*models.MetaData) {
		for _, m := range list {
			if m == nil || m.ID == "" {
				continue
			}
			if m.DeletedAtUTC > 0 {
				if cur, ok := tombstones[m.ID]; !ok || m.DeletedAtUTC > cur.DeletedAtUTC {
					tombstones[m.ID] = &models.Tombstone{ID: m.ID, EntityType: "MetaData", DeletedAtUTC: m.DeletedAtUTC}
				}
				continue
			}
			cur, exists := merged[m.ID]
			if !exists {
				cp := *m
				cp.SubMetaData = mergeMetaSlices(nil, m.SubMetaData, tombstones)
				merged[m.ID] = &cp
				continue
			}
			winner := cur
			loser := m
			if m.UpdatedAtUTC > cur.UpdatedAtUTC {
				winner = m
				loser = cur
			}
			cp := *winner
			cp.SubMetaData = mergeMetaSlices(loser.SubMetaData, winner.SubMetaData, tombstones)
			merged[m.ID] = &cp
		}
	}
	insert(a)
	insert(b)

	var out []*models.MetaData
	for id, m := range merged {
		if ts, del := tombstones[id]; del && ts.DeletedAtUTC >= m.UpdatedAtUTC {
			continue
		}
		delete(tombstones, id)
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// CountTopics returns total top-level active Ideas + Memories in a snapshot.
func CountTopics(state *models.CloudSyncState) int {
	if state == nil {
		return 0
	}
	total := 0
	for _, i := range state.Ideas {
		if i != nil && i.DeletedAtUTC == 0 {
			total++
		}
	}
	for _, m := range state.Memories {
		if m != nil && m.DeletedAtUTC == 0 {
			total++
		}
	}
	return total
}
