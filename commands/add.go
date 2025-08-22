// Package commands executes the commands 
package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type leetcodeResponse struct {
	Data struct {
		Question struct {
			QuestionID string `json:"questionId"`
			Title      string `json:"title"`
			TitleSlug  string `json:"titleSlug"`
			Difficulty string `json:"difficulty"`
			TopicTags  []struct {
				Name string `json:"name"`
			} `json:"topicTags"`
		} `json:"question"`
	} `json:"data"`
	Errors []gQLError `json:"errors"`
}

type gQLReq struct {
	Query         string         `json:"query"`
	OperationName string         `json:"operationName,omitempty"`
	Variables     map[string]any `json:"variables,omitempty"`
}

type gQLError struct {
	Message string `json:"message"`
}

const (
	userAgent = "leetlog/0.1 (+self-use)"
	endpoint  = "https://leetcode.com/graphql"
	titleSlug = "titleSlug"
	query     = `query questionData($titleSlug: String!) {
								question(titleSlug: $titleSlug) {
									questionId
									title
    							titleSlug
    							difficulty
    							topicTags { name }
								}
							}`
)

func fetchLTQuestionData(arg string) (*leetcodeResponse, error) {
	slug := arg

	// Setup query
	vars := map[string]any{
		titleSlug : slug,
	}

	body, _ := json.Marshal(gQLReq{
		Query:     query,
		Variables: vars,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Setup request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("error on request: %s", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", "https://leetcode.com")


	// Perform request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error on request: %s", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("error on request from leetcode -> %s: %s", resp.Status, string(b))
	}
	var lr leetcodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&lr); err != nil {
		return nil, fmt.Errorf("error decodin request: %s", err)
	}

	if len(lr.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %+v", lr.Errors)
	}

	return &lr, nil
}

func HandleAdd(ltQuestionSlug string) {
	
	// @TODO: HAndle why err is not getting being produced
	// ex.two-su 
	ltQuestionsData, err := fetchLTQuestionData(ltQuestionSlug)
	if err != nil {
		fmt.Println(err)
		return
	}

	var tags []string
	for _, tag := range ltQuestionsData.Data.Question.TopicTags {
		tags = append(tags, tag.Name)
	}

	fmt.Printf(`
		id: %s
		title: %s
		slug: %s
		difficulty: %s
		tags: %v
		`, 
		ltQuestionsData.Data.Question.QuestionID,
		ltQuestionsData.Data.Question.Title,
		ltQuestionsData.Data.Question.TitleSlug,
		ltQuestionsData.Data.Question.Difficulty,
		tags,
		)

}

