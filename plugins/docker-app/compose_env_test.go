package dockerapp

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestValidateRequiredComposeVariables(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		compose     string
		environment string
		wantError   bool
	}{
		{name: "colon question rejects missing", compose: `${DATABASE_PASSWORD:?password is required}`, wantError: true},
		{name: "colon question rejects empty", compose: `${DATABASE_PASSWORD:?password is required}`, environment: "DATABASE_PASSWORD=\n", wantError: true},
		{name: "question accepts empty", compose: `${DATABASE_PASSWORD?password must be declared}`, environment: "DATABASE_PASSWORD=\n"},
		{name: "default does not require input", compose: `${DATABASE_PASSWORD:-generated-default}`},
		{name: "escaped expansion is ignored", compose: `$${DATABASE_PASSWORD:?expanded in container}`},
		{name: "commented example is ignored", compose: "# ${DATABASE_PASSWORD:?example only}\nservices: {}\n"},
		{name: "dotenv value satisfies requirement", compose: `${DATABASE_PASSWORD:?password is required}`, environment: "# deployment values\nexport DATABASE_PASSWORD=fixture-value\n"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := validateRequiredComposeVariables(test.compose, test.environment)
			if test.wantError && !errors.Is(err, ErrMissingComposeVariable) {
				t.Fatalf("error=%v, want ErrMissingComposeVariable", err)
			}
			if !test.wantError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateRequiredComposeVariablesReturnsActionableSafeError(t *testing.T) {
	t.Parallel()
	err := validateRequiredComposeVariables(
		`${DATABASE_PASSWORD:?set DATABASE_PASSWORD in .env}`,
		"UNRELATED_VALUE=fixture-value\n",
	)
	if !errors.Is(err, ErrMissingComposeVariable) {
		t.Fatalf("error=%v, want ErrMissingComposeVariable", err)
	}
	message := err.Error()
	if !strings.Contains(message, "DATABASE_PASSWORD") || !strings.Contains(message, "set DATABASE_PASSWORD in .env") {
		t.Fatalf("error is not actionable: %q", message)
	}
	if strings.Contains(message, "fixture-value") {
		t.Fatalf("error leaked an environment value: %q", message)
	}
}

func TestAnalyzeComposeVariablesAllForms(t *testing.T) {
	t.Parallel()
	compose := strings.Join([]string{
		"# ${COMMENTED_VAR:?should be ignored}",
		"services:",
		"  app:",
		"    image: nginx:1.27",
		"    ports:",
		`      - "${APP_PORT:-8080}:80"`,
		"    environment:",
		"      - DEFINED_VAR=${DEFINED_VAR}",
		"      - EMPTY_OPT=${EMPTY_OPT}",
		"      - MISSING_OPT=${MISSING_OPT}",
		"      - EMPTY_COLON_DASH=${EMPTY_COLON_DASH:-fallback-a}",
		`      - EMPTY_QUOTED_COLON_DASH=${EMPTY_QUOTED_COLON_DASH:-fallback-q}`,
		"      - EMPTY_DASH=${EMPTY_DASH-fallback-b}",
		"      - UNSET_DASH=${UNSET_DASH-fallback-c}",
		"      - DB_PASSWORD=${DB_PASSWORD:?database password required}",
		"      - API_TOKEN=${API_TOKEN:?token required}",
		"      - EMPTY_Q=${EMPTY_Q?must be declared}",
		"      - UNSET_Q=${UNSET_Q?must exist}",
		"      - PUBLIC_KEY=${PUBLIC_KEY}",
		"      - JWT_SECRET=${JWT_SECRET}",
		"      - ESCAPED=$${IGNORED_ESCAPED:?not interpolated}",
		"      - LITERAL_DOLLAR=$$${REAL_AFTER_DOUBLE_DOLLAR}",
	}, "\n")
	environment := strings.Join([]string{
		"# sample dotenv",
		"export DEFINED_VAR=hello-world",
		"EMPTY_OPT=",
		"EMPTY_COLON_DASH=",
		`EMPTY_QUOTED_COLON_DASH=""`,
		"EMPTY_DASH=",
		"API_TOKEN=",
		"EMPTY_Q=",
		"JWT_SECRET=super-secret-jwt-value",
	}, "\n")

	got := AnalyzeComposeVariables(compose, environment)
	byName := make(map[string]ComposeVariable, len(got))
	for _, item := range got {
		byName[item.Name] = item
	}

	if _, ok := byName["COMMENTED_VAR"]; ok {
		t.Fatalf("commented variable should be ignored: %#v", byName["COMMENTED_VAR"])
	}
	if _, ok := byName["IGNORED_ESCAPED"]; ok {
		t.Fatalf("escaped $${VAR} should be ignored: %#v", byName["IGNORED_ESCAPED"])
	}

	want := map[string]ComposeVariable{
		"API_TOKEN":                {Name: "API_TOKEN", Status: ComposeVarStatusMissingRequired, Message: "token required", Sensitive: true},
		"APP_PORT":                 {Name: "APP_PORT", Status: ComposeVarStatusDefaulted, Default: "8080"},
		"DB_PASSWORD":              {Name: "DB_PASSWORD", Status: ComposeVarStatusMissingRequired, Message: "database password required", Sensitive: true},
		"DEFINED_VAR":              {Name: "DEFINED_VAR", Status: ComposeVarStatusDefined},
		"EMPTY_COLON_DASH":         {Name: "EMPTY_COLON_DASH", Status: ComposeVarStatusDefaulted, Default: "fallback-a"},
		"EMPTY_DASH":               {Name: "EMPTY_DASH", Status: ComposeVarStatusDefined, Default: "fallback-b"},
		"EMPTY_OPT":                {Name: "EMPTY_OPT", Status: ComposeVarStatusDefined},
		"EMPTY_Q":                  {Name: "EMPTY_Q", Status: ComposeVarStatusDefined, Message: "must be declared"},
		"EMPTY_QUOTED_COLON_DASH":  {Name: "EMPTY_QUOTED_COLON_DASH", Status: ComposeVarStatusDefaulted, Default: "fallback-q"},
		"JWT_SECRET":               {Name: "JWT_SECRET", Status: ComposeVarStatusDefined, Sensitive: true},
		"MISSING_OPT":              {Name: "MISSING_OPT", Status: ComposeVarStatusMissingOptional},
		"PUBLIC_KEY":               {Name: "PUBLIC_KEY", Status: ComposeVarStatusMissingOptional, Sensitive: false},
		"REAL_AFTER_DOUBLE_DOLLAR": {Name: "REAL_AFTER_DOUBLE_DOLLAR", Status: ComposeVarStatusMissingOptional},
		"UNSET_DASH":               {Name: "UNSET_DASH", Status: ComposeVarStatusDefaulted, Default: "fallback-c"},
		"UNSET_Q":                  {Name: "UNSET_Q", Status: ComposeVarStatusMissingRequired, Message: "must exist"},
	}

	if len(byName) != len(want) {
		t.Fatalf("variable count=%d, want %d; got=%#v", len(byName), len(want), got)
	}
	for name, expected := range want {
		actual, ok := byName[name]
		if !ok {
			t.Fatalf("missing variable %q in %#v", name, got)
		}
		if actual != expected {
			t.Fatalf("variable %q=%#v, want %#v", name, actual, expected)
		}
	}

	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "super-secret-jwt-value") || strings.Contains(string(raw), "hello-world") {
		t.Fatalf("AnalyzeComposeVariables leaked .env values: %s", string(raw))
	}
}

func TestAnalyzeComposeVariablesPrecedenceAndDeduplication(t *testing.T) {
	t.Parallel()
	compose := strings.Join([]string{
		"services:",
		"  a:",
		"    image: alpine:3",
		"    environment:",
		"      - APP_SECRET=${APP_SECRET}",
		"      - APP_PORT=${APP_PORT:-8080}",
		"  b:",
		"    image: alpine:3",
		"    environment:",
		"      - APP_SECRET=${APP_SECRET:?secret is mandatory}",
		"      - APP_PORT=${APP_PORT}",
	}, "\n")

	unset := AnalyzeComposeVariables(compose, "")
	if len(unset) != 2 {
		t.Fatalf("unset len=%d, want 2: %#v", len(unset), unset)
	}
	if unset[0].Name != "APP_PORT" || unset[0].Status != ComposeVarStatusMissingOptional || unset[0].Default != "8080" {
		t.Fatalf("unset APP_PORT=%#v", unset[0])
	}
	if unset[1].Name != "APP_SECRET" || unset[1].Status != ComposeVarStatusMissingRequired || unset[1].Message != "secret is mandatory" || !unset[1].Sensitive {
		t.Fatalf("unset APP_SECRET=%#v", unset[1])
	}

	defined := AnalyzeComposeVariables(compose, "APP_PORT=9000\nAPP_SECRET=top-secret\n")
	if len(defined) != 2 {
		t.Fatalf("defined len=%d, want 2: %#v", len(defined), defined)
	}
	if defined[0].Status != ComposeVarStatusDefined || defined[1].Status != ComposeVarStatusDefined {
		t.Fatalf("defined=%#v", defined)
	}
}
