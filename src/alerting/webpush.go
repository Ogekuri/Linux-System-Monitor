package alerting

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultWebPushSubject is the default VAPID contact URI used in RFC 8292 JWT claims.
	// @brief Define the canonical default VAPID subject URI.
	// @details Used whenever alerting:web-push-subject is omitted or empty.
	// @satisfies REQ-089
	DefaultWebPushSubject = "mailto:systemmonitor@localhost"

	defaultWebPushTimeout     = 10 * time.Second
	defaultWebPushTTLSeconds  = 86400
	defaultWebPushRecordSize  = 4096
	maxWebPushPlaintextBytes  = 3993
	webPushHeaderLength       = 86
	vapidTokenLifetime        = 12 * time.Hour
	webPushAuthSecretLen      = 16
	webPushPublicKeyLen       = 65
	webPushPrivateKeyLen      = 32
	webPushSaltLen            = 16
	webPushDirPerm            = 0o700
	webPushFilePerm           = 0o600
	webPushKeyInfoPrefix      = "WebPush: info\x00"
	webPushCEKInfo            = "Content-Encoding: aes128gcm\x00"
	webPushNonceInfo          = "Content-Encoding: nonce\x00"
)

// ErrSubscriptionGone indicates the push service returned HTTP 404 or 410 and the subscription must be pruned.
// @brief Sentinel error identifying an expired or unregistered Web Push subscription.
// @details Returned by WebPushClient.Send on HTTP 404 or 410 responses to trigger automatic pruning.
// @satisfies DES-128 REQ-094
var ErrSubscriptionGone = errors.New("web push subscription expired")

// ErrWebPushDisabled indicates Web Push notifications are disabled in active configuration.
// @brief Sentinel error returned when attempting Web Push subscription management while disabled.
// @satisfies REQ-089 REQ-093
var ErrWebPushDisabled = errors.New("web push notifications are disabled")

// ErrWebPushSubscriptionMissing means the requested endpoint has no saved subscription.
// @brief Identify a test notification that could not select a stored subscription.
// @satisfies REQ-158 REQ-159
var ErrWebPushSubscriptionMissing = errors.New("web push subscription is not registered")

// WebPushKeys carries the client-supplied ECDH public key and authentication secret.
// @brief Store browser PushSubscription key material (p256dh and auth).
// @details Never serialized into REST responses, status snapshots, or logs.
// @satisfies CTN-020 DES-127 REQ-093
type WebPushKeys struct {
	P256DH string `json:"p256dh"`
	Auth   string `json:"auth"`
}

// WebPushSubscription represents one browser PushSubscription registered for background alerts.
// @brief Store one validated Web Push endpoint and its encryption keys.
// @details Persisted atomically in webpush.json with 0600 permissions and deduplicated by Endpoint.
// @satisfies CTN-020 DES-127 REQ-093
type WebPushSubscription struct {
	Endpoint  string      `json:"endpoint"`
	Keys      WebPushKeys `json:"keys"`
	CreatedAt string      `json:"created_at,omitempty"`
	UserAgent string      `json:"user_agent,omitempty"`
}

