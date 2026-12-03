package esops

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"LManger/internal/crypto"
	"LManger/internal/db"
	"LManger/internal/sshpool"
)

const maxResponseBytes = 8 * 1024 * 1024 // 8MB safety limit to prevent OOM on huge docs

// ConnSpec specifies how to reach an Elasticsearch container over SSH tunnel.
type ConnSpec struct {
	ServerID      int64  `json:"serverId"`
	ContainerName string `json:"containerName"`
	HostPort      string `json:"hostPort"`
	ContainerIP   string `json:"containerIp"`
	Scheme        string `json:"scheme"` // "http" or "https"
	Username      string `json:"username"`
	Password      string `json:"password"`
	SaveAuth      bool   `json:"saveAuth"`
}

// IndexInfo summarizes a single Elasticsearch index.
type IndexInfo struct {
	Name      string `json:"name"`
	Health    string `json:"health"`
	Status    string `json:"status"`
	DocsCount int64  `json:"docsCount"`
	StoreSize string `json:"storeSize"`
	StoreBytes int64 `json:"storeBytes"`
	Pri       string `json:"pri"`
	Rep       string `json:"rep"`
}

// Overview contains cluster health, version, and index list.
type Overview struct {
	Connected    bool        `json:"connected"`
	AuthRequired bool        `json:"authRequired"`
	TargetAddr   string      `json:"targetAddr"`
	Scheme       string      `json:"scheme"`
	ClusterName  string      `json:"clusterName"`
	Status       string      `json:"status"` // green | yellow | red
	Version      string      `json:"version"`
	NodeCount    int         `json:"nodeCount"`
	IndexCount   int         `json:"indexCount"`
	TotalDocs    int64       `json:"totalDocs"`
	Indices      []IndexInfo `json:"indices"`
	Error        string      `json:"error"`
}

// DocHit represents one document hit in search results.
type DocHit struct {
	ID     string  `json:"id"`
	Index  string  `json:"index"`
	Score  float64 `json:"score"`
	Source string  `json:"source"` // pretty JSON
}

// SearchResult holds paginated ES search hits.
type SearchResult struct {
	Total  int64    `json:"total"`
	TookMs int64    `json:"tookMs"`
	Hits   []DocHit `json:"hits"`
}

// IndexMeta holds pretty-printed mapping and settings JSON for an index.
type IndexMeta struct {
	Index    string `json:"index"`
	Mapping  string `json:"mapping"`
	Settings string `json:"settings"`
}

// DSLResult holds raw REST API execution result.
type DSLResult struct {
	StatusCode int    `json:"statusCode"`
	TookMs     int64  `json:"tookMs"`
	Body       string `json:"body"`
	Truncated  bool   `json:"truncated"`
}

// Service manages SSH-tunneled Elasticsearch operations.
type Service struct {
	pool   *sshpool.Pool
	store  *db.Store
	cipher *crypto.Cipher
}

func NewService(pool *sshpool.Pool, store *db.Store, cipher *crypto.Cipher) *Service {
	return &Service{
		pool:   pool,
		store:  store,
		cipher: cipher,
	}
}

func resolveAddr(spec ConnSpec) string {
	if p := strings.TrimSpace(spec.HostPort); p != "" {
		return "127.0.0.1:" + p
	}
	if ip := strings.TrimSpace(spec.ContainerIP); ip != "" {
		return ip + ":9200"
	}
	return "127.0.0.1:9200"
}

func (s *Service) resolveCredentials(spec ConnSpec) (string, string) {
	user := strings.TrimSpace(spec.Username)
	pass := spec.Password
	if pass == "" && user == "" && s.store != nil && s.cipher != nil {
		if cred, err := s.store.GetServiceCredential(spec.ServerID, spec.ContainerName, "es"); err == nil && cred != nil {
			user = cred.Username
			if cred.EncryptedPassword != "" {
				if dec, decErr := s.cipher.Decrypt(cred.EncryptedPassword); decErr == nil {
					pass = dec
				}
			}
		}
	}
	return user, pass
}

func (s *Service) GetSavedCredential(serverID int64, containerName string) (string, string) {
	if s.store == nil || s.cipher == nil {
		return "", ""
	}
	cred, err := s.store.GetServiceCredential(serverID, containerName, "es")
	if err != nil || cred == nil {
		return "", ""
	}
	pass := ""
	if cred.EncryptedPassword != "" {
		if dec, decErr := s.cipher.Decrypt(cred.EncryptedPassword); decErr == nil {
			pass = dec
		}
	}
	return cred.Username, pass
}

func (s *Service) SaveCredential(serverID int64, containerName, username, password string) error {
	if s.store == nil || s.cipher == nil {
		return nil
	}
	enc, err := s.cipher.Encrypt(password)
	if err != nil {
		return err
	}
	return s.store.UpsertServiceCredential(&db.ServiceCredential{
		ServerID:          serverID,
		ContainerName:     containerName,
		ServiceType:       "es",
		Username:          username,
		EncryptedPassword: enc,
	})
}

