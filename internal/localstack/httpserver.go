package localstack

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"dldlserver/internal/state"
)

type HTTPServer struct {
	addr        string
	gatewayAddr string
	logger      *slog.Logger
	state       *state.State

	mu       sync.Mutex
	qrCode   string
	qrPolls  int
	initOnce sync.Once
}

const clientDataRoot = `C:\Program Files (x86)\37dldl_hsdj\dldl_hsdj_Data`

const (
	localGameID     = "1009416"
	localPlatformID = 0
)

func NewHTTPServer(addr string, gatewayAddr string, logger *slog.Logger, sharedState *state.State) *HTTPServer {
	return &HTTPServer{
		addr:        addr,
		gatewayAddr: gatewayAddr,
		logger:      logger,
		state:       sharedState,
		qrCode:      "qr-local-auto-login",
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	s.ensureLocalBootstrap()
	return s.serve(ctx, s.addr, false)
}

func (s *HTTPServer) RunOn(ctx context.Context, addr string) error {
	s.ensureLocalBootstrap()
	return s.serve(ctx, addr, false)
}

func (s *HTTPServer) RunTLS(ctx context.Context, addr string) error {
	s.ensureLocalBootstrap()
	cert, err := s.selfSignedCertificate()
	if err != nil {
		return err
	}
	return s.serveWithTLS(ctx, addr, cert)
}

func (s *HTTPServer) serve(ctx context.Context, addr string, edge bool) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           loggingMiddleware(s.logger, s.routes()),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	if edge {
		s.logger.Info("edge http listening", "addr", addr)
	} else {
		s.logger.Info("local http listening", "addr", addr)
	}

	err := server.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func (s *HTTPServer) serveWithTLS(ctx context.Context, addr string, cert tls.Certificate) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           loggingMiddleware(s.logger, s.routes()),
		ReadHeaderTimeout: 5 * time.Second,
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			// The local Windows launcher still negotiates TLS 1.0 against the
			// dev edge endpoint, so keep localstack permissive here.
			MinVersion: tls.VersionTLS10,
		},
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	s.logger.Info("edge https listening", "addr", addr)
	err := server.ListenAndServeTLS("", "")
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func (s *HTTPServer) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/pc_prod/ver.txt", s.handleResVersion)
	mux.HandleFunc("/pc_prod/", s.handleResContent)
	mux.HandleFunc(localCRLPath, s.handleCertificateRevocationList)
	mux.HandleFunc("/v1/dlapp/37wan/client/main/servers", s.handleServers)
	mux.HandleFunc("/v1/dlapp/37wan/client/main/recommend", s.handleRecommend)
	mux.HandleFunc("/v1/dlapp/37wan/client/main/roles", s.handleRoles)
	mux.HandleFunc("/v1/dlapp/37wan/client/main/zones", s.handleZones)
	mux.HandleFunc("/v1/dlapp/37wan/client/login/check", s.handleLoginCheck)
	mux.HandleFunc("/v1/dlapp/37wan/client/login/guide", s.handleGuide)
	mux.HandleFunc("/v1/dlapp/37wan/client/notice", s.handleNotice)
	mux.HandleFunc("/oreo/v1/dlapp/37wan/client/notice", s.handleNotice)
	mux.HandleFunc("/api/client/dlapp/37wan/qr/getQrcode", s.handleGetQRCode)
	mux.HandleFunc("/api/client/dlapp/37wan/qr/getQrcodeStatus", s.handleGetQRCodeStatus)
	mux.HandleFunc("/api/client/dlapp/37wan/qr/bindQrcode", s.handleBindQRCode)
	mux.HandleFunc("/gl/public-key", s.handleLauncherPublicKey)
	mux.HandleFunc("/gl/starter-check", s.handleLauncherStarterCheck)
	mux.HandleFunc("/gl/game-check", s.handlePCGameCheck)
	mux.HandleFunc("/api/clickInfo/rank", s.handlePreLoginRank)
	mux.HandleFunc("/click", s.handleClick)
	mux.HandleFunc("/dlapp-client", s.handleUploadClientLog)
	mux.HandleFunc("/", s.handleCatchAll)
	return mux
}