// WebPushPayload defines the JSON notification document encrypted and pushed to Service Workers.
// @brief Carry structured alert title, body, tag, and metadata for Web Push delivery.
// @details Encrypted with RFC 8291/8188 aes128gcm and rendered by sw.js.
// @satisfies DES-128 REQ-094 REQ-098
type WebPushPayload struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	Tag       string `json:"tag,omitempty"`
	EventType string `json:"event_type,omitempty"`
	Key       string `json:"key,omitempty"`
	State     string `json:"state,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	URL       string `json:"url,omitempty"`
}

// WebPushConfigSnapshot carries public, secret-free Web Push configuration for REST API clients.
// @brief Expose enabled flag, VAPID public key, subject, and subscriber count without secrets.
// @details Returned by GET /api/v1/push/config; omits VAPID private key and subscription key material.
// @satisfies CTN-020 REQ-092
type WebPushConfigSnapshot struct {
	Enabled         bool   `json:"enabled"`
	PublicKey       string `json:"publicKey"`
	Subject         string `json:"subject"`
	SubscriberCount int    `json:"subscriberCount"`
}

type webPushStateDocument struct {
	VAPIDPrivateKey string                `json:"vapid_private_key"`
	VAPIDPublicKey  string                `json:"vapid_public_key"`
	Subscriptions   []WebPushSubscription `json:"subscriptions"`
}

// WebPushStore manages P-256 VAPID keys and Web Push subscriptions with atomic 0600 persistence.
// @brief Persist and manage VAPID P-256 keys and deduplicated Web Push subscriptions.
// @details Thread-safe; auto-generates P-256 keys when absent and writes JSON atomically with 0600 mode.
// @satisfies CTN-018 CTN-020 DES-122 DES-127 REQ-090 REQ-091 REQ-093
type WebPushStore struct {
	mu            sync.RWMutex
	statePath     string
	privateKeyB64 string
	publicKeyB64  string
	subscriptions []WebPushSubscription
}

// NewWebPushStore loads existing VAPID keys and subscriptions from statePath or generates and persists a new keypair.
// @brief Create or load a WebPushStore backed by statePath (or in-memory when statePath is empty).
// @details Creates parent directories with 0700 permissions and persists state files atomically with 0600 permissions.
// @param statePath Filesystem path to webpush.json; empty string runs in-memory without disk I/O.
// @return Initialized WebPushStore pointer or an error.
// @satisfies CTN-018 DES-127 REQ-090 REQ-091
func NewWebPushStore(statePath string) (*WebPushStore, error) {
	trimmed := strings.TrimSpace(statePath)
	store := &WebPushStore{
		statePath:     trimmed,
		subscriptions: []WebPushSubscription{},
	}

	if trimmed != "" {
		data, err := os.ReadFile(trimmed)
		if err == nil {
			var doc webPushStateDocument
			if unmarshalErr := json.Unmarshal(data, &doc); unmarshalErr != nil {
				return nil, fmt.Errorf("invalid web push state file %s: %w", trimmed, unmarshalErr)
			}
			privBytes, decErr := decodeBase64URL(doc.VAPIDPrivateKey)
			if decErr == nil && len(privBytes) == webPushPrivateKeyLen {
				if privKey, keyErr := ecdh.P256().NewPrivateKey(privBytes); keyErr == nil {
					store.privateKeyB64 = base64.RawURLEncoding.EncodeToString(privBytes)
					store.publicKeyB64 = base64.RawURLEncoding.EncodeToString(privKey.PublicKey().Bytes())
					for _, sub := range doc.Subscriptions {
						if err := ValidateWebPushSubscription(sub); err == nil {
							store.subscriptions = append(store.subscriptions, normalizeSubscription(sub))
						}
					}
					return store, nil
				}
			}
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("cannot read web push state file %s: %w", trimmed, err)
		}
	}

	privKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate VAPID P-256 keypair: %w", err)
	}
	store.privateKeyB64 = base64.RawURLEncoding.EncodeToString(privKey.Bytes())
	store.publicKeyB64 = base64.RawURLEncoding.EncodeToString(privKey.PublicKey().Bytes())

	if trimmed != "" {
		if err := store.persistLocked(); err != nil {
			return nil, err
		}
	}
	return store, nil
}

// StatePath returns the backing filesystem path configured for this store.
// @brief Return the store's persistence path.
// @details Complexity: O(1).
// @return Configured state file path (empty for in-memory stores).
// @satisfies DES-127 REQ-090
func (s *WebPushStore) StatePath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.statePath
}

// PublicKey returns the base64url-encoded 65-byte uncompressed VAPID P-256 public key.
// @brief Return the public VAPID applicationServerKey for browser PushManager.subscribe.
// @details Complexity: O(1). Safe to expose in GET /api/v1/push/config.
// @return Raw base64url-encoded P-256 public key string.
// @satisfies DES-127 REQ-092
func (s *WebPushStore) PublicKey() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.publicKeyB64
}

// SubscriberCount returns the number of active stored Web Push subscriptions.
// @brief Return the count of stored Web Push subscriptions.
// @details Complexity: O(1).
// @return Active subscriber count.
// @satisfies DES-127 REQ-088 REQ-092
func (s *WebPushStore) SubscriberCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.subscriptions)
}

// Subscriptions returns a defensive copy of all stored Web Push subscriptions.
// @brief Copy stored Web Push subscriptions safely under read lock.
// @details Complexity: O(N) over subscriber count.
// @return Defensive slice copy of stored WebPushSubscription entries.
// @satisfies DES-127 REQ-094
func (s *WebPushStore) Subscriptions() []WebPushSubscription {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]WebPushSubscription, len(s.subscriptions))
	copy(out, s.subscriptions)
	return out
}

// @brief Look up a stored subscription without exposing the other subscriptions.
// @satisfies REQ-158
func (s *WebPushStore) subscription(endpoint string) (WebPushSubscription, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, sub := range s.subscriptions {
		if sub.Endpoint == endpoint {
			return sub, true
		}
	}
	return WebPushSubscription{}, false
}

// Secrets returns all sensitive cryptographic strings held in the store for redaction purposes.
// @brief Collect VAPID private key and subscription key secrets for log/error redaction.
// @details Complexity: O(N) over subscriber count. Never logged directly.
// @return Slice of secret strings to scrub via RedactSecretList.
// @satisfies CTN-020 DES-127
func (s *WebPushStore) Secrets() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	secrets := make([]string, 0, 1+2*len(s.subscriptions))
	if s.privateKeyB64 != "" {
		secrets = append(secrets, s.privateKeyB64)
	}
	for _, sub := range s.subscriptions {
		if sub.Keys.Auth != "" {
			secrets = append(secrets, sub.Keys.Auth)
		}
		if sub.Keys.P256DH != "" {
			secrets = append(secrets, sub.Keys.P256DH)
		}
	}
	return secrets
}

// keyPair returns the VAPID ECDSA private key and raw base64url public key string.
// @brief Construct the ECDSA P-256 private key from stored bytes for ES256 JWT signing.
// @satisfies CTN-018 DES-128
func (s *WebPushStore) keyPair() (*ecdsa.PrivateKey, string, string, error) {
	s.mu.RLock()
	privB64 := s.privateKeyB64
	pubB64 := s.publicKeyB64
	s.mu.RUnlock()

	privBytes, err := decodeBase64URL(privB64)
	if err != nil || len(privBytes) != webPushPrivateKeyLen {
		return nil, "", "", fmt.Errorf("invalid stored VAPID private key")
	}
	privECDH, err := ecdh.P256().NewPrivateKey(privBytes)
	if err != nil {
		return nil, "", "", fmt.Errorf("parse stored VAPID private key: %w", err)
	}
	pubBytes := privECDH.PublicKey().Bytes()
	if len(pubBytes) != webPushPublicKeyLen || pubBytes[0] != 0x04 {
		return nil, "", "", fmt.Errorf("invalid derived VAPID public key")
	}
	ecdsaKey := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     new(big.Int).SetBytes(pubBytes[1:33]),
			Y:     new(big.Int).SetBytes(pubBytes[33:65]),
		},
		D: new(big.Int).SetBytes(privBytes),
	}
	return ecdsaKey, pubB64, privB64, nil
}

// ValidateWebPushSubscription checks endpoint URL syntax and P-256/auth cryptographic key material.
// @brief Validate a browser Web Push subscription payload before persistence or delivery.
// @details Requires an http/https endpoint with host, a valid 65-byte uncompressed P-256 p256dh key, and a 16-byte auth secret.
// @param sub Candidate WebPushSubscription to validate.
// @return Nil if valid, or a descriptive validation error without echoing secret values.
// @satisfies CTN-020 DES-127 REQ-093
func ValidateWebPushSubscription(sub WebPushSubscription) error {
	ep := strings.TrimSpace(sub.Endpoint)
	if ep == "" {
		return fmt.Errorf("subscription endpoint must not be empty")
	}
	parsed, err := url.Parse(ep)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return fmt.Errorf("subscription endpoint must be a valid http or https URL")
	}
	p256dhBytes, err := decodeBase64URL(sub.Keys.P256DH)
	if err != nil || len(p256dhBytes) != webPushPublicKeyLen {
		return fmt.Errorf("subscription keys.p256dh must be a valid base64url uncompressed P-256 public key")
	}
	if _, err := ecdh.P256().NewPublicKey(p256dhBytes); err != nil {
		return fmt.Errorf("subscription keys.p256dh is not a valid P-256 curve point")
	}
	authBytes, err := decodeBase64URL(sub.Keys.Auth)
	if err != nil || len(authBytes) != webPushAuthSecretLen {
		return fmt.Errorf("subscription keys.auth must be a valid 16-byte base64url secret")
	}
	return nil
}

// @brief Normalize whitespace and canonical base64url encoding on a validated subscription.
func normalizeSubscription(sub WebPushSubscription) WebPushSubscription {
	p256dhBytes, _ := decodeBase64URL(sub.Keys.P256DH)
	authBytes, _ := decodeBase64URL(sub.Keys.Auth)
	created := strings.TrimSpace(sub.CreatedAt)
	if created == "" {
		created = time.Now().UTC().Format(time.RFC3339)
	}
	return WebPushSubscription{
		Endpoint: strings.TrimSpace(sub.Endpoint),
		Keys: WebPushKeys{
			P256DH: base64.RawURLEncoding.EncodeToString(p256dhBytes),
			Auth:   base64.RawURLEncoding.EncodeToString(authBytes),
		},
		CreatedAt: created,
		UserAgent: strings.TrimSpace(sub.UserAgent),
	}
}

// Subscribe validates, deduplicates by endpoint, and atomically persists a Web Push subscription.
// @brief Register or update a Web Push subscription in the store.
// @details Deduplicates by endpoint URL, replacing existing keys if already present, and persists atomically with 0600 permissions.
// @param sub Candidate WebPushSubscription.
// @return True if newly created (false if updated), plus any validation or persistence error.
// @satisfies DES-127 REQ-090 REQ-093
func (s *WebPushStore) Subscribe(sub WebPushSubscription) (bool, error) {
	if err := ValidateWebPushSubscription(sub); err != nil {
		return false, err
	}
	norm := normalizeSubscription(sub)

	s.mu.Lock()
	defer s.mu.Unlock()

	prev := make([]WebPushSubscription, len(s.subscriptions))
	copy(prev, s.subscriptions)

	created := true
	for i := range s.subscriptions {
		if s.subscriptions[i].Endpoint == norm.Endpoint {
			if s.subscriptions[i].CreatedAt != "" {
				norm.CreatedAt = s.subscriptions[i].CreatedAt
			}
			s.subscriptions[i] = norm
			created = false
			break
		}
	}
	if created {
		s.subscriptions = append(s.subscriptions, norm)
	}
	if err := s.persistLocked(); err != nil {
		s.subscriptions = prev
		return false, err
	}
	return created, nil
}

// Unsubscribe removes a subscription matching endpoint and persists atomically if modified.
// @brief Remove one Web Push subscription by endpoint URL.
// @details Complexity: O(N) over stored subscriptions. Persists atomically only when an entry was removed.
// @param endpoint Exact subscription endpoint URL to remove.
// @return True if removed, false if not found, plus any persistence error.
// @satisfies DES-127 REQ-093
func (s *WebPushStore) Unsubscribe(endpoint string) (bool, error) {
	ep := strings.TrimSpace(endpoint)
	if ep == "" {
		return false, fmt.Errorf("subscription endpoint must not be empty")
	}
	return s.unsubscribe(ep, nil)
}

// @brief Remove one endpoint only if it still matches the expected subscription, when provided.
// @satisfies REQ-093 REQ-094 REQ-159
func (s *WebPushStore) unsubscribe(endpoint string, expected *WebPushSubscription) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := -1
	for i := range s.subscriptions {
		if s.subscriptions[i].Endpoint == endpoint && (expected == nil || s.subscriptions[i] == *expected) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false, nil
	}

	prev := make([]WebPushSubscription, len(s.subscriptions))
	copy(prev, s.subscriptions)
	s.subscriptions = append(s.subscriptions[:idx], s.subscriptions[idx+1:]...)

	if err := s.persistLocked(); err != nil {
		s.subscriptions = prev
		return false, err
	}
	return true, nil
}

// RemoveEndpoints prunes multiple expired or gone endpoints in a single atomic persistence step.
// @brief Batch-remove expired Web Push subscriptions (e.g. HTTP 404/410 responses).
// @details Complexity: O(N*M) over stored and target endpoints. Persists atomically only if any entry was removed.
// @param endpoints Slice of expired endpoint URLs to prune.
// @return Number of removed subscriptions and any persistence error.
// @satisfies DES-127 REQ-094
func (s *WebPushStore) RemoveEndpoints(endpoints []string) (int, error) {
	if len(endpoints) == 0 {
		return 0, nil
	}
	drop := make(map[string]struct{}, len(endpoints))
	for _, ep := range endpoints {
		if trimmed := strings.TrimSpace(ep); trimmed != "" {
			drop[trimmed] = struct{}{}
		}
	}
	if len(drop) == 0 {
		return 0, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	prev := make([]WebPushSubscription, len(s.subscriptions))
	copy(prev, s.subscriptions)

	kept := make([]WebPushSubscription, 0, len(s.subscriptions))
	removed := 0
	for _, sub := range s.subscriptions {
		if _, ok := drop[sub.Endpoint]; ok {
			removed++
			continue
		}
		kept = append(kept, sub)
	}
	if removed == 0 {
		return 0, nil
	}
	s.subscriptions = kept
	if err := s.persistLocked(); err != nil {
		s.subscriptions = prev
		return 0, err
	}
	return removed, nil
}

// @brief Persist VAPID keys and subscriptions atomically via temp file + chmod 0600 + fsync + rename.
// @satisfies DES-127 REQ-090
func (s *WebPushStore) persistLocked() error {
	if s.statePath == "" {
		return nil
	}
	dir := filepath.Dir(s.statePath)
	if err := os.MkdirAll(dir, webPushDirPerm); err != nil {
		return fmt.Errorf("cannot create web push state directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, "webpush.json.*.tmp")
	if err != nil {
		return fmt.Errorf("cannot create temporary web push state file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if err := tmp.Chmod(webPushFilePerm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("cannot set permissions on web push state file: %w", err)
	}

	doc := webPushStateDocument{
		VAPIDPrivateKey: s.privateKeyB64,
		VAPIDPublicKey:  s.publicKeyB64,
		Subscriptions:   s.subscriptions,
	}
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("cannot encode web push state file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("cannot sync web push state file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("cannot close web push state file: %w", err)
	}
	if err := os.Rename(tmpName, s.statePath); err != nil {
		return fmt.Errorf("cannot replace web push state file: %w", err)
	}
	if d, openErr := os.Open(dir); openErr == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// BuildVAPIDAuthHeader constructs an RFC 8292 Authorization header signed with ES256.
// @brief Generate an RFC 8292 "vapid t=<jwt>, k=<pub>" Authorization header.
// @details Computes audience from endpoint scheme and host, sets 12h exp and sub claims, signs SHA-256 digest with P-256 ECDSA in 64-byte IEEE P1363 format.
// @param endpoint Destination push service URL.
// @param subject VAPID contact URI (mailto: or https:).
// @param privKey VAPID ECDSA P-256 private key.
// @param pubKeyB64 Raw base64url-encoded 65-byte uncompressed VAPID public key.
// @param now Current UTC timestamp used to compute exp.
// @return Formatted Authorization header value or an error.
// @satisfies CTN-018 DES-128 REQ-094
func BuildVAPIDAuthHeader(endpoint, subject string, privKey *ecdsa.PrivateKey, pubKeyB64 string, now time.Time) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("invalid push endpoint for VAPID audience")
	}
	aud := parsed.Scheme + "://" + parsed.Host
	sub := strings.TrimSpace(subject)
	if sub == "" {
		sub = DefaultWebPushSubject
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	headerJSON, err := json.Marshal(map[string]string{
		"typ": "JWT",
		"alg": "ES256",
	})
	if err != nil {
		return "", err
	}
	claimsJSON, err := json.Marshal(map[string]any{
		"aud": aud,
		"exp": now.UTC().Add(vapidTokenLifetime).Unix(),
		"sub": sub,
	})
	if err != nil {
		return "", err
	}

	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)
	digest := sha256.Sum256([]byte(signingInput))
	r, sVal, err := ecdsa.Sign(rand.Reader, privKey, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign VAPID JWT: %w", err)
	}
	var sig [64]byte
	r.FillBytes(sig[0:32])
	sVal.FillBytes(sig[32:64])

	jwtToken := signingInput + "." + base64.RawURLEncoding.EncodeToString(sig[:])
	return fmt.Sprintf("vapid t=%s, k=%s", jwtToken, pubKeyB64), nil
}

// EncryptWebPushPayload encrypts plaintext per RFC 8291 and RFC 8188 (aes128gcm content encoding).
// @brief Encrypt a Web Push payload into an RFC 8188 aes128gcm HTTP body using Go stdlib crypto.
// @details Performs ephemeral P-256 ECDH, HKDF-SHA-256 key derivation with auth secret and 16-byte salt, and AES-128-GCM encryption of a single final record (0x02 delimiter).
// @param p256dhB64 Base64url-encoded 65-byte uncompressed subscriber P-256 public key.
// @param authB64 Base64url-encoded 16-byte subscriber authentication secret.
// @param plaintext UTF-8 payload bytes to encrypt (<= 3993 bytes).
// @return RFC 8188 aes128gcm binary body (86-byte header + GCM ciphertext) or an error.
// @satisfies CTN-018 DES-128 REQ-094
func EncryptWebPushPayload(p256dhB64, authB64 string, plaintext []byte) ([]byte, error) {
	if len(plaintext) > maxWebPushPlaintextBytes {
		return nil, fmt.Errorf("web push payload exceeds maximum size (%d > %d bytes)", len(plaintext), maxWebPushPlaintextBytes)
	}

	uaPubBytes, err := decodeBase64URL(p256dhB64)
	if err != nil || len(uaPubBytes) != webPushPublicKeyLen {
		return nil, fmt.Errorf("invalid subscriber p256dh key")
	}
	uaPub, err := ecdh.P256().NewPublicKey(uaPubBytes)
	if err != nil {
		return nil, fmt.Errorf("parse subscriber p256dh key: %w", err)
	}

	authSecret, err := decodeBase64URL(authB64)
	if err != nil || len(authSecret) != webPushAuthSecretLen {
		return nil, fmt.Errorf("invalid subscriber auth secret")
	}

	asPriv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ephemeral P-256 key: %w", err)
	}
	asPubBytes := asPriv.PublicKey().Bytes()

	ecdhSecret, err := asPriv.ECDH(uaPub)
	if err != nil {
		return nil, fmt.Errorf("compute ECDH shared secret: %w", err)
	}

	salt := make([]byte, webPushSaltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("generate random salt: %w", err)
	}

	cek, nonce := deriveAES128GCMKeys(ecdhSecret, authSecret, salt, uaPubBytes, asPubBytes)

	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, fmt.Errorf("init AES-128 cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("init AES-GCM: %w", err)
	}

	record := make([]byte, len(plaintext)+1)
	copy(record, plaintext)
	record[len(plaintext)] = 0x02 // RFC 8188 final record delimiter

	ciphertext := gcm.Seal(nil, nonce, record, nil)

	out := make([]byte, webPushHeaderLength+len(ciphertext))
	copy(out[0:16], salt)
	binary.BigEndian.PutUint32(out[16:20], uint32(defaultWebPushRecordSize))
	out[20] = byte(len(asPubBytes))
	copy(out[21:86], asPubBytes)
	copy(out[86:], ciphertext)
	return out, nil
}

// @brief Derive the 16-byte AES-128 CEK and 12-byte GCM nonce per RFC 8291 Section 3.3-3.4.
// @satisfies CTN-018 DES-128
func deriveAES128GCMKeys(ecdhSecret, authSecret, salt, uaPubBytes, asPubBytes []byte) ([]byte, []byte) {
	prkKey := hkdfExtractSHA256(authSecret, ecdhSecret)
	keyInfo := make([]byte, 0, len(webPushKeyInfoPrefix)+len(uaPubBytes)+len(asPubBytes))
	keyInfo = append(keyInfo, webPushKeyInfoPrefix...)
	keyInfo = append(keyInfo, uaPubBytes...)
	keyInfo = append(keyInfo, asPubBytes...)
	ikm := hkdfExpandSHA256(prkKey, keyInfo, 32)

	prk := hkdfExtractSHA256(salt, ikm)
	cek := hkdfExpandSHA256(prk, []byte(webPushCEKInfo), 16)
	nonce := hkdfExpandSHA256(prk, []byte(webPushNonceInfo), 12)
	return cek, nonce
}

// @brief Compute RFC 5869 HKDF-Extract using HMAC-SHA-256.
// @satisfies CTN-018 DES-128
func hkdfExtractSHA256(salt, ikm []byte) []byte {
	if len(salt) == 0 {
		salt = make([]byte, sha256.Size)
	}
	mac := hmac.New(sha256.New, salt)
	_, _ = mac.Write(ikm)
	return mac.Sum(nil)
}

// @brief Compute RFC 5869 HKDF-Expand using HMAC-SHA-256.
// @satisfies CTN-018 DES-128
func hkdfExpandSHA256(prk, info []byte, length int) []byte {
	out := make([]byte, 0, length)
	var prev []byte
	for counter := byte(1); len(out) < length; counter++ {
		mac := hmac.New(sha256.New, prk)
		_, _ = mac.Write(prev)
		_, _ = mac.Write(info)
		_, _ = mac.Write([]byte{counter})
		prev = mac.Sum(nil)
		out = append(out, prev...)
	}
	return out[:length]
}

// @brief Decode base64url (with or without '=' padding) and standard base64 fallback.
func decodeBase64URL(raw string) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("empty base64url input")
	}
	trimmed = strings.TrimRight(trimmed, "=")
	if b, err := base64.RawURLEncoding.DecodeString(trimmed); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(trimmed)
}

// WebPushClient delivers RFC 8291/8292 encrypted Web Push requests using Go standard library HTTP/crypto.
// @brief Encapsulate RFC 8292 VAPID signing and RFC 8291 aes128gcm HTTP delivery.
// @details Supports injectable http.Client and clock for deterministic testing and redacts all secrets from errors.
// @satisfies PRJ-015 CTN-018 CTN-020 DES-122 DES-128 REQ-085 REQ-094
type WebPushClient struct {
	httpClient *http.Client
	now        func() time.Time
}

// NewWebPushClient constructs a WebPushClient with bounded timeout and optional test HTTP client.
// @brief Create a pure-stdlib WebPushClient.
// @details Defaults to a 10-second timeout http.Client when httpClient is nil.
// @param httpClient Optional HTTP client override for tests.
// @return Initialized WebPushClient pointer.
// @satisfies CTN-018 DES-128 REQ-094
func NewWebPushClient(httpClient *http.Client) *WebPushClient {
	client := httpClient
	if client == nil {
		client = &http.Client{Timeout: defaultWebPushTimeout}
	}
	return &WebPushClient{
		httpClient: client,
		now:        func() time.Time { return time.Now().UTC() },
	}
}

// @brief Preserve the provider status separately from its redacted response body.
// @satisfies REQ-094 REQ-159
type webPushHTTPError struct {
	status int
	detail string
}

// @brief Format the provider response for the existing alert delivery diagnostics.
// @satisfies REQ-094
func (e *webPushHTTPError) Error() string {
	if e.detail == "" {
		return fmt.Sprintf("web push HTTP %d", e.status)
	}
	return fmt.Sprintf("web push HTTP %d: %s", e.status, e.detail)
}

// WebPushTestFailure describes a failed delivery without exposing subscription data or credentials.
// @brief Expose only the provider status and recognized reason codes for test requests.
// @param err Delivery error returned by Send.
// @return A credential-free description suitable for a dashboard response.
// @satisfies CTN-020 REQ-159
func WebPushTestFailure(err error) string {
	var rejection *webPushHTTPError
	if !errors.As(err, &rejection) {
		return "Web Push delivery failed"
	}
	message := fmt.Sprintf("Web Push provider returned HTTP %d", rejection.status)
	var response struct {
		Reason string `json:"reason"`
	}
	if json.Unmarshal([]byte(rejection.detail), &response) == nil {
		switch response.Reason {
		case "BadJwtToken", "BadAuthorizationHeader", "BadVapidPublicKey", "VapidPkHashMismatch":
			return fmt.Sprintf("%s (%s)", message, response.Reason)
		}
	}
	return message
}

// Send encrypts payload and submits one VAPID-authenticated Web Push POST request to sub.Endpoint.
// @brief Deliver one encrypted Web Push notification to a single browser subscription.
// @details Returns ErrSubscriptionGone (wrapped) on HTTP 404 or 410; redacts VAPID private key and subscription secrets from all returned errors.
// @param ctx Context bounding the outbound HTTP request.
// @param store Backing WebPushStore providing the VAPID keypair.
// @param subject VAPID subject URI (mailto: or https:).
// @param sub Destination browser WebPushSubscription.
// @param payload Structured notification payload serialized as JSON before encryption.
// @return Nil on HTTP 2xx, wrapped ErrSubscriptionGone on 404/410, or a secret-redacted error.
// @satisfies PRJ-015 PRJ-019 PRJ-020 CTN-018 CTN-020 DES-128 DES-143 DES-148 DES-169 REQ-085 REQ-094 REQ-121 REQ-130
func (c *WebPushClient) Send(
	ctx context.Context,
	store *WebPushStore,
	subject string,
	sub WebPushSubscription,
	payload WebPushPayload,
) error {
	if store == nil {
		return fmt.Errorf("web push store is not initialized")
	}
	privKey, pubB64, privB64, err := store.keyPair()
	if err != nil {
		return err
	}
	secrets := append(store.Secrets(), privB64, sub.Keys.Auth, sub.Keys.P256DH)

	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("web push marshal payload failed: %s", RedactSecretList(err.Error(), secrets...))
	}
	body, err := EncryptWebPushPayload(sub.Keys.P256DH, sub.Keys.Auth, rawJSON)
	if err != nil {
		return fmt.Errorf("web push encrypt failed: %s", RedactSecretList(err.Error(), secrets...))
	}
	now := time.Now().UTC()
	if c.now != nil {
		now = c.now().UTC()
	}
	authHeader, err := BuildVAPIDAuthHeader(sub.Endpoint, subject, privKey, pubB64, now)
	if err != nil {
		return fmt.Errorf("web push VAPID signing failed: %s", RedactSecretList(err.Error(), secrets...))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("web push request build failed: %s", RedactSecretList(err.Error(), secrets...))
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("TTL", strconv.Itoa(defaultWebPushTTLSeconds))
	urgency := "high"
	switch payload.EventType {
	case EventResolved, EventStartup, EventReload, EventShutdown, EventUpdate:
		urgency = "normal"
	}
	req.Header.Set("Urgency", urgency)
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("User-Agent", "systemmonitor")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("web push request failed: %s", RedactSecretList(err.Error(), secrets...))
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return fmt.Errorf("%w: HTTP %d", ErrSubscriptionGone, resp.StatusCode)
	}
	return &webPushHTTPError{
		status: resp.StatusCode,
		detail: RedactSecretList(strings.TrimSpace(string(respBody)), secrets...),
	}
}
