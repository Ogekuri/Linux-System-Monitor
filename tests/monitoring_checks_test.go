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
	"encoding/pem"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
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

// @satisfies TST-091 TST-092 CTN-025 DES-156 DES-157 REQ-143 REQ-144 REQ-145
func TestSocketsAndNetworkModules(t *testing.T) {
	// Validation negative cases for sockets/network/sysctl/disk.
	for _, bad := range []string{
		`{"sockets":[{"name":"s","proto":"sctp","port":80}]}`,
		`{"sockets":[{"name":"s","proto":"tcp","port":0}]}`,
		`{"sockets":[{"name":"s","proto":"tcp","port":80,"forbidden":true,"loopback_only":true}]}`,
		`{"network":[{"name":"n","type":"bgp"}]}`,
		`{"network":[{"name":"n","type":"route","destination":"not-ip","expected_dev":"eth0"}]}`,
		`{"sysctl":[{"key":"net.ipv4.*.conf.*.rp_filter","expected":"2"}]}`,
		`{"sysctl":[{"key":"*.rp_filter","expected":"2"}]}`,
		`{"sysctl":[{"key":"net/ipv4/ip_forward","expected":"0"}]}`,
		`{"disk":[{"path":"/","max_used_percent":101}]}`,
	} {
		if _, err := monitoring.ParseChecksJSON([]byte(bad)); err == nil {
			t.Fatalf("expected ParseChecksJSON failure for %s", bad)
		}
	}

	// Synthetic /proc/net/{tcp,tcp6,udp,udp6,route}.
	procDir := t.TempDir()
	netDir := filepath.Join(procDir, "net")
	if err := os.MkdirAll(netDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// 0100007F:46A1 = 127.0.0.1:18081 (0x46A1 = 18081), state 0A = LISTEN
	// 00000000:962B = 0.0.0.0:38443 (0x962B = 38443), state 0A = LISTEN
	// 00000000:46A2 = 0.0.0.0:18082 (violates loopback_only)
	// 0100007F:46A2 = 127.0.0.1:18082
	write(t, filepath.Join(netDir, "tcp"), strings.Join([]string{
		"  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode",
		"   0: 0100007F:46A1 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1003 0 1001",
		"   1: 00000000:962B 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0 0 1002",
		"   2: 0100007F:46A2 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1005 0 1003",
		"   3: 00000000:46A2 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1005 0 1004",
	}, "\n")+"\n")
	// 4E0A1AAC:0202 = 172.26.10.78:514 (0x0202 = 514), state 07 = UDP bound
	// 00000000:01F4 = 0.0.0.0:500 (forbidden legacy IKE)
	write(t, filepath.Join(netDir, "udp"), strings.Join([]string{
		"  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode",
		"   0: 4E0A1AAC:0202 00000000:0000 07 00000000:00000000 00:00000000 00000000   104 0 2001",
		"   1: 00000000:01F4 00000000:0000 07 00000000:00000000 00:00000000 00000000     0 0 2002",
	}, "\n")+"\n")

	sockMod := monitoring.NewSocketsModule(monitoring.SocketsModuleOptions{
		ProcRoot: procDir,
		Checks: []monitoring.SocketCheck{
			{Name: "oci-backend", Proto: "tcp", Port: 18081, LoopbackOnly: true},
			{Name: "nginx-38443", Proto: "tcp", Port: 38443, BindAddr: "0.0.0.0"},
			{Name: "leaked-loopback", Proto: "tcp", Port: 18082, LoopbackOnly: true},
			{Name: "missing-port", Proto: "tcp", Port: 18084, LoopbackOnly: true},
			{Name: "rsyslog-udp", Proto: "udp", Port: 514, BindAddr: "172.26.10.78"},
			{Name: "forbid-ike", Proto: "udp", Port: 500, Forbidden: true},
			{Name: "forbid-l2tp", Proto: "udp", Port: 1701, Forbidden: true},
		},
	})
	sockSamples := sockMod.ProbeAll(context.Background())
	if len(sockSamples) != 7 {
		t.Fatalf("expected 7 socket samples, got %d", len(sockSamples))
	}
	if !sockSamples[0].Healthy || sockSamples[0].Key != "sockets:oci-backend" {
		t.Fatalf("expected oci-backend healthy, got %+v", sockSamples[0])
	}
	if !sockSamples[1].Healthy {
		t.Fatalf("expected nginx-38443 healthy, got %+v", sockSamples[1])
	}
	if sockSamples[2].Healthy || !strings.Contains(sockSamples[2].Detail, "loopback_only") {
		t.Fatalf("expected leaked-loopback to fail loopback_only, got %+v", sockSamples[2])
	}
	if sockSamples[3].Healthy || !strings.Contains(sockSamples[3].Detail, "not listening") {
		t.Fatalf("expected missing-port to fail, got %+v", sockSamples[3])
	}
	if !sockSamples[4].Healthy {
		t.Fatalf("expected rsyslog-udp healthy, got %+v", sockSamples[4])
	}
	if sockSamples[5].Healthy || !strings.Contains(sockSamples[5].Detail, "forbidden") {
		t.Fatalf("expected forbid-ike to fail, got %+v", sockSamples[5])
	}
	if !sockSamples[6].Healthy {
		t.Fatalf("expected forbid-l2tp healthy (absent), got %+v", sockSamples[6])
	}

	// Synthetic /proc/net/route:
	// default 0.0.0.0/0 via enp0s6 metric 100
	// 169.254.0.0/16 (0000FEA9 mask 0000FFFF) via enp0s6 metric 0
	// 10.0.0.0/8 (0000000A mask 000000FF) via wg0 metric 10
	write(t, filepath.Join(netDir, "route"), strings.Join([]string{
		"Iface\tDestination\tGateway\tFlags\tRefCnt\tUse\tMetric\tMask\tMTU\tWindow\tIRTT",
		"enp0s6\t00000000\t010A1AAC\t0003\t0\t0\t100\t00000000\t0\t0\t0",
		"enp0s6\t0000FEA9\t00000000\t0001\t0\t0\t0\t0000FFFF\t0\t0\t0",
		"wg0\t0000000A\t00000000\t0001\t0\t0\t10\t000000FF\t0\t0\t0",
	}, "\n")+"\n")

	netMod := monitoring.NewNetworkModule(monitoring.NetworkModuleOptions{
		ProcRoot: procDir,
		InterfaceProvider: func() ([]monitoring.InterfaceInfo, error) {
			return []monitoring.InterfaceInfo{
				{Name: "enp0s6", Up: true, Addrs: []string{"172.26.10.78"}},
				{Name: "eth1", Up: false, Addrs: nil},
			}, nil
		},
		Checks: []monitoring.NetworkCheck{
			{Name: "nic-ok", Type: "interface", Interface: "enp0s6", ExpectedIP: "172.26.10.78"},
			{Name: "nic-down", Type: "interface", Interface: "eth1"},
			{Name: "nic-wrong-ip", Type: "interface", Interface: "enp0s6", ExpectedIP: "10.0.0.1"},
			{Name: "route-crs", Type: "route", Destination: "192.168.20.1", ExpectedDev: "enp0s6"},
			{Name: "route-oci-dns", Type: "route", Destination: "169.254.169.254", ExpectedDev: "enp0s6"},
			{Name: "route-lpm-mismatch", Type: "route", Destination: "10.1.2.3", ExpectedDev: "enp0s6"},
		},
	})
	netSamples := netMod.ProbeAll(context.Background())
	if len(netSamples) != 6 {
		t.Fatalf("expected 6 network samples, got %d", len(netSamples))
	}
	if !netSamples[0].Healthy || netSamples[0].Key != "network:nic-ok" {
		t.Fatalf("expected nic-ok healthy, got %+v", netSamples[0])
	}
	if netSamples[1].Healthy || netSamples[2].Healthy {
		t.Fatalf("expected nic-down and nic-wrong-ip unhealthy, got %+v %+v", netSamples[1], netSamples[2])
	}
	if !netSamples[3].Healthy || !netSamples[4].Healthy {
		t.Fatalf("expected route-crs and route-oci-dns healthy, got %+v %+v", netSamples[3], netSamples[4])
	}
	if netSamples[5].Healthy || !strings.Contains(netSamples[5].Detail, "via wg0") {
		t.Fatalf("expected route-lpm-mismatch via wg0, got %+v", netSamples[5])
	}
}

// @satisfies TST-093 DES-158 DES-159 REQ-146 REQ-147
func TestSysctlAndDiskModules(t *testing.T) {
	procDir := t.TempDir()
	write(t, filepath.Join(procDir, "sys", "net", "ipv4", "ip_forward"), "0\n")
	write(t, filepath.Join(procDir, "sys", "net", "ipv4", "conf", "all", "rp_filter"), "2\n")
	write(t, filepath.Join(procDir, "sys", "net", "ipv4", "conf", "enp0s6", "rp_filter"), "2\n")
	write(t, filepath.Join(procDir, "sys", "net", "ipv4", "conf", "all", "accept_redirects"), "0\n")
	write(t, filepath.Join(procDir, "sys", "net", "ipv4", "conf", "enp0s6", "accept_redirects"), "1\n")

	sysMod := monitoring.NewSysctlModule(monitoring.SysctlModuleOptions{
		ProcRoot: procDir,
		Checks: []monitoring.SysctlCheck{
			{Name: "ip_forward", Key: "net.ipv4.ip_forward", Expected: "0"},
			{Name: "rp_filter", Key: "net.ipv4.conf.*.rp_filter", Expected: "2"},
			{Name: "redirects", Key: "net.ipv4.conf.*.accept_redirects", Expected: "0"},
			{Name: "missing", Key: "net.ipv4.nonexistent_knob", Expected: "0"},
		},
	})
	sysSamples := sysMod.ProbeAll(context.Background())
	if len(sysSamples) != 4 {
		t.Fatalf("expected 4 sysctl samples, got %d", len(sysSamples))
	}
	if !sysSamples[0].Healthy || sysSamples[0].Key != "sysctl:ip_forward" {
		t.Fatalf("expected ip_forward healthy, got %+v", sysSamples[0])
	}
	if !sysSamples[1].Healthy || sysSamples[1].Metrics["checked_entries"] != 2 {
		t.Fatalf("expected rp_filter wildcard healthy (2 checked), got %+v", sysSamples[1])
	}
	if sysSamples[2].Healthy || !strings.Contains(sysSamples[2].Detail, "enp0s6=1") {
		t.Fatalf("expected redirects wildcard mismatch on enp0s6=1, got %+v", sysSamples[2])
	}
	if sysSamples[3].Healthy || sysSamples[3].Error == "" {
		t.Fatalf("expected missing sysctl error, got %+v", sysSamples[3])
	}

	diskMod := monitoring.NewDiskModule(monitoring.DiskModuleOptions{
		Stat: func(path string) (monitoring.DiskUsage, error) {
			switch path {
			case "/":
				return monitoring.DiskUsage{TotalBytes: 1000, FreeBytes: 600}, nil // 40% used
			case "/boot":
				return monitoring.DiskUsage{TotalBytes: 1000, FreeBytes: 100}, nil // 90% used
			case "/var":
				return monitoring.DiskUsage{TotalBytes: 1000, FreeBytes: 400}, nil // 60% used, < min_free 500
			default:
				return monitoring.DiskUsage{}, errors.New("mount missing")
			}
		},
		Checks: []monitoring.DiskCheck{
			{Name: "root", Path: "/", MaxUsedPercent: 85},
			{Name: "boot", Path: "/boot", MaxUsedPercent: 85},
			{Name: "var", Path: "/var", MaxUsedPercent: 85, MinFreeBytes: 500},
			{Name: "missing", Path: "/missing", MaxUsedPercent: 85},
		},
	})
	diskSamples := diskMod.ProbeAll(context.Background())
	if len(diskSamples) != 4 {
		t.Fatalf("expected 4 disk samples, got %d", len(diskSamples))
	}
	if !diskSamples[0].Healthy || diskSamples[0].Metrics["used_percent"] != 40 || diskSamples[0].Metrics["free_bytes"] != 600 {
		t.Fatalf("expected root disk healthy 40%%, got %+v", diskSamples[0])
	}
	if diskSamples[1].Healthy || !strings.Contains(diskSamples[1].Detail, "90.00%") {
		t.Fatalf("expected /boot breach >85%%, got %+v", diskSamples[1])
	}
	if diskSamples[2].Healthy || !strings.Contains(diskSamples[2].Detail, "free 400 B") {
		t.Fatalf("expected /var min_free_bytes breach, got %+v", diskSamples[2])
	}
	if diskSamples[3].Healthy || diskSamples[3].Error == "" {
		t.Fatalf("expected /missing statfs error, got %+v", diskSamples[3])
	}
}

// @satisfies TST-096 CTN-026 DES-161 DES-162 REQ-150 REQ-151
func TestNTPAndFilesModules(t *testing.T) {
	fixedNow := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

	// Unconfigured NTP module emits no checks.
	emptyNTP := monitoring.NewNTPModule(monitoring.NTPModuleOptions{
		Now: func() time.Time { return fixedNow },
	})
	if len(emptyNTP.ProbeAll(context.Background())) != 0 {
		t.Fatal("expected 0 samples when ntp check is nil")
	}

	// Synced within offset bound -> healthy.
	ntpState := monitoring.NTPClockStatus{Synced: true, OffsetMs: -1.25, MaxErrorMs: 12.5}
	var ntpErr error
	ntpMod := monitoring.NewNTPModule(monitoring.NTPModuleOptions{
		Status: func() (monitoring.NTPClockStatus, error) { return ntpState, ntpErr },
		Check:  &monitoring.NTPCheck{MaxOffsetMs: 100},
		Now:    func() time.Time { return fixedNow },
	})
	s := ntpMod.ProbeAll(context.Background())
	if len(s) != 1 || !s[0].Healthy || s[0].Key != "ntp:kernel" || s[0].Metrics["synced"] != 1 {
		t.Fatalf("expected healthy synced ntp sample, got %+v", s)
	}

	// Offset exceeds threshold -> degraded.
	ntpState = monitoring.NTPClockStatus{Synced: true, OffsetMs: 250.5, MaxErrorMs: 10}
	s = ntpMod.ProbeAll(context.Background())
	if len(s) != 1 || s[0].Healthy || s[0].State != monitoring.StateDegraded || !strings.Contains(s[0].Detail, "exceeds") {
		t.Fatalf("expected degraded offset breach, got %+v", s)
	}

	// Unsynced -> degraded with synced=0.
	ntpState = monitoring.NTPClockStatus{Synced: false, OffsetMs: 0, MaxErrorMs: 500}
	s = ntpMod.ProbeAll(context.Background())
	if len(s) != 1 || s[0].Healthy || s[0].Metrics["synced"] != 0 {
		t.Fatalf("expected unsynced ntp degraded, got %+v", s)
	}

	// Syscall error -> unknown with error.
	ntpErr = errors.New("adjtimex denied")
	s = ntpMod.ProbeAll(context.Background())
	if len(s) != 1 || s[0].Healthy || s[0].Error == "" {
		t.Fatalf("expected adjtimex error sample, got %+v", s)
	}

	// Files module: must_exist, must_not_exist, mtime freshness, json_status with timestamp & assertions.
	dir := t.TempDir()
	freshFile := filepath.Join(dir, "fresh.log")
	staleFile := filepath.Join(dir, "stale.log")
	presentFlag := filepath.Join(dir, "reboot-required")
	absentFlag := filepath.Join(dir, "no-reboot")
	goodJSON := filepath.Join(dir, "backup-ok.json")
	badJSON := filepath.Join(dir, "backup-fail.json")

	write(t, freshFile, "log line\n")
	_ = os.Chtimes(freshFile, fixedNow.Add(-10*time.Second), fixedNow.Add(-10*time.Second))
	write(t, staleFile, "old log\n")
	_ = os.Chtimes(staleFile, fixedNow.Add(-2*time.Hour), fixedNow.Add(-2*time.Hour))
	write(t, presentFlag, "*** System restart required ***\n")
	write(t, goodJSON, `{"ok": true, "failures": 0, "tunnels_up": 2, "updated_at": "2026-12-19T11:55:00Z", "meta": {"state": "AVAILABLE"}}`)
	write(t, badJSON, `{"ok": false, "failures": 1, "tunnels_up": 1, "updated_at": "2026-12-18T00:00:00Z"}`)

	minTunnels := 2.0
	maxFailures := 0.0
	filesMod := monitoring.NewFilesModule(monitoring.FilesModuleOptions{
		Now: func() time.Time { return fixedNow },
		Checks: []monitoring.FileCheck{
			{Name: "fresh-log", Path: freshFile, Mode: "must_exist", MaxAgeSec: 60},
			{Name: "stale-log", Path: staleFile, Mode: "must_exist", MaxAgeSec: 60},
			{Name: "reboot-absent", Path: absentFlag, Mode: "must_not_exist"},
			{Name: "reboot-present", Path: presentFlag, Mode: "must_not_exist", SkipAlerting: true},
			{
				Name:           "backup-ok",
				Path:           goodJSON,
				Mode:           "json_status",
				MaxAgeSec:      3600,
				TimestampField: "updated_at",
				JSONAssertions: []monitoring.JSONFieldAssertion{
					{Field: "ok", Equals: true},
					{Field: "failures", Max: &maxFailures},
					{Field: "tunnels_up", Min: &minTunnels},
					{Field: "meta.state", Equals: "AVAILABLE"},
				},
			},
			{
				Name:           "backup-fail",
				Path:           badJSON,
				Mode:           "json_status",
				MaxAgeSec:      3600,
				TimestampField: "updated_at",
				JSONAssertions: []monitoring.JSONFieldAssertion{
					{Field: "ok", Equals: true},
					{Field: "tunnels_up", Min: &minTunnels},
				},
			},
		},
	})

	fs := filesMod.ProbeAll(context.Background())
	if len(fs) != 6 {
		t.Fatalf("expected 6 file samples, got %d", len(fs))
	}
	if !fs[0].Healthy || fs[0].Key != "files:fresh-log" {
		t.Fatalf("expected fresh-log healthy, got %+v", fs[0])
	}
	if fs[1].Healthy || !strings.Contains(fs[1].Detail, "stale") {
		t.Fatalf("expected stale-log degraded, got %+v", fs[1])
	}
	if !fs[2].Healthy {
		t.Fatalf("expected reboot-absent healthy, got %+v", fs[2])
	}
	if fs[3].Healthy || !fs[3].SkipAlerting {
		t.Fatalf("expected reboot-present unhealthy with SkipAlerting=true, got %+v", fs[3])
	}
	if !fs[4].Healthy {
		t.Fatalf("expected backup-ok healthy, got %+v", fs[4])
	}
	if fs[5].Healthy || !strings.Contains(fs[5].Detail, "stale") || !strings.Contains(fs[5].Detail, "ok=false") {
		t.Fatalf("expected backup-fail degraded on age and ok=false, got %+v", fs[5])
	}
}

type testCertBundle struct {
	caCert   *x509.Certificate
	caKey    *ecdsa.PrivateKey
	caPool   *x509.CertPool
	leafCert *x509.Certificate
	tlsCert  tls.Certificate
	certPEM  []byte
	keyPEM   []byte
}

func makeTestCA(t *testing.T, now time.Time) (*x509.Certificate, *ecdsa.PrivateKey, *x509.CertPool) {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Test Monitoring CA", Organization: []string{"SysMonTest"}},
		NotBefore:             now.Add(-365 * 24 * time.Hour),
		NotAfter:              now.Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(caCert)
	return caCert, caKey, pool
}

func makeTestSignedLeaf(
	t *testing.T,
	caCert *x509.Certificate,
	caKey *ecdsa.PrivateKey,
	caPool *x509.CertPool,
	serial int64,
	cn string,
	dnsNames []string,
	ips []net.IP,
	notBefore, notAfter time.Time,
) testCertBundle {
	t.Helper()
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: cn},
		DNSNames:     dnsNames,
		IPAddresses:  ips,
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	signerCert := caCert
	signerKey := caKey
	if signerCert == nil || signerKey == nil {
		signerCert = tmpl
		signerKey = leafKey
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, tmpl, signerCert, &leafKey.PublicKey, signerKey)
	if err != nil {
		t.Fatal(err)
	}
	leafCert, err := x509.ParseCertificate(leafDER)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	keyDER, err := x509.MarshalECPrivateKey(leafKey)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	tlsCert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	return testCertBundle{
		caCert:   caCert,
		caKey:    caKey,
		caPool:   caPool,
		leafCert: leafCert,
		tlsCert:  tlsCert,
		certPEM:  certPEM,
		keyPEM:   keyPEM,
	}
}

