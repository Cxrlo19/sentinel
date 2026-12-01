package models

type MLModel struct {
	ID            string `json:"id"`
	ApplicationID string `json:"application_id"`
	Version       int    `json:"version"`
	ArtifactPath  string `json:"artifact_path"`
	IsActive      bool   `json:"is_active"`
}
