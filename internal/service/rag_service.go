package service

import (
	"AI/internal/ollama"
	"AI/internal/utils"
	"AI/internal/wikipedia"
	"fmt"
	"io"
	"sync"
)

const embeddingConcurrency = 4
const embeddingChunkSize = 1000

func AskAI(question string) (string, error) {
	title, err := wikipedia.SearchArticle(question)
	if err != nil {
		return "", err
	}

	content, err := wikipedia.GetArticle(title)
	if err != nil {
		return "", err
	}

	chunks := utils.ChunkText(content, embeddingChunkSize)
	fmt.Println("total chunks:", len(chunks))

	go func() {
		if err := embedChunks(chunks); err != nil {
			fmt.Println("embed error:", err)
		}
	}()

	answer, err := ollama.ChatToModelAI(question, content)
	if err != nil {
		return "", err
	}

	return answer, nil
}

func AskAIStream(question string, writer io.Writer) error {
	title, err := wikipedia.SearchArticle(question)
	if err != nil {
		return err
	}

	content, err := wikipedia.GetArticle(title)
	if err != nil {
		return err
	}

	chunks := utils.ChunkText(content, embeddingChunkSize)
	fmt.Println("total chunks:", len(chunks))

	go func() {
		if err := embedChunks(chunks); err != nil {
			fmt.Println("embed error:", err)
		}
	}()

	return ollama.ChatStreamToModelAI(question, content, writer)
}

func embedChunks(chunks []string) error {
	sem := make(chan struct{}, embeddingConcurrency)
	var wg sync.WaitGroup
	errCh := make(chan error, len(chunks))

	for _, chunk := range chunks {
		chunk := chunk
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			_, err := ollama.GenerateEmbedding(chunk)
			if err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		return err
	}
	return nil
}
