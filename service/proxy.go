package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"io"
	stdlog "log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"ElmoBeacon/logic"
	"ElmoBeacon/util"

	"github.com/elazarl/goproxy"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type SessionConfig struct {
	IdentitySource     string
	FullGachaRecordUrl string
	AccessToken        string
	UidString          string
	newAccount         bool
	completedAt        time.Time
	verified           bool
}

var (
	ActiveSession     SessionConfig
	sessionMutex      sync.Mutex
	captureMutex      sync.Mutex
	proxyLease        *util.ProxyLease
	mitmServer        *http.Server
	captureListener   *trackedCaptureListener
	captureGeneration uint64
	systemProxyActive bool
)

func loadCaptureCA() (*goproxy.ConnectAction, error) {
	caCert, err := os.ReadFile("ca.crt")
	if err != nil {
		return nil, err
	}
	caKey, err := os.ReadFile("ca.key")
	if err != nil {
		return nil, err
	}

	tlsCert, err := tls.X509KeyPair(caCert, caKey)
	if err != nil {
		return nil, err
	}
	tlsCert.Leaf, err = x509.ParseCertificate(tlsCert.Certificate[0])
	if err != nil {
		return nil, err
	}
	return &goproxy.ConnectAction{Action: goproxy.ConnectMitm, TLSConfig: goproxy.TLSConfigFromCA(&tlsCert)}, nil
}

func generateHash(emailStr, accessToken string) string {
	identifier := emailStr
	authParts := strings.Split(accessToken, ".")
	if len(authParts) > 0 {
		padded := authParts[0]
		if m := len(padded) % 4; m != 0 {
			padded += strings.Repeat("=", 4-m)
		}
		if decoded, err := base64.StdEncoding.DecodeString(padded); err == nil {
			if m := regexp.MustCompile(`"openid":"([^"]+)"`).FindStringSubmatch(string(decoded)); len(m) > 1 {
				identifier = m[1]
			}
		}
	}
	if identifier != "" {
		h := fnv.New64a()
		h.Write([]byte(identifier))
		return fmt.Sprintf("%d", h.Sum64()&0x7FFFFFFFFFFFFFFF)
	}
	return "0"
}

func checkAndEmit(ctx context.Context) {
	if ActiveSession.AccessToken != "" && ActiveSession.FullGachaRecordUrl != "" && ActiveSession.UidString != "" && ActiveSession.completedAt.IsZero() {
		ActiveSession.completedAt = time.Now()
		completedAt := ActiveSession.completedAt
		time.AfterFunc(captureFreshness, func() {
			sessionMutex.Lock()
			defer sessionMutex.Unlock()
			if ActiveSession.completedAt == completedAt {
				ActiveSession = SessionConfig{}
			}
		})
		log.Info().Msg("All session parameters locked in RAM. Triggering frontend UI.")
		runtime.EventsEmit(ctx, "captureSuccess")
	}
}