func startLocalTLSServer(t *testing.T, cert tls.Certificate) (string, func()) {
	t.Helper()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{cert},
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, aErr := ln.Accept()
			if aErr != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				if tc, ok := c.(*tls.Conn); ok {
					_ = tc.Handshake()
				}
			}(conn)
		}
	}()
	return ln.Addr().String(), func() {
		_ = ln.Close()
		<-done
	}
}

// @satisfies TST-098 CTN-027 DES-166 REQ-153
func TestCertificatesChecksValidationAndIsolation(t *testing.T) {
	// Verify CTN-027: src/monitoring/certificates.go uses Go stdlib only and never imports net/http or src/alerting.
	fset := token.NewFileSet()
	fileAST, err := parser.ParseFile(fset, "../src/monitoring/certificates.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse certificates.go imports: %v", err)
	}
	for _, imp := range fileAST.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if path == "net/http" || strings.Contains(path, "src/alerting") || strings.Contains(path, ".") {
			t.Fatalf("CTN-027 violation: forbidden import %q in src/monitoring/certificates.go", path)
		}
	}

	// Verify defaults and normalization in ParseChecksJSON.
	spec, err := monitoring.ParseChecksJSON([]byte(`{
		"certificates": [
			{"name": "edge", "source": "tls", "target": "127.0.0.1:443"},
			{"name": "local", "source": "pem_file", "path": "/etc/ssl/cert.pem"}
		]
	}`))
	if err != nil {
		t.Fatalf("ParseChecksJSON valid certificates failed: %v", err)
	}
	if len(spec.Certificates) != 2 || spec.Certificates[0].TimeoutSec != 5 || spec.Certificates[0].WarnDays != 0 {
		t.Fatalf("unexpected normalized certificates spec: %+v", spec.Certificates)
	}
	if spec.Certificates[1].Source != "pem_file" || spec.Certificates[1].Path != "/etc/ssl/cert.pem" {
		t.Fatalf("unexpected pem_file entry: %+v", spec.Certificates[1])
	}
}

