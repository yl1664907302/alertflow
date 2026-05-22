package standardfield

import "testing"

func TestBuiltinsIncludeAlertmanagerFields(t *testing.T) {
	fields := Builtins()
	byKey := map[string]Field{}
	for _, field := range fields {
		byKey[field.Key] = field
	}

	requiredKeys := []string{
		"fingerprint",
		"generator_url",
		"labels.env",
		"labels.idc",
		"labels.alertgroup",
		"labels.service_name",
		"source.receiver",
		"source.external_url",
		"source.group_key",
		"source.truncated_alerts",
	}
	for _, key := range requiredKeys {
		if _, ok := byKey[key]; !ok {
			t.Fatalf("builtin field %q missing", key)
		}
	}
}

func TestBuiltinsIncludeSystemNamespaceField(t *testing.T) {
	fields := Builtins()
	byKey := map[string]Field{}
	for _, field := range fields {
		byKey[field.Key] = field
	}

	namespaceField, ok := byKey["namespace"]
	if !ok {
		t.Fatal("builtin namespace field missing")
	}
	if !namespaceField.System {
		t.Fatal("namespace field should be tagged as system")
	}
	if !namespaceField.Required {
		t.Fatal("namespace field should be required")
	}

	providerField := byKey["provider"]
	if !providerField.System {
		t.Fatal("provider field should be available as a system injected field")
	}
}

func TestBuiltinsUseCompactAlertMessageColumnNames(t *testing.T) {
	fields := Builtins()
	byKey := map[string]Field{}
	for _, field := range fields {
		byKey[field.Key] = field
	}

	tests := map[string]string{
		"alert_name": "名称",
		"status":     "状态",
		"severity":   "等级",
	}
	for key, want := range tests {
		if byKey[key].DisplayName != want {
			t.Fatalf("%s DisplayName = %q, want %q", key, byKey[key].DisplayName, want)
		}
	}
}
