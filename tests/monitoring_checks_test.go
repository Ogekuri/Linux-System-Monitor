package tests

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
)

// @satisfies TST-086 DES-150 REQ-134
func TestChecksConfigValidation(t *testing.T) {
	// Absent file returns empty spec without error.
	absent := filepath.Join(t.TempDir(), "does-not-exist.json")
	spec, err := monitoring.LoadChecksFile(absent)
	if err != nil {
		t.Fatalf("expected nil error for absent checks file, got: %v", err)
	}
	if len(spec.SystemdUnits) != 0 || len(spec.HTTPTLS) != 0 || len(spec.DNS) != 0 {
		t.Fatalf("expected empty ChecksSpec, got %+v", spec)
	}

	// Valid full checks file parses and normalizes defaults.
	validPath := filepath.Join(t.TempDir(), "checks.json")
	write(t, validPath, `{
		"systemd_units": [{"unit": "nginx.service"}],
		"http_tls": [{"name": "api", "url": "https://www.porcate.org:38443/v1/status", "resolve_addr": "127.0.0.1:38443", "expected_status": [400], "min_tls_expiry_days": 14}],
		"dns": [{"name": "vpn", "query": "envision1.porcate.org", "mode": "udp", "server": "192.168.20.1", "expected_ips": ["192.168.10.10"]}]
	}`)
	loaded, err := monitoring.LoadChecksFile(validPath)
	if err != nil {
		t.Fatalf("LoadChecksFile valid failed: %v", err)
	}
	equal(t, loaded.SystemdUnits[0].ExpectedState, "active")
	equal(t, loaded.HTTPTLS[0].Method, "GET")
	if loaded.HTTPTLS[0].TimeoutSec != 5 {
		t.Fatalf("expected HTTPTLS TimeoutSec=5, got %d", loaded.HTTPTLS[0].TimeoutSec)
	}
	equal(t, loaded.DNS[0].Server, "192.168.20.1:53")
	if loaded.DNS[0].TimeoutSec != 3 {
		t.Fatalf("expected DNS TimeoutSec=3, got %d", loaded.DNS[0].TimeoutSec)
	}

	// Invalid payloads rejected fail-closed.
	badInputs := []struct {
		name string
		json string
	}{
		{"empty", ""},
		{"array_root", "[]"},
		{"unknown_field", `{"bogus": true}`},
		{"trailing_token", `{}{}`},
		{"flag_unit", `{"systemd_units":[{"unit":"--all"}]}`},
		{"dup_unit", `{"systemd_units":[{"unit":"a.service"},{"unit":"a.service"}]}`},
		{"bad_scheme", `{"http_tls":[{"name":"x","url":"ftp://example.com"}]}`},
		{"userinfo_url", `{"http_tls":[{"name":"x","url":"http://user:pass@127.0.0.1:8080/"}]}`},
		{"bad_method", `{"http_tls":[{"name":"x","url":"http://127.0.0.1:8080/","method":"POST"}]}`},
		{"bad_resolve_port", `{"http_tls":[{"name":"x","url":"http://127.0.0.1:8080/","resolve_addr":"127.0.0.1:99999"}]}`},
		{"tls_days_on_http", `{"http_tls":[{"name":"x","url":"http://127.0.0.1:8080/","min_tls_expiry_days":10}]}`},
		{"bad_status", `{"http_tls":[{"name":"x","url":"http://127.0.0.1:8080/","expected_status":[999]}]}`},
		{"dns_missing_server", `{"dns":[{"name":"x","query":"example.com","mode":"udp"}]}`},
		{"dns_bad_mode", `{"dns":[{"name":"x","query":"example.com","mode":"doh"}]}`},
		{"dns_bad_ip", `{"dns":[{"name":"x","query":"example.com","expected_ips":["not-an-ip"]}]}`},
	}
	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := monitoring.ParseChecksJSON([]byte(tc.json)); err == nil {
				t.Fatalf("expected ParseChecksJSON error for %s", tc.name)
			}
		})
	}

	// Oversized file (> 1 MiB) rejected.
	bigPath := filepath.Join(t.TempDir(), "big.json")
	if err := os.WriteFile(bigPath, make([]byte, (1<<20)+16), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := monitoring.LoadChecksFile(bigPath); err == nil {
		t.Fatal("expected error for oversized checks file")
	}
}

