package ollama

import (
	"AI/config"
	"AI/internal/dto"
	"encoding/json"
	"net/http"
)

func CheckTagsOllama() (*dto.TagsResponse, error) {

	resp, err := http.Get(config.LoadConfig().URL_AI_TAGS)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var result dto.TagsResponse

	err = json.NewDecoder(resp.Body).Decode(&result)

	if err != nil {
		return nil, err
	}

	return &result, nil
}
