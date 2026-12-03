package redisops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"LManger/internal/crypto"
	"LManger/internal/db"
	"LManger/internal/sshpool"

	"github.com/redis/go-redis/v9"
)

// ConnSpec identifies a Redis container endpoint tunneled over SSH.
type ConnSpec struct {
	ServerID      int64  `json:"serverId"`
	ContainerName string `json:"containerName"`
	HostPort      string `json:"hostPort"`
	ContainerIP   string `json:"containerIp"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	SaveAuth      bool   `json:"saveAuth"`
}

type DBInfo struct {
	Index int   `json:"index"`
	Keys  int64 `json:"keys"`
}

type RedisOverview struct {
	Connected    bool     `json:"connected"`
	AuthRequired bool     `json:"authRequired"`
	TargetAddr   string   `json:"targetAddr"`
	Version      string   `json:"version"`
	UsedMemory   string   `json:"usedMemory"`
	DBs          []DBInfo `json:"dbs"`
	Error        string   `json:"error"`
}

type ScanResult struct {
	Keys       []string `json:"keys"`
	NextCursor uint64   `json:"nextCursor"`
	Done       bool     `json:"done"`
}

type HashEntry struct {
	Field string `json:"field"`
	Value string `json:"value"`
}

type ZSetEntry struct {
	Member string  `json:"member"`
	Score  float64 `json:"score"`
}

type KeyValueDetail struct {
	Key        string      `json:"key"`
	Type       string      `json:"type"`
	TTL        int64       `json:"ttl"` // seconds; -1 persistent; -2 missing
	Length     int64       `json:"length"`
	StringVal  string      `json:"stringVal"`
	HashVal    []HashEntry `json:"hashVal"`
	ListVal    []string    `json:"listVal"`
	SetVal     []string    `json:"setVal"`
	ZSetVal    []ZSetEntry `json:"zsetVal"`
}

// Service provides Redis browsing, CRUD, and CLI over LManger's SSH connection pool.
type Service struct {
	pool   *sshpool.Pool
	store  *db.Store
	cipher *crypto.Cipher
}

func NewService(pool *sshpool.Pool, store *db.Store, c *crypto.Cipher) *Service {
	return &Service{
		pool:   pool,
		store:  store,
		cipher: c,
	}
}

func resolveAddr(spec ConnSpec) string {
	if p := strings.TrimSpace(spec.HostPort); p != "" {
		return net.JoinHostPort("127.0.0.1", p)
	}
	if ip := strings.TrimSpace(spec.ContainerIP); ip != "" {
		return net.JoinHostPort(ip, "6379")
	}
	return "127.0.0.1:6379"
}

func (s *Service) resolveCredentials(spec ConnSpec) (string, string) {
	user := spec.Username
	pass := spec.Password
	if pass == "" && s.store != nil && s.cipher != nil {
		if cred, err := s.store.GetServiceCredential(spec.ServerID, spec.ContainerName, "redis"); err == nil {
			if user == "" {
				user = cred.Username
			}
			if dec, decErr := s.cipher.Decrypt(cred.EncryptedPassword); decErr == nil {
				pass = dec
			}
		}
	}
	return user, pass
}

// noDeadlineConn wraps ssh.Client.Dial's net.Conn because x/crypto/ssh channels do not support deadlines,
// whereas go-redis/v9 calls SetReadDeadline/SetWriteDeadline on every command.
type noDeadlineConn struct {
	net.Conn
}

func (c *noDeadlineConn) SetDeadline(time.Time) error      { return nil }
func (c *noDeadlineConn) SetReadDeadline(time.Time) error  { return nil }
func (c *noDeadlineConn) SetWriteDeadline(time.Time) error { return nil }

func (s *Service) newClient(spec ConnSpec, dbIdx int) (*redis.Client, string) {
	addr := resolveAddr(spec)
	user, pass := s.resolveCredentials(spec)

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Username: user,
		Password: pass,
		DB:       dbIdx,
		PoolSize: 2,
		Dialer: func(ctx context.Context, network, target string) (net.Conn, error) {
			cli, err := s.pool.GetClient(spec.ServerID)
			if err != nil {
				return nil, err
			}
			conn, err := cli.Dial(network, target)
			if err != nil {
				// Retry once with fresh SSH connection if tunnel failed
				s.pool.Invalidate(spec.ServerID)
				cli, err2 := s.pool.GetClient(spec.ServerID)
				if err2 != nil {
					return nil, err
				}
				conn, err = cli.Dial(network, target)
				if err != nil {
					return nil, err
				}
			}
			return &noDeadlineConn{Conn: conn}, nil
		},
		DialTimeout:  8 * time.Second,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})
	return rdb, addr
}

func isAuthError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "NOAUTH") ||
		strings.Contains(msg, "WRONGPASS") ||
		strings.Contains(msg, "ERR AUTH") ||
		strings.Contains(msg, "NOPERM")
}

// SaveCredential encrypts and saves Redis auth credentials for a container.
func (s *Service) SaveCredential(serverID int64, containerName, username, password string) error {
	enc, err := s.cipher.Encrypt(password)
	if err != nil {
		return err
	}
	return s.store.UpsertServiceCredential(&db.ServiceCredential{
		ServerID:          serverID,
		ContainerName:     containerName,
		ServiceType:       "redis",
		Username:          username,
		EncryptedPassword: enc,
	})
}

var dbKeyspaceRe = regexp.MustCompile(`^db(\d+):keys=(\d+)`)

// GetOverview connects to Redis over SSH tunnel, checks auth, and returns DB list + server info.
func (s *Service) GetOverview(ctx context.Context, spec ConnSpec) *RedisOverview {
	rdb, addr := s.newClient(spec, 0)
	defer rdb.Close()

	ov := &RedisOverview{
		TargetAddr: addr,
		DBs:        make([]DBInfo, 0),
	}

	if err := rdb.Ping(ctx).Err(); err != nil {
		ov.Connected = false
		ov.AuthRequired = isAuthError(err)
		ov.Error = err.Error()
		return ov
	}

	ov.Connected = true
	if spec.SaveAuth && spec.Password != "" {
		_ = s.SaveCredential(spec.ServerID, spec.ContainerName, spec.Username, spec.Password)
	}

	// Determine DB count (default 16)
	dbCount := 16
	if cfgMap, err := rdb.ConfigGet(ctx, "databases").Result(); err == nil {
		if v, ok := cfgMap["databases"]; ok {
			if n, convErr := strconv.Atoi(v); convErr == nil && n > 0 && n <= 128 {
				dbCount = n
			}
		}
	}

	keyCounts := make(map[int]int64)
	if infoStr, err := rdb.Info(ctx, "server", "memory", "keyspace").Result(); err == nil {
		for _, line := range strings.Split(infoStr, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "redis_version:") {
				ov.Version = strings.TrimPrefix(line, "redis_version:")
			} else if strings.HasPrefix(line, "used_memory_human:") {
				ov.UsedMemory = strings.TrimPrefix(line, "used_memory_human:")
			} else if m := dbKeyspaceRe.FindStringSubmatch(line); len(m) == 3 {
				idx, _ := strconv.Atoi(m[1])
				cnt, _ := strconv.ParseInt(m[2], 10, 64)
				keyCounts[idx] = cnt
				if idx+1 > dbCount {
					dbCount = idx + 1
				}
			}
		}
	}

	for i := 0; i < dbCount; i++ {
		ov.DBs = append(ov.DBs, DBInfo{
			Index: i,
			Keys:  keyCounts[i],
		})
	}
	return ov
}

// ScanKeys uses non-blocking SCAN to fetch a batch of keys matching pattern.
func (s *Service) ScanKeys(ctx context.Context, spec ConnSpec, dbIdx int, pattern string, cursor uint64, count int64) (*ScanResult, error) {
	if strings.TrimSpace(pattern) == "" {
		pattern = "*"
	}
	if count <= 0 || count > 2000 {
		count = 200
	}
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()

	collected := make([]string, 0, count)
	seen := make(map[string]struct{})
	cur := cursor

	// Loop up to 12 SCAN iterations until we have at least `count` keys or reach cursor 0
	for iter := 0; iter < 12 && int64(len(collected)) < count; iter++ {
		keys, next, err := rdb.Scan(ctx, cur, pattern, count).Result()
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			if _, ok := seen[k]; !ok {
				seen[k] = struct{}{}
				collected = append(collected, k)
			}
		}
		cur = next
		if cur == 0 {
			break
		}
	}
	sort.Strings(collected)
	return &ScanResult{
		Keys:       collected,
		NextCursor: cur,
		Done:       cur == 0,
	}, nil
}

// GetKeyValue fetches key type, TTL, and structured value.
func (s *Service) GetKeyValue(ctx context.Context, spec ConnSpec, dbIdx int, key string) (*KeyValueDetail, error) {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()

	kType, err := rdb.Type(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	if kType == "none" {
		return nil, fmt.Errorf("key 不存在或已过期: %s", key)
	}

	ttlDur, err := rdb.TTL(ctx, key).Result()
	var ttlSec int64 = -1
	if err == nil {
		if ttlDur == -2*time.Nanosecond || ttlDur == -2*time.Second {
			ttlSec = -2
		} else if ttlDur < 0 {
			ttlSec = -1
		} else {
			ttlSec = int64(ttlDur.Seconds())
		}
	}

	detail := &KeyValueDetail{
		Key:     key,
		Type:    kType,
		TTL:     ttlSec,
		HashVal: make([]HashEntry, 0),
		ListVal: make([]string, 0),
		SetVal:  make([]string, 0),
		ZSetVal: make([]ZSetEntry, 0),
	}

	switch kType {
	case "string":
		val, err := rdb.Get(ctx, key).Result()
		if err != nil {
			return nil, err
		}
		detail.StringVal = val
		detail.Length = int64(len(val))

	case "hash":
		m, err := rdb.HGetAll(ctx, key).Result()
		if err != nil {
			return nil, err
		}
		keys := make([]string, 0, len(m))
		for f := range m {
			keys = append(keys, f)
		}
		sort.Strings(keys)
		for _, f := range keys {
			detail.HashVal = append(detail.HashVal, HashEntry{Field: f, Value: m[f]})
		}
		detail.Length = int64(len(detail.HashVal))

	case "list":
		ln, _ := rdb.LLen(ctx, key).Result()
		vals, err := rdb.LRange(ctx, key, 0, 499).Result()
		if err != nil {
			return nil, err
		}
		detail.ListVal = vals
		detail.Length = ln

	case "set":
		ln, _ := rdb.SCard(ctx, key).Result()
		vals, err := rdb.SMembers(ctx, key).Result()
		if err != nil {
			return nil, err
		}
		sort.Strings(vals)
		if len(vals) > 500 {
			vals = vals[:500]
		}
		detail.SetVal = vals
		detail.Length = ln

	case "zset":
		ln, _ := rdb.ZCard(ctx, key).Result()
		zs, err := rdb.ZRangeWithScores(ctx, key, 0, 499).Result()
		if err != nil {
			return nil, err
		}
		for _, z := range zs {
			detail.ZSetVal = append(detail.ZSetVal, ZSetEntry{
				Member: fmt.Sprint(z.Member),
				Score:  z.Score,
			})
		}
		detail.Length = ln
	}

	return detail, nil
}

// SetString updates a string value, optionally preserving TTL when ttlSec == -99.
func (s *Service) SetString(ctx context.Context, spec ConnSpec, dbIdx int, key, value string, ttlSec int64) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()

	if ttlSec == -99 {
		return rdb.Set(ctx, key, value, redis.KeepTTL).Err()
	}
	if ttlSec <= 0 {
		return rdb.Set(ctx, key, value, 0).Err()
	}
	return rdb.Set(ctx, key, value, time.Duration(ttlSec)*time.Second).Err()
}

// CreateKey creates a new Redis key of type string/hash/list/set/zset.
func (s *Service) CreateKey(ctx context.Context, spec ConnSpec, dbIdx int, key, keyType, value, field string, score float64, ttlSec int64) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("Key 名称不能为空")
	}
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()

	var err error
	switch strings.ToLower(keyType) {
	case "string":
		exp := time.Duration(0)
		if ttlSec > 0 {
			exp = time.Duration(ttlSec) * time.Second
		}
		return rdb.Set(ctx, key, value, exp).Err()
	case "hash":
		if field == "" {
			field = "field1"
		}
		err = rdb.HSet(ctx, key, field, value).Err()
	case "list":
		err = rdb.RPush(ctx, key, value).Err()
	case "set":
		err = rdb.SAdd(ctx, key, value).Err()
	case "zset":
		err = rdb.ZAdd(ctx, key, redis.Z{Score: score, Member: value}).Err()
	default:
		return fmt.Errorf("不支持的数据类型: %s", keyType)
	}
	if err != nil {
		return err
	}
	if ttlSec > 0 {
		_ = rdb.Expire(ctx, key, time.Duration(ttlSec)*time.Second).Err()
	}
	return nil
}

func (s *Service) SetTTL(ctx context.Context, spec ConnSpec, dbIdx int, key string, ttlSec int64) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	if ttlSec <= 0 {
		return rdb.Persist(ctx, key).Err()
	}
	return rdb.Expire(ctx, key, time.Duration(ttlSec)*time.Second).Err()
}

func (s *Service) RenameKey(ctx context.Context, spec ConnSpec, dbIdx int, oldKey, newKey string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.Rename(ctx, oldKey, newKey).Err()
}

func (s *Service) DeleteKey(ctx context.Context, spec ConnSpec, dbIdx int, key string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.Del(ctx, key).Err()
}

func (s *Service) HashSetField(ctx context.Context, spec ConnSpec, dbIdx int, key, field, value string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.HSet(ctx, key, field, value).Err()
}

func (s *Service) HashDelField(ctx context.Context, spec ConnSpec, dbIdx int, key, field string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.HDel(ctx, key, field).Err()
}

func (s *Service) ListPush(ctx context.Context, spec ConnSpec, dbIdx int, key, value string, head bool) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	if head {
		return rdb.LPush(ctx, key, value).Err()
	}
	return rdb.RPush(ctx, key, value).Err()
}

func (s *Service) ListSetIndex(ctx context.Context, spec ConnSpec, dbIdx int, key string, index int64, value string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.LSet(ctx, key, index, value).Err()
}

func (s *Service) ListRemoveValue(ctx context.Context, spec ConnSpec, dbIdx int, key, value string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.LRem(ctx, key, 1, value).Err()
}

func (s *Service) SetAddMember(ctx context.Context, spec ConnSpec, dbIdx int, key, member string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.SAdd(ctx, key, member).Err()
}

func (s *Service) SetRemMember(ctx context.Context, spec ConnSpec, dbIdx int, key, member string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.SRem(ctx, key, member).Err()
}

func (s *Service) ZSetAddMember(ctx context.Context, spec ConnSpec, dbIdx int, key, member string, score float64) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.ZAdd(ctx, key, redis.Z{Score: score, Member: member}).Err()
}

func (s *Service) ZSetRemMember(ctx context.Context, spec ConnSpec, dbIdx int, key, member string) error {
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()
	return rdb.ZRem(ctx, key, member).Err()
}

// ExecCommand executes a raw Redis CLI command line and formats the reply cleanly.
func (s *Service) ExecCommand(ctx context.Context, spec ConnSpec, dbIdx int, cmdLine string) (string, error) {
	tokens := splitCommandArgs(cmdLine)
	if len(tokens) == 0 {
		return "", nil
	}
	args := make([]any, len(tokens))
	for i, t := range tokens {
		args[i] = t
	}
	rdb, _ := s.newClient(spec, dbIdx)
	defer rdb.Close()

	res, err := rdb.Do(ctx, args...).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "(nil)", nil
		}
		return "", err
	}
	return formatReply(res), nil
}

func splitCommandArgs(line string) []string {
	var args []string
	var cur strings.Builder
	inQuote := rune(0)
	escaped := false

	for _, r := range line {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && inQuote != 0 {
			escaped = true
			continue
		}
		if inQuote != 0 {
			if r == inQuote {
				inQuote = 0
			} else {
				cur.WriteRune(r)
			}
			continue
		}
		if r == '"' || r == '\'' {
			inQuote = r
			continue
		}
		if r == ' ' || r == '\t' {
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}

func formatReply(v any) string {
	switch val := v.(type) {
	case nil:
		return "(nil)"
	case string:
		return val
	case []byte:
		return string(val)
	case int64, float64, bool:
		return fmt.Sprint(val)
	case []any:
		if len(val) == 0 {
			return "(empty array)"
		}
		var sb strings.Builder
		for i, item := range val {
			sb.WriteString(fmt.Sprintf("%d) %s\n", i+1, formatReply(item)))
		}
		return strings.TrimRight(sb.String(), "\n")
	default:
		b, err := json.MarshalIndent(val, "", "  ")
		if err == nil {
			return string(b)
		}
		return fmt.Sprint(val)
	}
}
