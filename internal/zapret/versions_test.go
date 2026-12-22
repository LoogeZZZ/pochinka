package zapret

import (
	"os"
	"path/filepath"
	"testing"

	"pochinka/internal/paths"
)

// После обновления zapret старая версия должна удаляться, но настройки
// пользователя (config.json, свои списки в user\, скачанный ipset-all.txt)
// лежать она не должна трогать.
func TestCleanupOldVersionsRemovesOldButKeepsUserData(t *testing.T) {
	t.Setenv("ProgramData", t.TempDir())

	write := func(p string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	verDir := paths.ZapretVersionsDir()
	oldExe := filepath.Join(verDir, "1.10.4", "bin", "winws.exe")
	curExe := filepath.Join(verDir, "2.0.0", "bin", "winws2.exe")
	partial := filepath.Join(verDir, "2.1.0.partial", "bin", "winws2.exe")
	archive := filepath.Join(verDir, "download-123.zip")
	userList := filepath.Join(paths.UserDir(), "list-general-user.txt")
	config := paths.ConfigFile()
	ipset := filepath.Join(paths.DataDir(), "ipset-all.txt")
	for _, p := range []string{oldExe, curExe, partial, archive, userList, config, ipset} {
		write(p)
	}

	cleanupVersionsDir(verDir, "2.0.0")

	for _, p := range []string{filepath.Join(verDir, "1.10.4"), filepath.Join(verDir, "2.1.0.partial"), archive} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s должно быть удалено (err=%v)", p, err)
		}
	}
	for _, p := range []string{curExe, userList, config, ipset} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s должно остаться: %v", p, err)
		}
	}
}

// Если текущая версия неизвестна, чистить ничего нельзя.
func TestCleanupOldVersionsUnknownCurrentDoesNothing(t *testing.T) {
	t.Setenv("ProgramData", t.TempDir())
	verDir := paths.ZapretVersionsDir()
	p := filepath.Join(verDir, "1.10.4", "bin", "winws.exe")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := &Manager{}
	m.cleanupOldVersions("")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("версия удалена, хотя текущая неизвестна: %v", err)
	}
}
