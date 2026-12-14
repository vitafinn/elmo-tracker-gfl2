package service

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const captureFreshness = 5 * time.Minute

func GetUserInfoOS() (*GameUserInfo, error) {
	return capturedUserInfo(false)
}

// CapturedImportAccount requires a capture started to add an account.
func CapturedImportAccount() (*GameUserInfo, error) {
	return capturedUserInfo(true)
}

func capturedUserInfo(newAccount bool) (*GameUserInfo, error) {
	captureMutex.Lock()
	defer captureMutex.Unlock()

	sessionMutex.Lock()
	config := ActiveSession
	if !activeConnectionComplete() {
		if !config.completedAt.IsZero() {
			ActiveSession = SessionConfig{}
		}
		sessionMutex.Unlock()
		return nil, errors.New("no fresh game connection")
	}
	sessionMutex.Unlock()

	// Freeze capture callbacks and restore the proxy before showing review.
	if err := finishCaptureLocked(); err != nil {
		return nil, err
	}
	if newAccount && !config.newAccount {
		return nil, errors.New("no fresh new-account connection")
	}
	info, err := capturedAccount(config)
	if err != nil {
		return nil, err
	}
	if home, err := os.UserHomeDir(); err == nil {
		info.GameDataDir = discoverGameDataDir(filepath.Join(home, overseasMetadataLog))
	}
	if config.verified {
		info.ConnectionSource = "verified"
	}
	return info, nil
}

func capturedAccount(config SessionConfig) (*GameUserInfo, error) {
	uid, err := strconv.ParseUint(config.UidString, 10, 64)
	if err != nil || uid == 0 {
		return nil, errors.New("invalid captured account identifier")
	}
	endpoint, err := url.Parse(config.FullGachaRecordUrl)
	if err != nil || endpoint.Scheme != "https" || endpoint.User != nil || !isRecordCaptureHost(endpoint.Host) {
		return nil, errors.New("invalid captured history endpoint")
	}
	region := strings.SplitN(captureHostname(endpoint.Host), ".", 2)[0]
	region = strings.TrimPrefix(region, "gf2-gacha-record-")
	if region == "asia" {
		region = string(GameServerAsia)
	}
	return &GameUserInfo{
		IdentitySource: config.IdentitySource, ConnectionSource: "capture",
		CaptureExpiresAt: config.completedAt.Add(captureFreshness),
		Uid: uid, GameServer: gameServer(region),
		GameAccessToken: config.AccessToken, GachaRecordUrl: config.FullGachaRecordUrl,
	}, nil
}

// activeConnectionComplete must be called under sessionMutex.
func activeConnectionComplete() bool {
	return ActiveSession.FullGachaRecordUrl != "" && ActiveSession.AccessToken != "" && ActiveSession.UidString != "" &&
		!ActiveSession.completedAt.IsZero() && time.Since(ActiveSession.completedAt) < captureFreshness
}
