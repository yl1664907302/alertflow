package keys

import (
	"strings"
	"testing"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
)

func TestGenerateKeysRendersTemplatesAndHashesRawValues(t *testing.T) {
	start := time.Date(2026, 5, 18, 9, 30, 0, 0, time.FixedZone("CST", 8*3600))
	event := alert.Event{
		Namespace:   "payment-prod",
		Provider:    "custom",
		AlertName:   "HighCPU",
		Status:      "firing",
		Severity:    "critical",
		StartsAt:    &start,
		Fingerprint: "fp-123",
		Labels: map[string]string{
			"cluster":  "prod-k8s",
			"service":  "payment",
			"instance": "10.0.1.2",
		},
	}

	result, err := Generate(event, Templates{
		Dedup: "{{ namespace }}|{{ fingerprint }}",
		Group: "{{ namespace }}|{{ labels.cluster }}|{{ labels.service }}|{{ alert_name }}|{{ severity }}",
		Storm: "{{ namespace }}|{{ labels.cluster }}|{{ labels.service }}",
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if result.DedupRaw != "payment-prod|fp-123" {
		t.Fatalf("DedupRaw = %q", result.DedupRaw)
	}
	if result.GroupRaw != "payment-prod|prod-k8s|payment|HighCPU|critical" {
		t.Fatalf("GroupRaw = %q", result.GroupRaw)
	}
	if result.StormRaw != "payment-prod|prod-k8s|payment" {
		t.Fatalf("StormRaw = %q", result.StormRaw)
	}
	for name, value := range map[string]string{
		"Dedup": result.Dedup,
		"Group": result.Group,
		"Storm": result.Storm,
	} {
		if !strings.HasPrefix(value, "sha256:") {
			t.Fatalf("%s hash = %q, want sha256 prefix", name, value)
		}
	}
}

func TestGenerateFailsForEmptyDedupKey(t *testing.T) {
	_, err := Generate(alert.Event{Namespace: "payment-prod"}, Templates{
		Dedup: "{{ labels.instance }}",
		Group: "{{ namespace }}",
		Storm: "{{ namespace }}",
	})
	if err == nil {
		t.Fatal("Generate should reject empty dedup keys")
	}
}