// @satisfies TST-099 PRJ-024 CTN-027 DES-164 DES-165 REQ-154 REQ-155
func TestCertificatesModuleTLSAndPEMFileProbes(t *testing.T) {
	fixedNow := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	caCert, caKey, caPool := makeTestCA(t, fixedNow)

	validBundle := makeTestSignedLeaf(t, caCert, caKey, caPool, 0x101, "valid.test", []string{"valid.test"}, []net.IP{net.ParseIP("127.0.0.1")}, fixedNow.Add(-24*time.Hour), fixedNow.Add(30*24*time.Hour))
	expiringBundle := makeTestSignedLeaf(t, caCert, caKey, caPool, 0x102, "expiring.test", []string{"expiring.test"}, []net.IP{net.ParseIP("127.0.0.1")}, fixedNow.Add(-24*time.Hour), fixedNow.Add(3*24*time.Hour))
	expiredBundle := makeTestSignedLeaf(t, caCert, caKey, caPool, 0x103, "expired.test", []string{"expired.test"}, []net.IP{net.ParseIP("127.0.0.1")}, fixedNow.Add(-30*24*time.Hour), fixedNow.Add(-48*time.Hour))
	futureBundle := makeTestSignedLeaf(t, caCert, caKey, caPool, 0x104, "future.test", []string{"future.test"}, []net.IP{net.ParseIP("127.0.0.1")}, fixedNow.Add(48*time.Hour), fixedNow.Add(30*24*time.Hour))
	untrustedBundle := makeTestSignedLeaf(t, nil, nil, nil, 0x105, "selfsigned.test", []string{"selfsigned.test"}, []net.IP{net.ParseIP("127.0.0.1")}, fixedNow.Add(-24*time.Hour), fixedNow.Add(30*24*time.Hour))

	validAddr, stopValid := startLocalTLSServer(t, validBundle.tlsCert)
	defer stopValid()
	expiringAddr, stopExpiring := startLocalTLSServer(t, expiringBundle.tlsCert)
	defer stopExpiring()
	expiredAddr, stopExpired := startLocalTLSServer(t, expiredBundle.tlsCert)
	defer stopExpired()
	futureAddr, stopFuture := startLocalTLSServer(t, futureBundle.tlsCert)
	defer stopFuture()
	untrustedAddr, stopUntrusted := startLocalTLSServer(t, untrustedBundle.tlsCert)
	defer stopUntrusted()

	dir := t.TempDir()
	// Include a dummy PRIVATE KEY block before the CERTIFICATE block to verify private keys are ignored and never exposed.
	validPEMPath := filepath.Join(dir, "valid.pem")
	write(t, validPEMPath, string(validBundle.keyPEM)+string(validBundle.certPEM))
	expiringPEMPath := filepath.Join(dir, "expiring.pem")
	write(t, expiringPEMPath, string(expiringBundle.certPEM))
	expiredPEMPath := filepath.Join(dir, "expired.pem")
	write(t, expiredPEMPath, string(expiredBundle.certPEM))
	futurePEMPath := filepath.Join(dir, "future.pem")
	write(t, futurePEMPath, string(futureBundle.certPEM))
	missingPEMPath := filepath.Join(dir, "missing.pem")
	invalidPEMPath := filepath.Join(dir, "invalid.pem")
	write(t, invalidPEMPath, "-----BEGIN NOT A CERT-----\nYWJj\n-----END NOT A CERT-----\n")
	oversizedPEMPath := filepath.Join(dir, "oversized.pem")
	write(t, oversizedPEMPath, strings.Repeat("A", (256<<10)+10))

	mod := monitoring.NewCertificatesModule(monitoring.CertificatesModuleOptions{
		RootCAs:  caPool,
		WarnDays: 7,
		Now:      func() time.Time { return fixedNow },
		Checks: []monitoring.CertificateCheck{
			{Name: "tls-valid", Source: "tls", Target: validAddr, ServerName: "valid.test", TimeoutSec: 5},
			{Name: "tls-expiring", Source: "tls", Target: expiringAddr, ServerName: "expiring.test", TimeoutSec: 5},
			{Name: "tls-expired", Source: "tls", Target: expiredAddr, ServerName: "expired.test", TimeoutSec: 5},
			{Name: "tls-future", Source: "tls", Target: futureAddr, ServerName: "future.test", TimeoutSec: 5},
			{Name: "tls-untrusted", Source: "tls", Target: untrustedAddr, ServerName: "selfsigned.test", TimeoutSec: 5},
			{Name: "tls-insecure-ok", Source: "tls", Target: untrustedAddr, ServerName: "selfsigned.test", TimeoutSec: 5, InsecureSkipVerify: true},
			{Name: "pem-valid", Source: "pem_file", Path: validPEMPath},
			{Name: "pem-expiring", Source: "pem_file", Path: expiringPEMPath},
			{Name: "pem-expiring-custom-warn", Source: "pem_file", Path: validPEMPath, WarnDays: 40},
			{Name: "pem-expired", Source: "pem_file", Path: expiredPEMPath},
			{Name: "pem-future", Source: "pem_file", Path: futurePEMPath},
			{Name: "pem-missing", Source: "pem_file", Path: missingPEMPath},
			{Name: "pem-invalid", Source: "pem_file", Path: invalidPEMPath},
			{Name: "pem-oversized", Source: "pem_file", Path: oversizedPEMPath},
		},
	})

	samples := mod.ProbeAll(context.Background())
	if len(samples) != 14 {
		t.Fatalf("expected 14 certificate samples, got %d", len(samples))
	}
	byKey := make(map[string]monitoring.Sample, len(samples))
	for _, s := range samples {
		byKey[s.Key] = s
	}

	// tls-valid
	s := byKey["certificates:tls-valid"]
	if !s.Healthy || s.State != monitoring.StateRunning || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusValid {
		t.Fatalf("expected tls-valid healthy valid, got %+v", s)
	}
	if s.Certificate.Serial != "101" || s.Certificate.DaysRemaining != 30 || s.Metrics["expiring"] != 0 || s.Metrics["expired"] != 0 || s.Metrics["warn_days"] != 7 {
		t.Fatalf("unexpected tls-valid metadata/metrics: cert=%+v metrics=%+v", s.Certificate, s.Metrics)
	}

	// tls-expiring
	s = byKey["certificates:tls-expiring"]
	if s.Healthy || s.State != monitoring.CertStatusExpiring || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusExpiring || s.Metrics["expiring"] != 1 || s.Metrics["expired"] != 0 {
		t.Fatalf("expected tls-expiring classified expiring, got %+v", s)
	}

	// tls-expired: leaf X.509 extracted even when expired!
	s = byKey["certificates:tls-expired"]
	if s.Healthy || s.State != monitoring.CertStatusExpired || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusExpired || s.Metrics["expired"] != 1 || s.Certificate.DaysRemaining != -2 || s.Certificate.Serial != "103" {
		t.Fatalf("expected tls-expired extracted and classified expired, got %+v", s)
	}

	// tls-future (now < NotBefore -> error)
	s = byKey["certificates:tls-future"]
	if s.Healthy || s.State != monitoring.CertStatusError || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusError || s.Error == "" {
		t.Fatalf("expected tls-future error, got %+v", s)
	}

	// tls-untrusted -> verification error
	s = byKey["certificates:tls-untrusted"]
	if s.Healthy || s.State != monitoring.CertStatusError || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusError || !strings.Contains(s.Error, "verification failed") {
		t.Fatalf("expected tls-untrusted verification error, got %+v", s)
	}

	// tls-insecure-ok -> valid when insecure_skip_verify is true
	s = byKey["certificates:tls-insecure-ok"]
	if !s.Healthy || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusValid {
		t.Fatalf("expected tls-insecure-ok valid, got %+v", s)
	}

	// pem-valid: valid and zero private-key leakage
	s = byKey["certificates:pem-valid"]
	if !s.Healthy || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusValid || strings.Contains(s.Detail, "PRIVATE KEY") {
		t.Fatalf("expected pem-valid healthy without private key exposure, got %+v", s)
	}

	// pem-expiring & pem-expiring-custom-warn
	s = byKey["certificates:pem-expiring"]
	if s.Healthy || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusExpiring || s.Metrics["expiring"] != 1 {
		t.Fatalf("expected pem-expiring expiring, got %+v", s)
	}
	s = byKey["certificates:pem-expiring-custom-warn"]
	if s.Healthy || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusExpiring || s.Certificate.WarnDays != 40 {
		t.Fatalf("expected pem-expiring-custom-warn expiring with warn_days=40, got %+v", s)
	}

	// pem-expired
	s = byKey["certificates:pem-expired"]
	if s.Healthy || s.Certificate == nil || s.Certificate.Status != monitoring.CertStatusExpired || s.Metrics["expired"] != 1 {
		t.Fatalf("expected pem-expired expired, got %+v", s)
	}

	// pem error cases (future, missing, invalid, oversized)
	for _, k := range []string{"certificates:pem-future", "certificates:pem-missing", "certificates:pem-invalid", "certificates:pem-oversized"} {
		es := byKey[k]
		if es.Healthy || es.State != monitoring.CertStatusError || es.Certificate == nil || es.Certificate.Status != monitoring.CertStatusError || es.Error == "" {
			t.Fatalf("expected %s to report error status, got %+v", k, es)
		}
	}

	// Verify Runner propagates CertificatesWarnDays via NewRunner/UpdateConfig and cloneSample isolates CertificateInfo.
	reg := monitoring.NewRegistry()
	runnerMod := monitoring.NewCertificatesModule(monitoring.CertificatesModuleOptions{
		Now: func() time.Time { return fixedNow },
	})
	reg.Register(runnerMod)
	cfg := monitoring.DefaultConfig()
	cfg.CertificatesEnabled = true
	cfg.CertificatesWarnDays = 5
	cfg.Checks = monitoring.ChecksSpec{
		Certificates: []monitoring.CertificateCheck{
			{Name: "pem-valid", Source: "pem_file", Path: validPEMPath},
		},
	}
	runner := monitoring.NewRunner(monitoring.RunnerOptions{
		Registry: reg,
		Config:   cfg,
		Now:      func() time.Time { return fixedNow },
	})
	runner.RunOnce(context.Background())
	snap := runner.Snapshot()
	if len(snap.Modules) != 1 || len(snap.Modules[0].Checks) != 1 || snap.Modules[0].Checks[0].Certificate == nil {
		t.Fatalf("expected runner certificates snapshot, got %+v", snap)
	}
	if snap.Modules[0].Checks[0].Certificate.Status != monitoring.CertStatusValid || snap.Modules[0].Checks[0].Certificate.WarnDays != 5 {
		t.Fatalf("expected valid with warn_days=5, got %+v", snap.Modules[0].Checks[0].Certificate)
	}
	// Mutating returned CertificateInfo must not affect stored snapshot (DES-165 cloneSample).
	snap.Modules[0].Checks[0].Certificate.Status = "mutated"
	snap2 := runner.Snapshot()
	if snap2.Modules[0].Checks[0].Certificate.Status != monitoring.CertStatusValid {
		t.Fatalf("expected isolated cloned CertificateInfo, got %+v", snap2.Modules[0].Checks[0].Certificate)
	}

	// UpdateConfig raises CertificatesWarnDays to 45 -> same 30d cert becomes expiring live.
	cfg.CertificatesWarnDays = 45
	runner.UpdateConfig(cfg)
	runner.RunOnce(context.Background())
	snap3 := runner.Snapshot()
	if snap3.Modules[0].Checks[0].Certificate.Status != monitoring.CertStatusExpiring || snap3.Modules[0].Checks[0].Certificate.WarnDays != 45 {
		t.Fatalf("expected live UpdateConfig warn_days=45 to classify as expiring, got %+v", snap3.Modules[0].Checks[0].Certificate)
	}

	// Verify injected DialContext error handling.
	dialErrMod := monitoring.NewCertificatesModule(monitoring.CertificatesModuleOptions{
		Now: func() time.Time { return fixedNow },
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			return nil, errors.New("injected dial refused")
		},
		Checks: []monitoring.CertificateCheck{
			{Name: "dial-err", Source: "tls", Target: "127.0.0.1:443", TimeoutSec: 2},
		},
	})
	dialSamples := dialErrMod.ProbeAll(context.Background())
	if len(dialSamples) != 1 || dialSamples[0].Healthy || dialSamples[0].Certificate.Status != monitoring.CertStatusError || !strings.Contains(dialSamples[0].Error, "injected dial refused") {
		t.Fatalf("expected injected dial error sample, got %+v", dialSamples)
	}
}
