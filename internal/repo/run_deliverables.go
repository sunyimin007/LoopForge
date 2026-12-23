package repo

import (
	"sort"

	"agentflow/internal/domain"
)

// DeliverableArtifacts returns artifact metadata (no content) for the given
// runs, newest first, keeping only the latest attempt of each
// (run, node, path) so reworked outputs do not show up twice.
func (r *RunsRepo) DeliverableArtifacts(runIDs []string, limit int) ([]domain.Artifact, error) {
	out := make([]domain.Artifact, 0)
	if len(runIDs) == 0 {
		return out, nil
	}
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	var rows []runArtifactRow
	for start := 0; start < len(runIDs); start += 500 {
		var batch []runArtifactRow
		if err := r.DB.Select("id", "run_id", "node_id", "attempt", "name", "path", "media_type", "size_bytes", "sha256", "repository_dir", "blob_id", "created_at").
			Where("run_id IN ?", runIDs[start:min(start+500, len(runIDs))]).
			Order("created_at DESC, attempt DESC, id DESC").Find(&batch).Error; err != nil {
			return nil, err
		}
		rows = append(rows, batch...)
	}
	best := map[string]int{}
	for _, row := range rows {
		key := row.RunID + "\x00" + row.NodeID + "\x00" + row.Path
		if row.Path == "" {
			key += "\x00" + row.Name
		}
		if i, ok := best[key]; ok {
			if out[i].Attempt >= row.Attempt {
				continue
			}
			out[i] = artifactFromRow(row, false)
			continue
		}
		best[key] = len(out)
		out = append(out, artifactFromRow(row, false))
	}
	// Keep caller order: runs are passed newest first; sort artifacts by
	// run order then creation time descending.
	order := make(map[string]int, len(runIDs))
	for i, id := range runIDs {
		order[id] = i
	}
	sortArtifactsByRunOrder(out, order)
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func sortArtifactsByRunOrder(list []domain.Artifact, order map[string]int) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if order[a.RunID] != order[b.RunID] {
			return order[a.RunID] < order[b.RunID]
		}
		return a.CreatedAt.After(b.CreatedAt)
	})
}
