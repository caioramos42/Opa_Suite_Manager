package request

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Actions describes the HTTP operation selected for an API request.
type Actions string

const (
	List        Actions = http.MethodGet
	Insert      Actions = http.MethodPost
	Edit        Actions = http.MethodPut
	EditPartial Actions = http.MethodPatch
	Delete      Actions = http.MethodDelete
)

// RequestModel contains the path suffix and optional JSON body for a request.
type RequestModel struct {
	URLData string
	Body    any
}

// Manager holds the configuration shared by request contexts.
type Manager struct {
	baseURL string
	token   string
	urlPath string
	client  *http.Client
}

func NewManager(baseURL, token, urlPath string) *Manager {
	return &Manager{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   strings.TrimSpace(token),
		urlPath: urlPath,
		client:  &http.Client{Timeout: 15 * time.Second},
	}
}

// InferenceMethod maps the first words of a context method name to an HTTP action.
func (m *Manager) InferenceMethod(methodName string) (Actions, error) {
	// Normalize both Python-style snake_case names and Go's exported CamelCase.
	method := strings.ToLower(strings.ReplaceAll(methodName, "_", ""))
	if strings.HasPrefix(method, "editarparcialmente") {
		return EditPartial, nil
	}
	if method == "" {
		return "", fmt.Errorf("não foi possível inferir o método: %q", methodName)
	}
	switch {
	case strings.HasPrefix(method, "buscar"), strings.HasPrefix(method, "listar"):
		return List, nil
	case strings.HasPrefix(method, "remover"):
		return Delete, nil
	case strings.HasPrefix(method, "editar"):
		return Edit, nil
	case strings.HasPrefix(method, "enviar"), strings.HasPrefix(method, "criar"), strings.HasPrefix(method, "adicionar"):
		return Insert, nil
	default:
		return "", fmt.Errorf("não foi possível inferir o método: %q", methodName)
	}
}

// Execute builds and sends a JSON request, returning the decoded JSON response.
func (m *Manager) Execute(ctx context.Context, action Actions, model RequestModel, methodName, contextURLPath string) (any, error) {
	if m == nil {
		return nil, fmt.Errorf("manager não pode ser nil")
	}
	if action == "" {
		var err error
		action, err = m.InferenceMethod(methodName)
		if err != nil {
			return nil, err
		}
	}
	path := contextURLPath
	if path == "" {
		path = m.urlPath
	}
	if strings.Trim(path, "/") == "" {
		return nil, fmt.Errorf("o contexto deve definir o caminho da API")
	}

	endpoint := strings.TrimRight(m.baseURL, "/") + "/" + strings.Trim(path, "/")
	if model.URLData != "" {
		endpoint += "/" + strings.TrimLeft(model.URLData, "/")
	}
	if strings.HasPrefix(strings.ToLower(methodName), "enviar") {
		endpoint += "/send"
	}
	parsedURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("URL inválida: %w", err)
	}

	var body io.Reader
	if model.Body != nil {
		value := model.Body
		if converter, ok := value.(interface{ ToDict() any }); ok {
			value = converter.ToDict()
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("serializar corpo da requisição: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, string(action), parsedURL.String(), body)
	if err != nil {
		return nil, fmt.Errorf("criar requisição: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+m.token)
	req.Header.Set("Content-Type", "application/json")

	client := m.client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executar requisição: %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("ler resposta: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("requisição falhou: HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	if len(bytes.TrimSpace(responseBody)) == 0 {
		return nil, nil
	}
	var result any
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return nil, fmt.Errorf("decodificar resposta JSON: %w", err)
	}
	return result, nil
}
