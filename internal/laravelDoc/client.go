package laraveldoc

import "AI/config"

type ClientService struct {
	cfg *config.Config
}

func (config *ClientService) PollingDocument(lang string) (string, error) {
	return "", nil
}