func (s *Service) newHTTPClient(serverID int64, targetAddr string) *http.Client {
	transport := &http.Transport{
		Proxy: nil,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // Support ES 8.x self-signed HTTPS certs
		},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			cli, err := s.pool.GetClient(serverID)
			if err != nil {
				return nil, err
			}
			conn, err := cli.Dial("tcp", targetAddr)
			if err != nil {
				s.pool.Invalidate(serverID)
				cli, err = s.pool.GetClient(serverID)
				if err != nil {
					return nil, err
				}
				conn, err = cli.Dial("tcp", targetAddr)
				if err != nil {
					return nil, err
				}
			}
			return conn, nil
		},
		DisableKeepAlives:     true,
		ResponseHeaderTimeout: 15 * time.Second,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   20 * time.Second,
	}
}

func (s *Service) doRequest(ctx context.Context, spec ConnSpec, scheme, method, path string, body []byte) (int, []byte, bool, error) {
	addr := resolveAddr(spec)
	if scheme != "https" {
		scheme = "http"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	reqURL := fmt.Sprintf("%s://%s%s", scheme, addr, path)

	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return 0, nil, false, err
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	user, pass := s.resolveCredentials(spec)
	if user != "" || pass != "" {
		req.SetBasicAuth(user, pass)
	}

	client := s.newHTTPClient(spec.ServerID, addr)
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, false, err
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, maxResponseBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return resp.StatusCode, nil, false, err
	}
	truncated := false
	if len(raw) > maxResponseBytes {
		raw = raw[:maxResponseBytes]
		truncated = true
	}
	return resp.StatusCode, raw, truncated, nil
}

// GetOverview connects to ES over SSH tunnel, auto-detects HTTP/HTTPS if needed, and lists indices.
func (s *Service) GetOverview(ctx context.Context, spec ConnSpec) *Overview {
	addr := resolveAddr(spec)
	scheme := strings.ToLower(strings.TrimSpace(spec.Scheme))
	autoDetect := scheme == ""
	if scheme != "https" {
		scheme = "http"
	}

	ov := &Overview{
		TargetAddr: addr,
		Scheme:     scheme,
		Indices:    make([]IndexInfo, 0),
	}

	code, rootBody, _, err := s.doRequest(ctx, spec, scheme, http.MethodGet, "/", nil)
	if err != nil && (autoDetect || scheme == "http") {
		// ES 8.x defaults to HTTPS; try automatic fallback
		if code2, body2, _, err2 := s.doRequest(ctx, spec, "https", http.MethodGet, "/", nil); err2 == nil {
			scheme = "https"
			ov.Scheme = "https"
			code = code2
			rootBody = body2
			err = nil
		}
	}
	if err != nil {
		ov.Error = err.Error()
		return ov
	}
	if code == http.StatusUnauthorized || code == http.StatusForbidden {
		ov.AuthRequired = true
		ov.Error = fmt.Sprintf("认证失败 (HTTP %d)，请输入用户名与密码", code)
		return ov
	}
	if code < 200 || code >= 300 {
		ov.Error = fmt.Sprintf("ES 返回异常状态 HTTP %d: %s", code, truncateText(string(rootBody), 240))
		return ov
	}

	var rootInfo struct {
		ClusterName string `json:"cluster_name"`
		Version     struct {
			Number string `json:"number"`
		} `json:"version"`
	}
	if err := json.Unmarshal(rootBody, &rootInfo); err == nil {
		ov.ClusterName = rootInfo.ClusterName
		ov.Version = rootInfo.Version.Number
	}

	ov.Connected = true
	if spec.SaveAuth && (spec.Username != "" || spec.Password != "") {
		_ = s.SaveCredential(spec.ServerID, spec.ContainerName, spec.Username, spec.Password)
	}

	// Cluster health
	if hCode, hBody, _, hErr := s.doRequest(ctx, spec, scheme, http.MethodGet, "/_cluster/health", nil); hErr == nil && hCode == 200 {
		var health struct {
			Status        string `json:"status"`
			NumberOfNodes int    `json:"number_of_nodes"`
		}
		if json.Unmarshal(hBody, &health) == nil {
			ov.Status = health.Status
			ov.NodeCount = health.NumberOfNodes
		}
	}

	// Indices list
	if iCode, iBody, _, iErr := s.doRequest(ctx, spec, scheme, http.MethodGet, "/_cat/indices?format=json&bytes=b", nil); iErr == nil && iCode == 200 {
		var rawIndices []struct {
			Health    string `json:"health"`
			Status    string `json:"status"`
			Index     string `json:"index"`
			Pri       string `json:"pri"`
			Rep       string `json:"rep"`
			DocsCount string `json:"docs.count"`
			StoreSize string `json:"store.size"`
		}
		if json.Unmarshal(iBody, &rawIndices) == nil {
			var totalDocs int64
			for _, ri := range rawIndices {
				docs, _ := strconv.ParseInt(ri.DocsCount, 10, 64)
				storeB, _ := strconv.ParseInt(ri.StoreSize, 10, 64)
				totalDocs += docs
				ov.Indices = append(ov.Indices, IndexInfo{
					Name:       ri.Index,
					Health:     ri.Health,
					Status:     ri.Status,
					DocsCount:  docs,
					StoreBytes: storeB,
					StoreSize:  formatBytes(storeB),
					Pri:        ri.Pri,
					Rep:        ri.Rep,
				})
			}
			sort.Slice(ov.Indices, func(i, j int) bool {
				return ov.Indices[i].Name < ov.Indices[j].Name
			})
			ov.IndexCount = len(ov.Indices)
			ov.TotalDocs = totalDocs
		}
	}

	return ov
}

