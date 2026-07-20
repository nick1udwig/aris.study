package aristutor

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func (s Store) PublishGeneratedItem(item GeneratedItem) error {
	if err := validateGeneratedItemRecord(item); err != nil {
		return err
	}
	db, err := s.database()
	if err != nil {
		return err
	}
	problem, err := json.Marshal(item.Problem)
	if err != nil {
		return err
	}
	provenance, err := json.Marshal(item.Provenance)
	if err != nil {
		return err
	}
	validation, err := json.Marshal(item.Validation)
	if err != nil {
		return err
	}
	generationTrace, err := json.Marshal(item.GenerationTrace)
	if err != nil {
		return err
	}
	reviewTrace, err := json.Marshal(item.ReviewTrace)
	if err != nil {
		return err
	}
	rejectionReasons, err := json.Marshal(item.RejectionReasons)
	if err != nil {
		return err
	}
	approvedAt := ""
	if !item.ApprovedAt.IsZero() {
		approvedAt = formatSQLTime(item.ApprovedAt)
	}
	_, err = db.Exec(`
		INSERT INTO generated_items(
			id, course_id, release_id, node_id, knowledge_point_id, capability_id,
			partition, problem_json, content_hash, content_version, status,
			provenance_json, validation_json, generation_trace_json, review_trace_json,
			rejection_reasons_json, created_at, approved_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, item.ID, item.CourseID, item.ReleaseID, item.NodeID, item.KnowledgePointID,
		item.Capability.CapabilityID, item.Partition, string(problem), item.ContentHash,
		item.ContentVersion, item.Status, string(provenance), string(validation),
		string(generationTrace), string(reviewTrace), string(rejectionReasons),
		formatSQLTime(item.CreatedAt), approvedAt)
	if err != nil {
		return fmt.Errorf("generated items are immutable and content-addressed: %w", err)
	}
	return nil
}

func (s Store) GeneratedItems(courseID, releaseID ID) ([]GeneratedItem, error) {
	if courseID == "" || releaseID == "" {
		return nil, errors.New("course id and release id are required")
	}
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`
		SELECT id, node_id, knowledge_point_id, capability_id, partition, problem_json,
			content_hash, content_version, status, provenance_json, validation_json,
			generation_trace_json, review_trace_json, rejection_reasons_json,
			created_at, approved_at
		FROM generated_items
		WHERE course_id = ? AND release_id = ?
		ORDER BY created_at, id
	`, courseID, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []GeneratedItem
	for rows.Next() {
		item := GeneratedItem{CourseID: courseID, ReleaseID: releaseID}
		var problem, provenance, validation, generationTrace, reviewTrace, rejectionReasons string
		var capabilityID ID
		var createdAt, approvedAt string
		if err := rows.Scan(
			&item.ID, &item.NodeID, &item.KnowledgePointID, &capabilityID, &item.Partition,
			&problem, &item.ContentHash, &item.ContentVersion, &item.Status, &provenance,
			&validation, &generationTrace, &reviewTrace, &rejectionReasons, &createdAt, &approvedAt,
		); err != nil {
			return nil, err
		}
		item.Capability = CapabilityRef{CourseID: courseID, ReleaseID: releaseID, CapabilityID: capabilityID}
		if err := json.Unmarshal([]byte(problem), &item.Problem); err != nil {
			return nil, fmt.Errorf("decode generated item %q problem: %w", item.ID, err)
		}
		if err := json.Unmarshal([]byte(provenance), &item.Provenance); err != nil {
			return nil, fmt.Errorf("decode generated item %q provenance: %w", item.ID, err)
		}
		if err := json.Unmarshal([]byte(validation), &item.Validation); err != nil {
			return nil, fmt.Errorf("decode generated item %q validation: %w", item.ID, err)
		}
		if err := json.Unmarshal([]byte(generationTrace), &item.GenerationTrace); err != nil {
			return nil, fmt.Errorf("decode generated item %q generation trace: %w", item.ID, err)
		}
		if err := json.Unmarshal([]byte(reviewTrace), &item.ReviewTrace); err != nil {
			return nil, fmt.Errorf("decode generated item %q review trace: %w", item.ID, err)
		}
		if err := json.Unmarshal([]byte(rejectionReasons), &item.RejectionReasons); err != nil {
			return nil, fmt.Errorf("decode generated item %q rejection reasons: %w", item.ID, err)
		}
		item.CreatedAt, err = parseSQLTime(createdAt)
		if err != nil {
			return nil, fmt.Errorf("decode generated item %q created_at: %w", item.ID, err)
		}
		if approvedAt != "" {
			item.ApprovedAt, err = parseSQLTime(approvedAt)
			if err != nil {
				return nil, fmt.Errorf("decode generated item %q approved_at: %w", item.ID, err)
			}
		}
		if err := validateGeneratedItemRecord(item); err != nil {
			return nil, fmt.Errorf("stored generated item %q is invalid: %w", item.ID, err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if items == nil {
		items = []GeneratedItem{}
	}
	return items, nil
}

func validateGeneratedItemRecord(item GeneratedItem) error {
	if item.ID == "" || item.Problem.ID != item.ID || item.CourseID == "" || item.ReleaseID == "" || item.NodeID == "" || item.KnowledgePointID == "" {
		return errors.New("generated item identity is incomplete")
	}
	if item.Capability != (CapabilityRef{CourseID: item.CourseID, ReleaseID: item.ReleaseID, CapabilityID: item.KnowledgePointID}) {
		return errors.New("generated item capability identity is inconsistent")
	}
	if item.Partition != GeneratedPartitionAcquisition && item.Partition != GeneratedPartitionReview {
		return errors.New("generated item partition is invalid")
	}
	if item.Problem.ReservedForReview == nil || (*item.Problem.ReservedForReview != (item.Partition == GeneratedPartitionReview)) {
		return errors.New("generated item reservation does not match its partition")
	}
	if !validGeneratedSHA256(item.ContentHash) || !validGeneratedSHA256(item.ContentVersion) {
		return errors.New("generated item content hash and version must be SHA-256 identities")
	}
	expectedHash, err := generatedItemContentHash(item.Capability, item.Partition, item.Problem)
	if err != nil {
		return fmt.Errorf("fingerprint generated item content: %w", err)
	}
	if item.ContentHash != expectedHash {
		return errors.New("generated item content hash does not match its immutable content")
	}
	expectedID := ID("gen-" + generatedIDPart(item.Capability.CapabilityID) + "-" + strings.TrimPrefix(expectedHash, "sha256:"))
	if item.ID != expectedID {
		return errors.New("generated item ID does not match its content identity")
	}
	if item.CreatedAt.IsZero() || item.Provenance.ContractVersion != GeneratedItemContractVersion || strings.TrimSpace(item.Provenance.Model) == "" || strings.TrimSpace(item.Provenance.Effort) == "" || strings.TrimSpace(item.Provenance.ReviewModel) == "" || strings.TrimSpace(item.Provenance.ReviewEffort) == "" || strings.TrimSpace(item.Provenance.EvaluatorModel) == "" || strings.TrimSpace(item.Provenance.EvaluatorEffort) == "" || strings.TrimSpace(item.Provenance.SkillName) == "" || strings.TrimSpace(item.Provenance.SkillPath) == "" || !validGeneratedSHA256(item.Provenance.SkillSHA256) {
		return errors.New("generated item provenance is incomplete")
	}
	switch item.Status {
	case GeneratedItemApproved:
		if item.ApprovedAt.IsZero() || item.ApprovedAt.Before(item.CreatedAt) {
			return errors.New("approved generated item has an invalid approval time")
		}
		if err := validateGeneratedItemForUse(item); err != nil {
			return err
		}
	case GeneratedItemRejected:
		if !item.ApprovedAt.IsZero() {
			return errors.New("rejected generated item cannot have an approval time")
		}
		if len(item.RejectionReasons) == 0 {
			return errors.New("rejected generated item requires a reason")
		}
	default:
		return errors.New("generated item status is invalid")
	}
	return nil
}

func validGeneratedSHA256(value string) bool {
	return strings.HasPrefix(value, "sha256:") && validSHA256(strings.TrimPrefix(value, "sha256:"))
}
