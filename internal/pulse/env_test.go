package pulse

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

var callerAgentEnvKeys = []string{"HALIGWARD_PULSE_AGENT", "ARCHON_PULSE_AGENT", "SWARMA_PULSE_AGENT", "A2A_AGENT"}

func clearCallerAgentEnv(t *testing.T) {
	t.Helper()
	for _, key := range callerAgentEnvKeys {
		t.Setenv(key, "")
	}
}

func setLegacyCallerAgent(t *testing.T, agent string) {
	t.Helper()
	clearCallerAgentEnv(t)
	t.Setenv("A2A_AGENT", agent)
}

func TestCallerAgentEnvFallback(t *testing.T) {
	raw := validBytes(t, fixture(t))
	path := writeFixture(t, ownDirectory(t), raw)
	args := []string{"me", "--local-unsigned", "--card", path, "--revision", "sha256:" + digest(raw), "--format", "json"}
	for selected, key := range callerAgentEnvKeys {
		for _, higher := range []string{"empty", "unset"} {
			t.Run(key+"/"+higher, func(t *testing.T) {
				clearCallerAgentEnv(t)
				for i := 0; i < selected; i++ {
					if higher == "unset" {
						if err := os.Unsetenv(callerAgentEnvKeys[i]); err != nil {
							t.Fatal(err)
						}
					}
				}
				// Conflicting lower-priority claims must never replace the selected caller.
				for i := selected + 1; i < len(callerAgentEnvKeys); i++ {
					t.Setenv(callerAgentEnvKeys[i], "station_beacon_orch")
				}
				t.Setenv(key, "station_aurora_keeper")
				var out, diagnostics bytes.Buffer
				if code := Run(args, &out, &diagnostics); code != 0 || diagnostics.Len() != 0 {
					t.Fatalf("exit %d; stdout %q; stderr %q", code, out.String(), diagnostics.String())
				}
				var result object
				if err := json.Unmarshal(out.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				caller := obj(result["caller"])
				if caller["agent"] != "station_aurora_keeper" || caller["cryptographically_verified"] != false || caller["trust"] != "single-user local trust" {
					t.Fatalf("unexpected caller: %v", caller)
				}
				if obj(result["self"])["resolved_name"] != "@station_aurora_keeper:relux.works" {
					t.Fatal("selected caller did not determine self")
				}
			})
		}
	}
}

func TestCallerAgentEnvMissing(t *testing.T) {
	// Caller refusal precedes file access, so this path need not exist.
	args := []string{"me", "--local-unsigned", "--card", "/synthetic/missing-card.yaml", "--revision", "sha256:" + digest(nil), "--format", "json"}
	for _, state := range []string{"empty", "unset", "mixed"} {
		t.Run(state, func(t *testing.T) {
			clearCallerAgentEnv(t)
			for i, key := range callerAgentEnvKeys {
				if state == "unset" || state == "mixed" && i%2 == 0 {
					if err := os.Unsetenv(key); err != nil {
						t.Fatal(err)
					}
				}
			}
			var out, diagnostics bytes.Buffer
			if code := Run(args, &out, &diagnostics); code != 1 || out.Len() != 0 || diagnostics.String() != "RULE caller_context: $\n" {
				t.Fatalf("exit %d; stdout %q; stderr %q", code, out.String(), diagnostics.String())
			}
		})
	}
}
