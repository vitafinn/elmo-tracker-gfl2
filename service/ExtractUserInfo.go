package service

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"time"
)

type gameServer string

const (
	GameServerCN     gameServer = "cn"   // Darkwinter China
	GameServerUS     gameServer = "us"   // Darkwinter USA
	GameServerGlobal gameServer = "intl" // Haoplay Global
	GameServerJP     gameServer = "jp"   // Haoplay Japan
	GameServerKR     gameServer = "kr"   // Haoplay Korea
	GameServerAsia   gameServer = "tw"   // Haoplay Asia
)

type GameUserInfo struct {
	IdentitySource   string
	ConnectionSource string
	CaptureExpiresAt time.Time
	Uid              uint64
	GameServer       gameServer
	GameDataDir      string
	GameAccessToken  string
	GachaRecordUrl   string
}

const overseasMetadataLog = "AppData/LocalLow/SunBorn/EXILIUM/Player.log"

// discoverGameDataDir reads only the Unity directory marker for local tables.
// This lookup runs after authentication and never yields connection data.
func discoverGameDataDir(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	reader := bufio.NewReader(io.LimitReader(file, 8<<20))
	const prefix = "[Subsystems] Discovering subsystems at path "
	const suffix = "/UnitySubsystems"
	for {
		line, truncated, err := reader.ReadLine()
		if err != nil {
			return ""
		}
		if truncated {
			for truncated && err == nil {
				_, truncated, err = reader.ReadLine()
			}
			continue
		}
		if !bytes.HasPrefix(line, []byte(prefix)) || !bytes.HasSuffix(line, []byte(suffix)) {
			continue
		}
		dir := string(line[len(prefix) : len(line)-len(suffix)])
		if filepath.IsAbs(dir) {
			return filepath.Join(dir, "LocalCache", "Data")
		}
	}
}
