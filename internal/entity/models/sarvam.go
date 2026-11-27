package models

import (
	"fmt"
	"net/http"
	"ragflow/internal/common"
	"runtime"
	"strings"
)

type SarvamModel struct {
	*OpenAIAPICompatibleModel
}

func NewSarvamModel(baseURL map[string]string, urlSuffix URLSuffix) *SarvamModel {
	model := NewOpenAIAPICompatibleModel(baseURL, urlSuffix)
	model.baseModel.requestHeaders = applySarvamUserAgent
	return &SarvamModel{OpenAIAPICompatibleModel: model}
}

// applySarvamUserAgent identifies RAGFlow traffic to Sarvam while preserving a
// User-Agent the caller set explicitly.
func applySarvamUserAgent(req *http.Request) {
	if req == nil || req.Header.Get("User-Agent") != "" {
		return
	}
	req.Header.Set("User-Agent", fmt.Sprintf(
		"ragflow/%s Go/%s",
		common.GetRAGFlowVersion(),
		strings.TrimPrefix(runtime.Version(), "go"),
	))
}

func (m *SarvamModel) Name() string {
	return "sarvam"
}

func (m *SarvamModel) NewInstance(baseURL map[string]string) ModelDriver {
	return NewSarvamModel(baseURL, m.baseModel.URLSuffix)
}