func (s *HTTPServer) handleServers(w http.ResponseWriter, r *http.Request) {
	account := nonEmpty(r.URL.Query().Get("account"), "local_tester")
	player, _ := s.state.Login(1, account)
	server := s.serverObject(player)
	payload := map[string]any{
		"state":   0,
		"code":    0,
		"msg":     "success",
		"success": true,
		"data": map[string]any{
			"servers": []any{server},
		},
		"servers": []any{server},
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleRecommend(w http.ResponseWriter, r *http.Request) {
	account := nonEmpty(r.URL.Query().Get("account"), "local_tester")
	player, _ := s.state.Login(1, account)
	server := s.serverObject(player)
	payload := map[string]any{
		"state":   0,
		"code":    0,
		"msg":     "success",
		"success": true,
		"data": map[string]any{
			"servers": []any{server},
		},
		"servers": []any{server},
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleRoles(w http.ResponseWriter, r *http.Request) {
	account := nonEmpty(r.URL.Query().Get("account"), "local_tester")
	player, _ := s.state.Login(1, account)
	server := s.serverObject(player)
	role := map[string]any{
		"level":         player.Level,
		"playerName":    player.Name,
		"head":          0,
		"appearance":    0,
		"headFrame":     0,
		"lastLoginTime": time.Now().Add(-5 * time.Minute).UnixMilli(),
	}
	payload := map[string]any{
		"state":   0,
		"code":    0,
		"msg":     "success",
		"success": true,
		"data": map[string]any{
			"serverRoleList": []any{
				map[string]any{
					"server":        server,
					"rolesInfoList": []any{role},
				},
			},
		},
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleZones(w http.ResponseWriter, r *http.Request) {
	zone := s.zoneObject()
	payload := map[string]any{
		"state":   0,
		"code":    0,
		"msg":     "success",
		"success": true,
		"data": map[string]any{
			"zones": []any{zone},
		},
		"zones": []any{zone},
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleLoginCheck(w http.ResponseWriter, r *http.Request) {
	account := nonEmpty(r.URL.Query().Get("account"), "local_tester")
	serverID := int32(1)
	if raw := r.URL.Query().Get("serverId"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			serverID = int32(parsed)
		}
	}
	player, _ := s.state.Login(serverID, account)
	nowMillis := time.Now().UnixMilli()
	payload := map[string]any{
		"state":   0,
		"code":    0,
		"msg":     "success",
		"success": true,
		"data": map[string]any{
			"time": strconv.FormatInt(nowMillis, 10),
			"sign": s.webCheckSign(account, player.ServerID, nowMillis),
		},
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleGuide(w http.ResponseWriter, r *http.Request) {
	account := nonEmpty(r.URL.Query().Get("account"), "local_tester")
	payload := map[string]any{
		"state":   0,
		"code":    0,
		"msg":     "success",
		"success": true,
		"data": map[string]any{
			"account": account,
			"sign":    s.webGuideSign(account),
			"ext3":    `{"returnRoleServerIdList":[],"popupReturnServerWindow":false,"inherit":false}`,
		},
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleNotice(w http.ResponseWriter, r *http.Request) {
	payload := map[string]any{
		"state":   0,
		"code":    0,
		"msg":     "success",
		"success": true,
		"data": []any{
			map[string]any{
				"id":      1,
				"title":   "本地联调公告",
				"content": "当前客户端已切换到本地登录平台与本地 TCP 游戏服，用于验证登录、地图、邮件和世界聊天链路。",
				"status":  1,
			},
		},
		"list": []any{
			map[string]any{
				"id":      1,
				"title":   "本地联调公告",
				"content": "当前客户端已切换到本地登录平台与本地 TCP 游戏服，用于验证登录、地图、邮件和世界聊天链路。",
				"status":  1,
			},
		},
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleResVersion(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(s.versionManifestName()))
}

func (s *HTTPServer) handleResContent(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/pc_prod/" || r.URL.Path == "/pc_prod" {
		http.NotFound(w, r)
		return
	}

	relativePath := strings.TrimPrefix(r.URL.Path, "/pc_prod/")
	relativePath = strings.TrimPrefix(filepath.Clean(filepath.FromSlash(relativePath)), `\`)
	relativePath = strings.TrimPrefix(relativePath, `/`)
	if relativePath == "" || strings.Contains(relativePath, "..") {
		http.NotFound(w, r)
		return
	}

	for _, candidate := range s.resourceCandidates(relativePath) {
		if _, err := os.Stat(candidate); err == nil {
			http.ServeFile(w, r, candidate)
			return
		}
	}

	s.logger.Warn("resource miss", "path", relativePath)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("resource not packaged in localstack"))
}

func (s *HTTPServer) handleGetQRCode(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.qrCode = "qr-local-auto-login"
	s.qrPolls = 0
	code := s.qrCode
	s.mu.Unlock()

	payload := map[string]any{
		"state":   1,
		"code":    0,
		"msg":     "success",
		"success": true,
		"status":  1,
		"result":  1,
		"data":    code,
		"qrCode":  code,
		"qrcode":  code,
		"url":     code,
		"qrUrl":   code,
		"content": code,
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleGetQRCodeStatus(w http.ResponseWriter, r *http.Request) {
	account := nonEmpty(r.URL.Query().Get("account"), "local_tester")
	player, _ := s.state.Login(1, account)

	s.mu.Lock()
	s.qrPolls++
	polls := s.qrPolls
	code := s.qrCode
	s.mu.Unlock()

	status := 40003
	data := code
	if polls >= 2 {
		status = 1
		data = s.scanLoginData(player)
	}

	payload := map[string]any{
		"code":         0,
		"msg":          "success",
		"success":      true,
		"status":       status,
		"state":        status,
		"result":       status,
		"qrCode":       code,
		"qrcode":       code,
		"account":      account,
		"token":        player.LastReloginToken,
		"loginToken":   player.LastReloginToken,
		"reLoginToken": player.LastReloginToken,
		"serverId":     player.ServerID,
		"playerId":     player.PlayerID,
		"data":         data,
	}

	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleBindQRCode(w http.ResponseWriter, r *http.Request) {
	payload := map[string]any{
		"code":    0,
		"msg":     "success",
		"success": true,
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleLauncherPublicKey(w http.ResponseWriter, r *http.Request) {
	const launcherKey int32 = 1689055191
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, fmt.Sprintf(`{"success":true,"msg":null,"key":%d}`, launcherKey))
}

func (s *HTTPServer) handleLauncherStarterCheck(w http.ResponseWriter, r *http.Request) {
	uid := nonEmpty(r.URL.Query().Get("uid"), "local-launcher-uid")
	index := "local-starter-index"
	sum := "local-starter-sum"
	args := fmt.Sprintf("index=%s,uid=%s,sum=%s", index, uid, sum)

	payload := map[string]any{
		"code":    0,
		"msg":     "success",
		"success": true,
		"pass":    true,
		"data":    args,
		"index":   index,
		"uid":     uid,
		"sum":     sum,
		"args":    args,
		"cmd":     args,
		"params":  args,
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handlePCGameCheck(w http.ResponseWriter, r *http.Request) {
	payload := map[string]any{
		"success": true,
		"pass":    true,
		"code":    0,
		"msg":     "ok",
		"uid":     r.URL.Query().Get("uid"),
		"index":   r.URL.Query().Get("index"),
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handlePreLoginRank(w http.ResponseWriter, r *http.Request) {
	payload := map[string]any{
		"code":    0,
		"msg":     "success",
		"success": true,
		"data": map[string]any{
			"rank":  0,
			"num":   0,
			"count": 0,
		},
		"rank":  0,
		"num":   0,
		"count": 0,
	}
	writeJSON(w, r, payload)
}

func (s *HTTPServer) handleClick(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

func (s *HTTPServer) handleUploadClientLog(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if len(body) > 0 {
		s.logger.Info("client log upload", "body", string(body))
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(`{"code":0,"msg":"ok"}`))
}

func (s *HTTPServer) handleCatchAll(w http.ResponseWriter, r *http.Request) {
	host := normalizedHost(r.Host)
	if host == "imei.996a.com" || host == "oreo-message-push.996a.com" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","success":true}`))
		return
	}
	if strings.HasSuffix(host, ".dlapp.lansors.com") {
		if s.handleRemoteResource(w, r, host) {
			return
		}
	}
	http.NotFound(w, r)
}

func (s *HTTPServer) handleRemoteResource(w http.ResponseWriter, r *http.Request, host string) bool {
	if strings.Contains(r.URL.Path, "/copyright_info/") && strings.HasSuffix(r.URL.Path, ".json") {
		payload := map[string]any{
			"code":             0,
			"success":          true,
			"gameId":           localGameID,
			"platformId":       localPlatformID,
			"copyrightNo":      "沪ICP备2024061201号-1",
			"publicationNo":    "国新出审〔2024〕1201号",
			"isbn":             "ISBN 978-7-498-20240-1",
			"publisher":        "三七互娱网络科技集团股份有限公司",
			"operator":         "本地联调环境",
			"healthGameNotice": "抵制不良游戏，拒绝盗版游戏。注意自我保护，谨防受骗上当。适度游戏益脑，沉迷游戏伤身。合理安排时间，享受健康生活。",
			"antiAddiction":    "本地调试专用，不接入真实实名认证与防沉迷平台。",
			"copyright":        "文网游备字〔2024〕M-RPG 1201 号",
		}
		writeJSON(w, r, payload)
		return true
	}

	s.logger.Warn("unhandled remote resource", "host", host, "path", r.URL.Path)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"code":404,"msg":"resource not stubbed","success":false}`))
	return true
}

func (s *HTTPServer) webGuideSign(account string) string {
	return "guide-sign-" + account
}

func (s *HTTPServer) webCheckSign(account string, serverID int32, atMillis int64) string {
	return fmt.Sprintf("web-check-%s-%d-%d", account, serverID, atMillis)
}

func (s *HTTPServer) scanLoginData(player *state.Player) string {
	return fmt.Sprintf("%s__%s__%d", player.LastReloginToken, localGameID, localPlatformID)
}

func (s *HTTPServer) serverObject(player *state.Player) map[string]any {
	host := "127.0.0.1"
	port := 9000
	return map[string]any{
		"id":             player.ServerID,
		"sid":            player.ServerID,
		"serverId":       player.ServerID,
		"server_id":      player.ServerID,
		"zoneOrder":      1,
		"zoneId":         1,
		"zone_id":        1,
		"zoneName":       "本地分区",
		"name":           "本地联调服",
		"serverName":     "本地联调服",
		"server_name":    "本地联调服",
		"state":          1,
		"status":         1,
		"recommend":      true,
		"domain":         host,
		"host":           host,
		"ip":             host,
		"serverIp":       host,
		"server_ip":      host,
		"gameHost":       host,
		"port":           port,
		"serverPort":     port,
		"server_port":    port,
		"socketPort":     port,
		"socket_port":    port,
		"openTime":       time.Now().Add(-24 * time.Hour).UnixMilli(),
		"newServer":      true,
		"banCreateRole":  false,
		"maintain":       false,
		"roleNum":        1,
		"playerId":       player.PlayerID,
		"playerName":     player.Name,
		"playerLevel":    player.Level,
		"roleName":       player.Name,
		"roleLevel":      player.Level,
		"fightPower":     player.FightPower,
		"token":          player.LastReloginToken,
		"reLoginToken":   player.LastReloginToken,
		"loginToken":     player.LastReloginToken,
		"cdn":            false,
		"url":            s.gatewayAddr,
		"gatewayAddress": s.gatewayAddr,
	}
}

func (s *HTTPServer) zoneObject() map[string]any {
	return map[string]any{
		"id":        1,
		"zoneId":    1,
		"zone_id":   1,
		"zoneOrder": 1,
		"name":      "本地分区",
		"zoneName":  "本地分区",
		"list":      []any{},
		"servers":   []any{},
	}
}

const localCRLPath = "/crl/dldl-local.crl"

func (s *HTTPServer) selfSignedCertificate() (tls.Certificate, error) {
	certPath, keyPath, rootCertPath, rootPEMPath, crlPath := s.certificatePaths()
	if cert, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
		if s.certificateCoversHosts(cert) && fileExists(crlPath) {
			s.ensureTrustedRoot(rootCertPath)
			return cert, nil
		}
		_ = os.Remove(certPath)
		_ = os.Remove(keyPath)
		_ = os.Remove(rootCertPath)
		_ = os.Remove(rootPEMPath)
		_ = os.Remove(crlPath)
	}

	rootKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}

	rootSerialNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return tls.Certificate{}, err
	}

	now := time.Now()
	rootSubjectKeyID, err := subjectKeyID(&rootKey.PublicKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	rootTemplate := &x509.Certificate{
		SerialNumber: rootSerialNumber,
		Subject: pkix.Name{
			CommonName:   "DLDL Local Root CA",
			Organization: []string{"DLDL Local"},
		},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(5 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            0,
		MaxPathLenZero:        true,
		SubjectKeyId:          rootSubjectKeyID,
	}

	rootCertDER, err := x509.CreateCertificate(rand.Reader, rootTemplate, rootTemplate, &rootKey.PublicKey, rootKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	rootCert, err := x509.ParseCertificate(rootCertDER)
	if err != nil {
		return tls.Certificate{}, err
	}

	serverKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}

	serverSerialNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return tls.Certificate{}, err
	}

	serverSubjectKeyID, err := subjectKeyID(&serverKey.PublicKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	serverTemplate := &x509.Certificate{
		SerialNumber: serverSerialNumber,
		Subject: pkix.Name{
			CommonName:   "api-support.996a.com",
			Organization: []string{"DLDL Local"},
		},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              s.requiredDNSNames(),
		CRLDistributionPoints: []string{s.localCRLURL()},
		SubjectKeyId:          serverSubjectKeyID,
	}

	serverCertDER, err := x509.CreateCertificate(rand.Reader, serverTemplate, rootCert, &serverKey.PublicKey, rootKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	crlDER, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		Number:     big.NewInt(1),
		ThisUpdate: now.Add(-time.Hour),
		NextUpdate: now.Add(365 * 24 * time.Hour),
	}, rootCert, rootKey)
	if err != nil {
		return tls.Certificate{}, err
	}

	rootPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootCertDER})
	certPEM := append(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: serverCertDER}),
		rootPEM...,
	)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(serverKey)})
	if err := os.MkdirAll(filepath.Dir(certPath), 0o755); err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(rootPEMPath, rootPEM, 0o644); err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(rootCertPath, rootPEM, 0o644); err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(crlPath, crlDER, 0o644); err != nil {
		return tls.Certificate{}, err
	}
	s.ensureTrustedRoot(rootCertPath)
	return tls.X509KeyPair(certPEM, keyPEM)
}

func (s *HTTPServer) ensureTrustedRoot(rootCertPath string) {
	if runtime.GOOS != "windows" {
		return
	}

	s.installRootCert([]string{"certutil", "-user", "-f", "-addstore", "Root", rootCertPath}, "current-user")
	s.installRootCert([]string{"certutil", "-f", "-addstore", "Root", rootCertPath}, "local-machine")
}

func (s *HTTPServer) installRootCert(args []string, store string) {
	cmd := exec.Command(args[0], args[1:]...)
	if output, err := cmd.CombinedOutput(); err != nil {
		s.logger.Warn("install root cert failed", "store", store, "err", err, "output", strings.TrimSpace(string(output)))
		return
	}
	s.logger.Info("installed local root certificate", "store", store)
}

func (s *HTTPServer) certificatePaths() (string, string, string, string, string) {
	baseDir := filepath.Join("E:\\han\\dldlserver\\dldl", "run", "certs")
	return filepath.Join(baseDir, "localstack-cert.pem"),
		filepath.Join(baseDir, "localstack-key.pem"),
		filepath.Join(baseDir, "live-localstack.cer"),
		filepath.Join(baseDir, "localstack-root.pem"),
		filepath.Join(baseDir, "localstack.crl")
}

func (s *HTTPServer) requiredDNSNames() []string {
	return []string{
		"api-support.996a.com",
		"api-support-dlapp.996a.com",
		"imei.996a.com",
		"oreo-message-push.996a.com",
		"res1.dlapp.lansors.com",
		"res.dlapp.lansors.com",
		"reszl.dlapp.lansors.com",
		"localhost",
	}
}

func (s *HTTPServer) localCRLURL() string {
	return "http://127.0.0.1:18080" + localCRLPath
}

func (s *HTTPServer) certificateCoversHosts(cert tls.Certificate) bool {
	if len(cert.Certificate) == 0 {
		return false
	}
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		return false
	}
	have := make(map[string]struct{}, len(leaf.DNSNames))
	for _, name := range leaf.DNSNames {
		have[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
	}
	for _, want := range s.requiredDNSNames() {
		if _, ok := have[strings.ToLower(want)]; !ok {
			return false
		}
	}
	return containsFold(leaf.CRLDistributionPoints, s.localCRLURL())
}

func (s *HTTPServer) ensureLocalBootstrap() {
	s.initOnce.Do(func() {
		if err := ensureHostsEntries(s.requiredDNSNames()); err != nil {
			s.logger.Warn("ensure hosts entries failed", "err", err)
		}
	})
}

func (s *HTTPServer) handleCertificateRevocationList(w http.ResponseWriter, r *http.Request) {
	_, _, _, _, crlPath := s.certificatePaths()
	raw, err := os.ReadFile(crlPath)
	if err != nil {
		http.Error(w, "crl unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/pkix-crl")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(raw)
}

func subjectKeyID(pub any) ([]byte, error) {
	raw, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum(raw)
	return sum[:], nil
}

func containsFold(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(want)) {
			return true
		}
	}
	return false
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func writeJSON(w http.ResponseWriter, r *http.Request, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.URL.Query().Get("isZip") == "true" {
		encoded, err := gzipAsLatin1String(raw)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(encoded))
		return
	}

	_, _ = w.Write(raw)
}

func gzipAsLatin1String(raw []byte) (string, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(raw); err != nil {
		return "", err
	}
	if err := gz.Close(); err != nil {
		return "", err
	}

	runes := make([]rune, 0, buf.Len())
	for _, b := range buf.Bytes() {
		runes = append(runes, rune(b))
	}
	return string(runes), nil
}

func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("http request", "host", r.Host, "method", r.Method, "path", r.URL.Path, "query", r.URL.RawQuery)
		next.ServeHTTP(w, r)
	})
}

func nonEmpty(value string, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func (s *HTTPServer) versionManifestName() string {
	matches, err := filepath.Glob(filepath.Join(clientDataRoot, "VerInfo_*.xml"))
	if err != nil || len(matches) == 0 {
		return "VerInfo_76060302785fca0b9b1a7bad68696f65.xml"
	}

	latest := matches[0]
	latestInfo, err := os.Stat(latest)
	if err != nil {
		return filepath.Base(latest)
	}

	for _, match := range matches[1:] {
		info, statErr := os.Stat(match)
		if statErr != nil {
			continue
		}
		if info.ModTime().After(latestInfo.ModTime()) {
			latest = match
			latestInfo = info
		}
	}
	return filepath.Base(latest)
}

func (s *HTTPServer) resourceCandidates(relativePath string) []string {
	return []string{
		filepath.Join(clientDataRoot, filepath.FromSlash(relativePath)),
		filepath.Join(clientDataRoot, "StreamingAssets", filepath.FromSlash(relativePath)),
	}
}

func normalizedHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	if idx := strings.Index(host, ":"); idx >= 0 {
		return host[:idx]
	}
	return host
}

func ensureHostsEntries(hosts []string) error {
	if runtime.GOOS != "windows" {
		return nil
	}

	hostsPath := filepath.Join(os.Getenv("SystemRoot"), "System32", "drivers", "etc", "hosts")
	if hostsPath == "" {
		hostsPath = `C:\Windows\System32\drivers\etc\hosts`
	}

	raw, err := os.ReadFile(hostsPath)
	if err != nil {
		return err
	}

	existing := strings.ToLower(string(raw))
	var additions []string
	for _, host := range hosts {
		host = normalizedHost(host)
		if host == "" || host == "localhost" {
			continue
		}
		if strings.Contains(existing, " "+host) || strings.Contains(existing, "\t"+host) {
			continue
		}
		additions = append(additions, "127.0.0.1 "+host)
	}
	if len(additions) == 0 {
		return nil
	}

	content := string(raw)
	if !strings.HasSuffix(content, "\r\n") {
		content += "\r\n"
	}
	content += strings.Join(additions, "\r\n") + "\r\n"
	return os.WriteFile(hostsPath, []byte(content), 0o644)
}
