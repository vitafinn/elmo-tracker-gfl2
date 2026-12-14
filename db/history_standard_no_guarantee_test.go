package db

import (
	"path/filepath"
	"testing"
)

func TestStandardConfirmationBackupRestoreAndCleanup(t *testing.T) {
	source := newBackupTestStore(t)
	backupTestExec(t, source, `INSERT INTO user (id,uid,game_server) VALUES (1,123,'us'), (2,321,'jp')`)
	backupTestExec(t, source, `INSERT INTO record (id,user_id,pool_type,pool_id,item_id,timestamp) VALUES (?,1,1,1001,1025,1740000000)`, historyTestRecordID)
	c := HistoryStandardNoGuarantee{UserID: 1, RecordID: historyTestRecordID, BannerID: 1001, Timestamp: 1740000000, TargetID: 1025}
	backupTestSetting(t, source, "pullTarget:1:9007199254740993", "1025")
	backupTestSetting(t, source, c.SettingKey(), c.SettingValue())
	full, _ := backupTestSnapshot(t, source)
	if len(full.StandardNoGuarantees) != 1 || full.StandardNoGuarantees[0] != c {
		t.Fatal("full backup missing exact confirmation")
	}
	path := filepath.Join(t.TempDir(), "account.json")
	if err := source.ExportAccount(t.Context(), path, 1); err != nil {
		t.Fatal(err)
	}
	backup := backupTestRead(t, path)
	if len(backup.StandardNoGuarantees) != 1 || backup.StandardNoGuarantees[0] != c {
		t.Fatal("account backup missing confirmation")
	}
	bad := *backup
	bad.PullTargets = nil
	if bad.validate() == nil {
		t.Fatal("orphan confirmation accepted")
	}
	bad = *backup
	bad.StandardNoGuarantees = []HistoryStandardNoGuarantee{c, c}
	if bad.validate() == nil {
		t.Fatal("ambiguous confirmation accepted")
	}
	bad.StandardNoGuarantees = bad.StandardNoGuarantees[:1]
	bad.StandardNoGuarantees[0].Timestamp++
	if bad.validate() == nil {
		t.Fatal("stale confirmation accepted")
	}
	dest := newBackupTestStore(t)
	backupTestExec(t, dest, `INSERT INTO user (id,uid,game_server) VALUES (1,888,'us'), (5,123,'us')`)
	_, hash := backupTestSnapshot(t, dest)
	if _, err := dest.Restore(t.Context(), hash, backup); err != nil {
		t.Fatal(err)
	}
	got, hash := backupTestSnapshot(t, dest)
	c.UserID = 5
	if len(got.StandardNoGuarantees) != 1 || got.StandardNoGuarantees[0] != c {
		t.Fatalf("bad remap %+v", got.StandardNoGuarantees)
	}
	if _, err := dest.Remove(t.Context(), hash, 5); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := dest.Engine.DB().DB.QueryRow("SELECT COUNT(*) FROM setting WHERE key GLOB 'standardNoGuarantee:*'").Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("orphan confirmation %d %v", rows, err)
	}
}