func StartCapture(ctx context.Context, uidMode string, newAccount bool) error {
	captureMutex.Lock()
	defer captureMutex.Unlock()
	if mitmServer != nil || systemProxyActive {
		return errors.New("capture engine is already running")
	}

	method := uidMode
	if method != "webshop" && method != "hash" {
		uid, err := strconv.ParseUint(uidMode, 10, 64)
		if err != nil || uid == 0 {
			return errors.New("invalid game UID")
		}
		method = "manual"
	}
	lease, err := util.AcquireProxyLease()
	if err != nil {
		return err
	}
	transferred := false
	defer func() {
		if !transferred {
			lease.Close()
		}
	}()
	if err := lease.Recover(); err != nil {
		return err
	}

	if !util.IsTrustedCA() {
		return errors.New("review and install the local capture certificate before connecting")
	}

	mitm, err := loadCaptureCA()
	if err != nil {
		return errors.Wrap(err, "failed to load CA for proxy")
	}

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.Wrap(err, "failed to start tcp listener")
	}

	sessionMutex.Lock()
	captureGeneration++
	generation := captureGeneration
	ActiveSession = SessionConfig{IdentitySource: method, newAccount: newAccount}
	sessionMutex.Unlock()

	proxy := goproxy.NewProxyHttpServer()
	proxy.Logger = stdlog.New(io.Discard, "", 0)
	// goproxy's default transport skips verification. Verify real server TLS.
	proxy.Tr = &http.Transport{Proxy: http.ProxyFromEnvironment, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
	proxy.OnRequest().HandleConnectFunc(func(host string, ctx *goproxy.ProxyCtx) (*goproxy.ConnectAction, string) {
		if shouldDecryptCaptureHost(host, uidMode) {
			return mitm, host
		}
		return goproxy.OkConnect, host // Unrelated HTTPS remains an encrypted tunnel.
	})

	proxy.OnRequest().DoFunc(
		func(req *http.Request, proxyCtx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
			if !shouldDecryptCaptureHost(req.Host, uidMode) || (req.URL.Scheme != "https" && req.TLS == nil) {
				return req, nil
			}
			scheme := "https"
			fullUrl := scheme + "://" + req.Host + req.URL.Path
			if req.URL.RawQuery != "" {
				fullUrl += "?" + req.URL.RawQuery
			}

			sessionMutex.Lock()
			if generation != captureGeneration {
				sessionMutex.Unlock()
				return req, nil
			}
			currentUid := ActiveSession.UidString
			currentAccess := ActiveSession.AccessToken
			sessionMutex.Unlock()

			// Route 1: Webshop Node
			if uidMode == "webshop" && captureHostname(req.Host) == captureWebshopHost && currentUid == "" {
				webshopToken := req.Header.Get("Authorization")
				if webshopToken != "" && strings.HasPrefix(webshopToken, "eyJ") {
					uid, err := logic.FetchTrueUidFromWebshop(webshopToken)
					if err == nil && uid != "" {
						sessionMutex.Lock()
						if generation != captureGeneration || ActiveSession.UidString != "" {
							sessionMutex.Unlock()
							return req, nil
						}
						ActiveSession.UidString = uid
						runtime.EventsEmit(ctx, "importProgress", ImportProgress{Stage: "webshopCaptured"})
						log.Info().Msg("Webshop account identifier captured")
						checkAndEmit(ctx)
						sessionMutex.Unlock()
					}
				}
			}

			// Route 2 & 3: Game Node
			if isRecordCaptureHost(req.Host) && strings.HasSuffix(req.URL.Path, "/list") && req.Method == "POST" && currentAccess == "" {
				gameToken := req.Header.Get("Authorization")
				if gameToken != "" {
					sessionMutex.Lock()
					if generation != captureGeneration || ActiveSession.AccessToken != "" {
						sessionMutex.Unlock()
						return req, nil
					}
					ActiveSession.FullGachaRecordUrl = fullUrl
					ActiveSession.AccessToken = gameToken
					runtime.EventsEmit(ctx, "importProgress", ImportProgress{Stage: "gameCaptured"})

					if uidMode != "webshop" {
						if uidMode == "hash" {
							emailStr := req.URL.Query().Get("u")
							ActiveSession.UidString = generateHash(emailStr, gameToken)
							log.Info().Msg("Node 2 Complete: Hash generated for Privacy Route")
						} else {
							ActiveSession.UidString = uidMode
							log.Info().Msg("Node 2 Complete: Manual UID injected")
						}
					} else {
						log.Info().Msg("Node 2 Complete: Game Token and URL locked. Waiting for Webshop UID...")
					}

					checkAndEmit(ctx)
					sessionMutex.Unlock()
				}
			}
			return req, nil
		})

	connections := newCaptureListener(listener)
	server := &http.Server{Handler: proxy, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	mitmServer = server
	captureListener = connections
	proxyLease = lease
	transferred = true
	systemProxyActive = true
	go func() {
		_ = server.Serve(connections)
		captureMutex.Lock()
		defer captureMutex.Unlock()
		if mitmServer == server {
			if err := stopCaptureLocked(); err != nil {
				log.Error().Msg("Could not restore proxy after capture stopped")
			}
		}
	}()

	if err := lease.Enable(listener); err != nil {
		// Retain the lease and listener if recovery itself needs to be retried.
		if recoverErr := stopCaptureLocked(); recoverErr != nil {
			return recoverErr
		}
		return err
	}

	if uidMode == "webshop" {
		log.Info().Msg("Proxy running. Launching browser for Webshop authentication...")
		exec.Command("cmd", "/c", "start", "https://gf2-webshop-us.sunborngame.com/").Start()
	}

	return nil
}

// FinishImportConnection retains only credentials that completed a successful import.
func FinishImportConnection(expiry time.Time, verified bool) {
	sessionMutex.Lock()
	defer sessionMutex.Unlock()
	if expiry.IsZero() || ActiveSession.completedAt.Add(captureFreshness) != expiry {
		return
	}
	if verified && activeConnectionComplete() {
		ActiveSession.verified = true
		ActiveSession.newAccount = false
	} else {
		ActiveSession = SessionConfig{}
	}
}

func StopCapture() error {
	captureMutex.Lock()
	defer captureMutex.Unlock()
	return stopCaptureLocked()
}

func stopCaptureLocked() error {
	sessionMutex.Lock()
	ActiveSession = SessionConfig{}
	captureGeneration++
	sessionMutex.Unlock()
	return releaseCaptureProxyLocked()
}

func finishCaptureLocked() error {
	sessionMutex.Lock()
	captureGeneration++
	sessionMutex.Unlock()
	return releaseCaptureProxyLocked()
}

func releaseCaptureProxyLocked() error {
	if proxyLease != nil {
		if err := proxyLease.Recover(); err != nil {
			return err
		}
	}
	if mitmServer != nil {
		_ = mitmServer.Close()
		_ = captureListener.Close()
		mitmServer = nil
		captureListener = nil
	}
	if proxyLease != nil {
		proxyLease.Close()
		proxyLease = nil
	}
	systemProxyActive = false
	return nil
}
