package dto

import "math/big"

type TagsResponse struct {
	Models []Model `json:"models"`
}
type Model struct {
	Name       string   `json:"name"`
	Model      string   `json:"model"`
	ModifiedAt string   `json:"modified_at"`
	Size       *big.Int `json:"size"`
	Digest     string   `json:"digest"`
	Details    Details  `json:"details"`
}
type Details struct {
	ParentModel     string   `json:"parent_model"`
	Format          string   `json:"format"`
	Family          string   `json:"family"`
	Families        []string `json:"families"`
	ParameterSize   float32  `json:"parameter-size"`
	QuantationLevel string   `json:"quantation_level"`
}