type panicMultiModule struct{}

func (panicMultiModule) Name() string                  { return "panic_multi" }
func (panicMultiModule) Enabled(monitoring.Config) bool { return true }
func (panicMultiModule) Probe(context.Context) monitoring.Sample {
	return monitoring.Sample{Module: "panic_multi"}
}
func (panicMultiModule) ProbeAll(context.Context) []monitoring.Sample {
	panic("boom multi")
}

// @satisfies TST-087 PRJ-021 CTN-024 DES-149 DES-151 REQ-135 REQ-136
func TestMultiProbeModuleAndSystemdUnits(t *testing.T) {
	fixedNow := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

	runnerFn := func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
		if name != "systemctl" || len(args) != 2 || args[0] != "is-active" {
			t.Fatalf("unexpected command: %s %v", name, args)
		}
		switch args[1] {
		case "nginx.service":
			return []byte("active\n"), nil, 0, nil
		case "cloudflared.service":
			return []byte("inactive\n"), nil, 3, errors.New("exit status 3")
		case "timeout.service":
			return nil, nil, -1, context.DeadlineExceeded
		default:
			return nil, []byte("unit not found"), 4, errors.New("exit status 4")
		}
	}

	mod := monitoring.NewSystemdUnitsModule(monitoring.SystemdUnitsModuleOptions{
		Runner: runnerFn,
		Now:    func() time.Time { return fixedNow },
	})

	reg := monitoring.NewRegistry()
	reg.Register(mod)
	reg.Register(panicMultiModule{})

	outCh := make(chan monitoring.Sample, 16)
	cfg := monitoring.DefaultConfig()
	cfg.Checks = monitoring.ChecksSpec{
		SystemdUnits: []monitoring.SystemdUnitCheck{
			{Unit: "nginx.service", ExpectedState: "active"},
			{Unit: "cloudflared.service", ExpectedState: "active"},
			{Unit: "timeout.service", ExpectedState: "active"},
		},
	}

	runner := monitoring.NewRunner(monitoring.RunnerOptions{
		Registry: reg,
		Config:   cfg,
		Output:   outCh,
		Now:      func() time.Time { return fixedNow },
	})
	runner.RunOnce(context.Background())

	snap := runner.Snapshot()
	var unitMod *monitoring.ModuleStatus
	var panicMod *monitoring.ModuleStatus
	for i := range snap.Modules {
		switch snap.Modules[i].Name {
		case monitoring.SystemdUnitsModuleName:
			unitMod = &snap.Modules[i]
		case "panic_multi":
			panicMod = &snap.Modules[i]
		}
	}
	if unitMod == nil || unitMod.LastSample == nil {
		t.Fatal("missing systemd_units module snapshot")
	}
	if len(unitMod.Checks) != 3 {
		t.Fatalf("expected 3 checks, got %d", len(unitMod.Checks))
	}
	if unitMod.LastSample.Healthy || unitMod.LastSample.State != monitoring.StateDegraded {
		t.Fatalf("expected degraded aggregate LastSample, got %+v", unitMod.LastSample)
	}
	equal(t, unitMod.Checks[0].Key, "systemd_units:nginx.service")
	if !unitMod.Checks[0].Healthy || unitMod.Checks[0].State != monitoring.StateRunning {
		t.Fatalf("expected nginx.service healthy, got %+v", unitMod.Checks[0])
	}
	equal(t, unitMod.Checks[1].Key, "systemd_units:cloudflared.service")
	if unitMod.Checks[1].Healthy || unitMod.Checks[1].State != monitoring.StateDegraded {
		t.Fatalf("expected cloudflared.service degraded, got %+v", unitMod.Checks[1])
	}
	equal(t, unitMod.Checks[2].Key, "systemd_units:timeout.service")
	if unitMod.Checks[2].Healthy || unitMod.Checks[2].State != monitoring.StateUnknown || unitMod.Checks[2].Error == "" {
		t.Fatalf("expected timeout.service unknown error, got %+v", unitMod.Checks[2])
	}

	// Panic recovery on MultiProbeModule records error without crashing.
	if panicMod == nil || panicMod.LastSample == nil || !strings.Contains(panicMod.LastError, "boom multi") {
		t.Fatalf("expected panic recovery on panic_multi, got %+v", panicMod)
	}

	// Verify alerting channel received 3 systemd_units samples + 1 panic sample independently.
	gotKeys := map[string]bool{}
	for len(outCh) > 0 {
		s := <-outCh
		gotKeys[s.Key] = true
	}
	for _, want := range []string{
		"systemd_units:nginx.service",
		"systemd_units:cloudflared.service",
		"systemd_units:timeout.service",
		"panic_multi:panic",
	} {
		if !gotKeys[want] {
			t.Fatalf("missing forwarded sample key %q in alerting channel; got %v", want, gotKeys)
		}
	}

	// Live UpdateChecks to only healthy unit switches aggregate to running.
	cfg.Checks.SystemdUnits = []monitoring.SystemdUnitCheck{{Unit: "nginx.service", ExpectedState: "active"}}
	runner.UpdateConfig(cfg)
	runner.RunOnce(context.Background())
	for _, m := range runner.Snapshot().Modules {
		if m.Name == monitoring.SystemdUnitsModuleName {
			if m.LastSample == nil || !m.LastSample.Healthy || m.LastSample.State != monitoring.StateRunning {
				t.Fatalf("expected healthy aggregate after UpdateChecks, got %+v", m.LastSample)
			}
			if len(m.Checks) != 1 {
				t.Fatalf("expected 1 check after UpdateChecks, got %d", len(m.Checks))
			}
		}
	}
}

