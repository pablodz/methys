package tools

import (
	"os"
	"path/filepath"
	"sync"
)

var (
	mu       sync.RWMutex
	extraEnv []string // "KEY=value" pairs for subprocess injection
)

// LoadEnv sets all env vars from the given map both as OS env vars
// and for subprocess injection. KUBECONFIG_CONTENT is handled specially:
// the content is written to a temp file and KUBECONFIG is set to that path.
func LoadEnv(vars map[string]string) {
	mu.Lock()
	extraEnv = make([]string, 0, len(vars))
	for k, v := range vars {
		if k == "KUBECONFIG_CONTENT" && v != "" {
			dir, err := os.MkdirTemp("", "methys-kube-*")
			if err != nil {
				continue
			}
			path := filepath.Join(dir, "kubeconfig.yaml")
			if err := os.WriteFile(path, []byte(v), 0600); err != nil {
				continue
			}
			extraEnv = append(extraEnv, "KUBECONFIG="+path)
			os.Setenv("KUBECONFIG", path)
			continue
		}
		extraEnv = append(extraEnv, k+"="+v)
		os.Setenv(k, v)
	}
	mu.Unlock()
}

// AppendEnv adds a single env var and also sets it as OS env.
func AppendEnv(key, value string) {
	mu.Lock()
	extraEnv = append(extraEnv, key+"="+value)
	mu.Unlock()
	os.Setenv(key, value)
}

// RemoveEnv deletes a single env var from the store and OS env.
func RemoveEnv(key string) {
	mu.Lock()
	filtered := make([]string, 0, len(extraEnv))
	for _, e := range extraEnv {
		k, _, _ := cutEnv(e)
		if k != key {
			filtered = append(filtered, e)
		}
	}
	extraEnv = filtered
	mu.Unlock()
	os.Unsetenv(key)
}

func cutEnv(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '=' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

// Environ returns the extra env vars for subprocess injection.
func Environ() []string {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]string, len(extraEnv))
	copy(out, extraEnv)
	return out
}