// SearchDocs executes a paginated search against an index.
func (s *Service) SearchDocs(ctx context.Context, spec ConnSpec, index, query string, from, size int) (*SearchResult, error) {
	if strings.TrimSpace(index) == "" {
		return nil, fmt.Errorf("index 不能为空")
	}
	if from < 0 {
		from = 0
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}

	var qObj map[string]any
	trimmed := strings.TrimSpace(query)
	if trimmed == "" || trimmed == "*" {
		qObj = map[string]any{"match_all": map[string]any{}}
	} else {
		qObj = map[string]any{
			"query_string": map[string]any{
				"query": trimmed,
			},
		}
	}

	payload, _ := json.Marshal(map[string]any{
		"from":  from,
		"size":  size,
		"query": qObj,
	})

	path := fmt.Sprintf("/%s/_search", url.PathEscape(index))
	code, raw, _, err := s.doRequest(ctx, spec, spec.Scheme, http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}
	if code < 200 || code >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", code, truncateText(string(raw), 500))
	}

	return parseSearchResponse(raw)
}

func parseSearchResponse(raw []byte) (*SearchResult, error) {
	var parsed struct {
		Took int64 `json:"took"`
		Hits struct {
			Total json.RawMessage `json:"total"`
			Hits  []struct {
				ID     string          `json:"_id"`
				Index  string          `json:"_index"`
				Score  float64         `json:"_score"`
				Source json.RawMessage `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}

	var total int64
	// ES 7/8 returns {"value": 123, "relation": "eq"}; ES 6 returns integer 123
	var totalObj struct {
		Value int64 `json:"value"`
	}
	if json.Unmarshal(parsed.Hits.Total, &totalObj) == nil && len(parsed.Hits.Total) > 0 && parsed.Hits.Total[0] == '{' {
		total = totalObj.Value
	} else {
		_ = json.Unmarshal(parsed.Hits.Total, &total)
	}

	res := &SearchResult{
		Total:  total,
		TookMs: parsed.Took,
		Hits:   make([]DocHit, 0, len(parsed.Hits.Hits)),
	}
	for _, h := range parsed.Hits.Hits {
		res.Hits = append(res.Hits, DocHit{
			ID:     h.ID,
			Index:  h.Index,
			Score:  h.Score,
			Source: prettyJSON(h.Source),
		})
	}
	return res, nil
}

// GetIndexMeta returns formatted mapping and settings JSON for an index.
func (s *Service) GetIndexMeta(ctx context.Context, spec ConnSpec, index string) (*IndexMeta, error) {
	if strings.TrimSpace(index) == "" {
		return nil, fmt.Errorf("index 不能为空")
	}
	esc := url.PathEscape(index)
	_, mapRaw, _, err := s.doRequest(ctx, spec, spec.Scheme, http.MethodGet, "/"+esc+"/_mapping", nil)
	if err != nil {
		return nil, err
	}
	_, setRaw, _, err := s.doRequest(ctx, spec, spec.Scheme, http.MethodGet, "/"+esc+"/_settings", nil)
	if err != nil {
		return nil, err
	}
	return &IndexMeta{
		Index:    index,
		Mapping:  prettyJSON(mapRaw),
		Settings: prettyJSON(setRaw),
	}, nil
}

// ExecuteDSL executes a custom REST API call (Kibana Dev Tools style).
func (s *Service) ExecuteDSL(ctx context.Context, spec ConnSpec, method, path, body string) (*DSLResult, error) {
	m := strings.ToUpper(strings.TrimSpace(method))
	switch m {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodHead:
	default:
		return nil, fmt.Errorf("不支持的 HTTP 方法: %s", method)
	}
	p := strings.TrimSpace(path)
	if p == "" {
		p = "/_search"
	}

	start := time.Now()
	code, raw, truncated, err := s.doRequest(ctx, spec, spec.Scheme, m, p, []byte(strings.TrimSpace(body)))
	took := time.Since(start).Milliseconds()
	if err != nil {
		return nil, err
	}
	return &DSLResult{
		StatusCode: code,
		TookMs:     took,
		Body:       prettyJSON(raw),
		Truncated:  truncated,
	}, nil
}

func prettyJSON(raw []byte) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return ""
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, trimmed, "", "  "); err == nil {
		return buf.String()
	}
	return string(trimmed)
}

func truncateText(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func formatBytes(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	if b < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	}
	if b < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	}
	return fmt.Sprintf("%.2f GB", float64(b)/(1024*1024*1024))
}