func makeTestCert(t *testing.T, dnsName string, notAfter time.Time) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(42),
		Subject:               pkix.Name{CommonName: dnsName},
		DNSNames:              []string{dnsName},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv, Leaf: leaf}, pool
}

// @satisfies TST-088 DES-152 REQ-137 REQ-138
func TestHTTPTLSModule(t *testing.T) {
	// Plain HTTP server with body matching and chunked response.
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok\n"))
		case "/chunked":
			w.Header().Set("Transfer-Encoding", "chunked")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer httpSrv.Close()

	// TLS server carrying SAN "www.porcate.test" valid for 10 days, simulating mTLS 400 rejection without client cert.
	cert, pool := makeTestCert(t, "www.porcate.test", time.Now().Add(10*24*time.Hour))
	var (
		seenSNI  string
		seenHost string
		sniMu    sync.Mutex
	)
	tlsSrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sniMu.Lock()
		seenHost = r.Host
		if r.TLS != nil {
			seenSNI = r.TLS.ServerName
		}
		sniMu.Unlock()
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("No required SSL certificate was sent"))
	}))
	tlsSrv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	tlsSrv.StartTLS()
	defer tlsSrv.Close()

	tlsAddr := strings.TrimPrefix(tlsSrv.URL, "https://")
	mod := monitoring.NewHTTPTLSModule(monitoring.HTTPTLSModuleOptions{
		RootCAs: pool,
		Checks: []monitoring.HTTPTLSCheck{
			{Name: "healthz", URL: httpSrv.URL + "/healthz", ExpectedStatus: []int{200}, BodyContains: "ok"},
			{Name: "body-miss", URL: httpSrv.URL + "/chunked", ExpectedStatus: []int{200}, BodyContains: "missing"},
			{Name: "mtls-ok", URL: "https://www.porcate.test/v1/status", ResolveAddr: tlsAddr, ExpectedStatus: []int{400}, MinTLSExpiryDays: 5},
			{Name: "tls-expiring", URL: "https://www.porcate.test/v1/status", ResolveAddr: tlsAddr, ExpectedStatus: []int{400}, MinTLSExpiryDays: 30},
			{Name: "down", URL: "http://127.0.0.1:1/healthz", TimeoutSec: 1},
		},
	})

	samples := mod.ProbeAll(context.Background())
	if len(samples) != 5 {
		t.Fatalf("expected 5 http_tls samples, got %d", len(samples))
	}

	// 1) healthz OK
	equal(t, samples[0].Key, "http_tls:healthz")
	if !samples[0].Healthy || samples[0].State != monitoring.StateRunning || samples[0].Metrics["status_code"] != 200 {
		t.Fatalf("expected healthz healthy, got %+v", samples[0])
	}
	// 2) body mismatch -> degraded
	if samples[1].Healthy || samples[1].State != monitoring.StateDegraded {
		t.Fatalf("expected body-miss degraded, got %+v", samples[1])
	}
	// 3) mTLS 400 + SNI override + TLS expiry OK
	if !samples[2].Healthy || samples[2].State != monitoring.StateRunning {
		t.Fatalf("expected mtls-ok healthy, got %+v", samples[2])
	}
	if samples[2].Metrics["status_code"] != 400 || samples[2].Metrics["tls_days_remaining"] < 8 {
		t.Fatalf("unexpected mtls-ok metrics: %+v", samples[2].Metrics)
	}
	sniMu.Lock()
	equal(t, seenSNI, "www.porcate.test")
	equal(t, seenHost, "www.porcate.test")
	sniMu.Unlock()

	// 4) TLS expiring (< 30d) -> degraded
	if samples[3].Healthy || samples[3].State != monitoring.StateDegraded || !strings.Contains(samples[3].Detail, "expires") {
		t.Fatalf("expected tls-expiring degraded, got %+v", samples[3])
	}
	// 5) unreachable -> offline
	if samples[4].Healthy || samples[4].State != monitoring.StateOffline || samples[4].Error == "" {
		t.Fatalf("expected down offline error, got %+v", samples[4])
	}
}

// buildMinimalDNSReply constructs a minimal RFC 1035 DNS A-record response matching the incoming query.
func buildMinimalDNSReply(req []byte, records map[string]net.IP) []byte {
	if len(req) < 12 {
		return nil
	}
	// Parse first question name.
	pos := 12
	var labels []string
	for pos < len(req) {
		l := int(req[pos])
		pos++
		if l == 0 {
			break
		}
		if pos+l > len(req) {
			return nil
		}
		labels = append(labels, strings.ToLower(string(req[pos:pos+l])))
		pos += l
	}
	if pos+4 > len(req) {
		return nil
	}
	qtype := binary.BigEndian.Uint16(req[pos : pos+2])
	qend := pos + 4
	qname := strings.Join(labels, ".")

	resp := make([]byte, 0, qend+32)
	resp = append(resp, req[0], req[1]) // ID
	ip, ok := records[qname]
	if ok && qtype == 1 && ip.To4() != nil {
		resp = append(resp, 0x81, 0x80) // QR=1, RD=1, RA=1, NOERROR
		resp = append(resp, 0, 1, 0, 1, 0, 0, 0, 0)
		resp = append(resp, req[12:qend]...)
		// Answer pointer to offset 12, TYPE=A, CLASS=IN, TTL=60, RDLENGTH=4
		resp = append(resp, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4)
		resp = append(resp, ip.To4()...)
		return resp
	}
	// Valid empty answer for AAAA or unknown name.
	rcode := byte(0x80) // NOERROR empty
	if !ok {
		rcode = 0x83 // NXDOMAIN
	}
	resp = append(resp, 0x81, rcode)
	resp = append(resp, 0, 1, 0, 0, 0, 0, 0, 0)
	resp = append(resp, req[12:qend]...)
	return resp
}

// @satisfies TST-089 DES-153 REQ-139
func TestDNSModule(t *testing.T) {
	records := map[string]net.IP{
		"envision1.porcate.org": net.ParseIP("192.168.10.10"),
		"google.com":            net.ParseIP("142.250.180.14"),
	}

	// Start in-process UDP DNS server on 127.0.0.1:0.
	udpConn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udpConn.Close()
	go func() {
		buf := make([]byte, 1024)
		for {
			n, addr, readErr := udpConn.ReadFrom(buf)
			if readErr != nil {
				return
			}
			if reply := buildMinimalDNSReply(buf[:n], records); len(reply) > 0 {
				_, _ = udpConn.WriteTo(reply, addr)
			}
		}
	}()

	// Start in-process TCP DNS server on 127.0.0.1:0.
	tcpLn, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcpLn.Close()
	go func() {
		for {
			conn, accErr := tcpLn.Accept()
			if accErr != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				lenBuf := make([]byte, 2)
				if _, rErr := io.ReadFull(c, lenBuf); rErr != nil {
					return
				}
				msgLen := binary.BigEndian.Uint16(lenBuf)
				req := make([]byte, msgLen)
				if _, rErr := io.ReadFull(c, req); rErr != nil {
					return
				}
				if reply := buildMinimalDNSReply(req, records); len(reply) > 0 {
					out := make([]byte, 2+len(reply))
					binary.BigEndian.PutUint16(out[:2], uint16(len(reply)))
					copy(out[2:], reply)
					_, _ = c.Write(out)
				}
			}(conn)
		}
	}()

	mod := monitoring.NewDNSModule(monitoring.DNSModuleOptions{
		SystemLookup: func(ctx context.Context, host string) ([]net.IPAddr, error) {
			if host == "empty.test" {
				return nil, nil
			}
			if ip, ok := records[host]; ok {
				return []net.IPAddr{{IP: ip}}, nil
			}
			return nil, fmt.Errorf("no such host %s", host)
		},
		Checks: []monitoring.DNSCheck{
			{Name: "crs-udp", Query: "envision1.porcate.org", Mode: "udp", Server: udpConn.LocalAddr().String(), ExpectedIPs: []string{"192.168.10.10"}},
			{Name: "crs-tcp", Query: "envision1.porcate.org", Mode: "tcp", Server: tcpLn.Addr().String(), ExpectedIPs: []string{"192.168.10.10"}},
			{Name: "udp-mismatch", Query: "envision1.porcate.org", Mode: "udp", Server: udpConn.LocalAddr().String(), ExpectedIPs: []string{"10.0.0.1"}},
			{Name: "sys-ok", Query: "google.com", Mode: "system"},
			{Name: "sys-empty", Query: "empty.test", Mode: "system"},
			{Name: "sys-err", Query: "missing.test", Mode: "system"},
		},
	})

	samples := mod.ProbeAll(context.Background())
	if len(samples) != 6 {
		t.Fatalf("expected 6 dns samples, got %d", len(samples))
	}

	if !samples[0].Healthy || samples[0].State != monitoring.StateRunning || samples[0].Key != "dns:crs-udp" {
		t.Fatalf("expected crs-udp healthy, got %+v", samples[0])
	}
	if !samples[1].Healthy || samples[1].State != monitoring.StateRunning || samples[1].Key != "dns:crs-tcp" {
		t.Fatalf("expected crs-tcp healthy, got %+v", samples[1])
	}
	if samples[2].Healthy || samples[2].State != monitoring.StateDegraded || !strings.Contains(samples[2].Detail, "missing expected") {
		t.Fatalf("expected udp-mismatch degraded, got %+v", samples[2])
	}
	if !samples[3].Healthy || samples[3].State != monitoring.StateRunning {
		t.Fatalf("expected sys-ok healthy, got %+v", samples[3])
	}
	if samples[4].Healthy || samples[4].State != monitoring.StateDegraded {
		t.Fatalf("expected sys-empty degraded, got %+v", samples[4])
	}
	if samples[5].Healthy || samples[5].State != monitoring.StateOffline || samples[5].Error == "" {
		t.Fatalf("expected sys-err offline, got %+v", samples[5])
	}
}
