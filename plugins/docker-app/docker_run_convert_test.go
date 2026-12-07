package dockerapp

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestConvertDockerRunComprehensiveMultiline(t *testing.T) {
	t.Parallel()
	cmd := strings.Join([]string{
		"# Launch primary application stack",
		"sudo docker container run -d \\   ",
		"  --name my-web \\",
		"  # Publish web & metrics ports",
		"  -p 8080:80 \\",
		"  --publish=127.0.0.1:9090:9090 \\",
		"  -v ./html:/usr/share/nginx/html \\",
		"  --volume cache-data:/var/cache/nginx \\",
		"  --mount type=bind,src=/etc/localtime,dst=/etc/localtime,readonly \\",
		"  --mount type=volume,source=app-uploads,target=/uploads \\",
		"  --mount type=tmpfs,target=/tmp/run \\",
		`  -e "APP_TITLE=My Web App" \`,
		"  -e TZ=Asia/Shanghai \\",
		"  -e PUBLIC_KEY=pub-key-123 \\",
		"  -e DB_PASSWORD='s3cr3t#pass' \\",
		"  --env=API_TOKEN=tok-999 \\",
		"  -e OPTIONAL_HOST_VAR \\",
		"  -e ALREADY_REF_SECRET=${ALREADY_REF_SECRET} \\",
		"  --restart unless-stopped \\",
		"  --network edge-net \\",
		"  --cap-add NET_ADMIN \\",
		"  --privileged \\",
		"  --hostname web-01 \\",
		"  --user 1000:1000 \\",
		"  -w /srv/app \\",
		"  -l com.example.role=frontend \\",
		"  --entrypoint /entrypoint.sh \\",
		"  --gpus all \\",
		"  ghcr.io/example/web:1.2.3 serve --port 80 --mode \"fast\"",
	}, "\r\n")

	result, err := ConvertDockerRun(cmd)
	if err != nil {
		t.Fatalf("ConvertDockerRun error: %v", err)
	}
	if result.AppID != "my-web" {
		t.Fatalf("AppID=%q, want my-web", result.AppID)
	}

	// Sensitive values must NEVER appear in compose.yaml or warnings.
	for _, secret := range []string{"s3cr3t#pass", "tok-999"} {
		if strings.Contains(result.Compose, secret) {
			t.Fatalf("compose leaked secret %q:\n%s", secret, result.Compose)
		}
		for _, warning := range result.Warnings {
			if strings.Contains(warning, secret) {
				t.Fatalf("warning leaked secret %q: %q", secret, warning)
			}
		}
	}

	// Sensitive vars must be extracted into .env and referenced as ${VAR}.
	if !strings.Contains(result.Env, "DB_PASSWORD='s3cr3t#pass'") {
		t.Fatalf("env missing DB_PASSWORD:\n%s", result.Env)
	}
	if !strings.Contains(result.Env, "API_TOKEN=tok-999") {
		t.Fatalf("env missing API_TOKEN:\n%s", result.Env)
	}
	if strings.Contains(result.Env, "PUBLIC_KEY") || strings.Contains(result.Env, "TZ=") || strings.Contains(result.Env, "ALREADY_REF_SECRET") {
		t.Fatalf("env should not contain non-sensitive or self-ref keys:\n%s", result.Env)
	}

	// Unrecognized / unsupported flag warning present.
	foundGPUWarn := false
	for _, warning := range result.Warnings {
		if strings.Contains(warning, "--gpus") {
			foundGPUWarn = true
		}
	}
	if !foundGPUWarn {
		t.Fatalf("expected --gpus warning, got %#v", result.Warnings)
	}

	// Verify generated YAML structure.
	var doc struct {
		Services map[string]struct {
			Image       string   `yaml:"image"`
			Restart     string   `yaml:"restart"`
			Privileged  bool     `yaml:"privileged"`
			User        string   `yaml:"user"`
			Hostname    string   `yaml:"hostname"`
			WorkingDir  string   `yaml:"working_dir"`
			Entrypoint  string   `yaml:"entrypoint"`
			Command     []string `yaml:"command"`
			Ports       []string `yaml:"ports"`
			Environment []string `yaml:"environment"`
			Volumes     []string `yaml:"volumes"`
			Tmpfs       []string `yaml:"tmpfs"`
			CapAdd      []string `yaml:"cap_add"`
			Labels      []string `yaml:"labels"`
			Networks    []string `yaml:"networks"`
		} `yaml:"services"`
		Volumes  map[string]any `yaml:"volumes"`
		Networks map[string]struct {
			External bool `yaml:"external"`
		} `yaml:"networks"`
	}
	if err := yaml.Unmarshal([]byte(result.Compose), &doc); err != nil {
		t.Fatalf("unmarshal generated compose: %v\n%s", err, result.Compose)
	}
	svc, ok := doc.Services["my-web"]
	if !ok {
		t.Fatalf("missing my-web service in %#v", doc.Services)
	}
	if svc.Image != "ghcr.io/example/web:1.2.3" || svc.Restart != "unless-stopped" || !svc.Privileged {
		t.Fatalf("basic fields mismatch: %#v", svc)
	}
	if svc.User != "1000:1000" || svc.Hostname != "web-01" || svc.WorkingDir != "/srv/app" || svc.Entrypoint != "/entrypoint.sh" {
		t.Fatalf("runtime fields mismatch: %#v", svc)
	}
	if strings.Join(svc.Command, "|") != "serve|--port|80|--mode|fast" {
		t.Fatalf("command=%#v", svc.Command)
	}
	if strings.Join(svc.Ports, "|") != "8080:80|127.0.0.1:9090:9090" {
		t.Fatalf("ports=%#v", svc.Ports)
	}
	if strings.Join(svc.CapAdd, "|") != "NET_ADMIN" || strings.Join(svc.Labels, "|") != "com.example.role=frontend" {
		t.Fatalf("cap_add=%#v labels=%#v", svc.CapAdd, svc.Labels)
	}
	if strings.Join(svc.Tmpfs, "|") != "/tmp/run" {
		t.Fatalf("tmpfs=%#v", svc.Tmpfs)
	}
	if _, hasCache := doc.Volumes["cache-data"]; !hasCache {
		t.Fatalf("missing top-level named volume cache-data: %#v", doc.Volumes)
	}
	if _, hasUploads := doc.Volumes["app-uploads"]; !hasUploads {
		t.Fatalf("missing top-level named volume app-uploads: %#v", doc.Volumes)
	}
	if !doc.Networks["edge-net"].External {
		t.Fatalf("expected external edge-net in top-level networks: %#v", doc.Networks)
	}

	// Generated compose + .env must pass ParseComposeDocument, PreviewComposeDocument, and AnalyzeComposeVariables.
	plan, app, err := ParseComposeDocument(result.Compose, result.AppID, "gen-1", "")
	if err != nil {
		t.Fatalf("ParseComposeDocument failed on converted output: %v\n%s", err, result.Compose)
	}
	if app.ID != "my-web" || len(plan.Services) != 1 {
		t.Fatalf("parsed app=%#v plan=%#v", app, plan)
	}
	preview, err := PreviewComposeDocument(result.AppID, "gen-1", result.Compose, "")
	if err != nil {
		t.Fatalf("PreviewComposeDocument failed: %v", err)
	}
	if !RequiresRiskConfirmation(preview) {
		t.Fatalf("expected high-risk preview for privileged+host-mount+cap_add: %#v", preview)
	}
	vars := AnalyzeComposeVariables(result.Compose, result.Env)
	byName := map[string]ComposeVariable{}
	for _, v := range vars {
		byName[v.Name] = v
	}
	if byName["DB_PASSWORD"].Status != ComposeVarStatusDefined || !byName["DB_PASSWORD"].Sensitive {
		t.Fatalf("DB_PASSWORD var=%#v", byName["DB_PASSWORD"])
	}
	if byName["API_TOKEN"].Status != ComposeVarStatusDefined || !byName["API_TOKEN"].Sensitive {
		t.Fatalf("API_TOKEN var=%#v", byName["API_TOKEN"])
	}
	if byName["OPTIONAL_HOST_VAR"].Status != ComposeVarStatusMissingOptional {
		t.Fatalf("OPTIONAL_HOST_VAR var=%#v", byName["OPTIONAL_HOST_VAR"])
	}
	if byName["ALREADY_REF_SECRET"].Status != ComposeVarStatusMissingOptional || !byName["ALREADY_REF_SECRET"].Sensitive {
		t.Fatalf("ALREADY_REF_SECRET var=%#v", byName["ALREADY_REF_SECRET"])
	}
}

func TestConvertDockerRunNameAndNetworkModes(t *testing.T) {
	t.Parallel()
	// Invalid --name must not return an invalid app_id, while keeping valid compose YAML.
	invalidName, err := ConvertDockerRun(`docker run -dit --name My_Invalid_App --network host --privileged=false nginx:1.27`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if invalidName.AppID != "" {
		t.Fatalf("AppID=%q, want empty for invalid --name", invalidName.AppID)
	}
	if len(invalidName.Warnings) == 0 {
		t.Fatalf("expected warning for invalid --name")
	}
	if !strings.Contains(invalidName.Compose, "network_mode: host") || !strings.Contains(invalidName.Compose, "stdin_open: true") || !strings.Contains(invalidName.Compose, "tty: true") {
		t.Fatalf("compose missing expected fields:\n%s", invalidName.Compose)
	}
	if strings.Contains(invalidName.Compose, "privileged: true") {
		t.Fatalf("--privileged=false should not set privileged: true:\n%s", invalidName.Compose)
	}
	if _, _, err := ParseComposeDocument(invalidName.Compose, "fallback-id", "gen-1", ""); err != nil {
		t.Fatalf("converted compose failed ParseComposeDocument: %v\n%s", err, invalidName.Compose)
	}

	// Omitted --name derives valid service ID from registry/repo:tag@digest.
	noName, err := ConvertDockerRun(`docker run -- ghcr.io/org/My_Service:2.0@sha256:abcdef0123456789 -g "daemon off;"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if noName.AppID != "" {
		t.Fatalf("AppID=%q, want empty when --name omitted", noName.AppID)
	}
	if !strings.Contains(noName.Compose, "  my-service:\n") {
		t.Fatalf("expected derived service my-service:\n%s", noName.Compose)
	}
	if _, _, err := ParseComposeDocument(noName.Compose, "derived-app", "gen-1", ""); err != nil {
		t.Fatalf("converted compose failed ParseComposeDocument: %v\n%s", err, noName.Compose)
	}
}

func TestConvertDockerRunUnrecognizedFlagsNeverLeakSecrets(t *testing.T) {
	t.Parallel()
	cmd := `docker run --rm --unknown-secret=super-secret-1 --custom-token super-secret-2 --mystery-bool nginx:1.27`
	result, err := ConvertDockerRun(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result.Compose, "image: nginx:1.27") {
		t.Fatalf("image should not be swallowed by unrecognized flags:\n%s", result.Compose)
	}
	joinedWarnings := strings.Join(result.Warnings, "\n")
	for _, flag := range []string{"--rm", "--unknown-secret", "--custom-token", "--mystery-bool"} {
		if !strings.Contains(joinedWarnings, flag) {
			t.Fatalf("warnings missing %s: %#v", flag, result.Warnings)
		}
	}
	for _, secret := range []string{"super-secret-1", "super-secret-2"} {
		if strings.Contains(joinedWarnings, secret) || strings.Contains(result.Compose, secret) || strings.Contains(result.Env, secret) {
			t.Fatalf("leaked unrecognized flag value %q: warnings=%#v compose=%s env=%s", secret, result.Warnings, result.Compose, result.Env)
		}
	}
}

func TestConvertDockerRunValidationErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		cmd       string
		forbidden string
	}{
		{name: "empty", cmd: "   \n\t  "},
		{name: "comments only", cmd: "# just a comment\n# another\n"},
		{name: "not docker run", cmd: "docker ps -a"},
		{name: "non docker command", cmd: "kubectl run nginx --image=nginx"},
		{name: "unclosed quote", cmd: `docker run -e DB_PASSWORD="top-secret-unclosed nginx:1.27`, forbidden: "top-secret-unclosed"},
		{name: "trailing backslash", cmd: `docker run -d nginx:1.27 \`},
		{name: "missing flag value", cmd: `docker run -p`},
		{name: "missing image with secret", cmd: `docker run -d -e DB_PASSWORD=hidden-secret-val`, forbidden: "hidden-secret-val"},
		{name: "exceeds max config bytes", cmd: "docker run nginx " + strings.Repeat("a", MaxConfigBytes)},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := ConvertDockerRun(tc.cmd)
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if tc.forbidden != "" && strings.Contains(err.Error(), tc.forbidden) {
				t.Fatalf("error leaked secret %q: %v", tc.forbidden, err)
			}
		})
	}
}

func TestConvertDockerRunQuotesDollarSecretsInDotEnv(t *testing.T) {
	t.Parallel()
	cmd := strings.Join([]string{
		"docker run -d --name auth-app",
		`-e DB_PASSWORD='p@ss$word'`,
		`-e BCRYPT_SECRET='$2y$10$abcdef123456'`,
		`-e MIXED_TOKEN="it's \$100"`,
		"postgres:16",
	}, " ")

	result, err := ConvertDockerRun(cmd)
	if err != nil {
		t.Fatalf("ConvertDockerRun error: %v", err)
	}
	if !strings.Contains(result.Env, "DB_PASSWORD='p@ss$word'\n") {
		t.Fatalf("expected single-quoted DB_PASSWORD in .env, got:\n%s", result.Env)
	}
	if !strings.Contains(result.Env, "BCRYPT_SECRET='$2y$10$abcdef123456'\n") {
		t.Fatalf("expected single-quoted BCRYPT_SECRET in .env, got:\n%s", result.Env)
	}
	if !strings.Contains(result.Env, `MIXED_TOKEN="it's \$100"`+"\n") {
		t.Fatalf("expected escaped double-quoted MIXED_TOKEN in .env, got:\n%s", result.Env)
	}
	if strings.Contains(result.Compose, "p@ss$word") || strings.Contains(result.Compose, "$2y$10$abcdef123456") || strings.Contains(result.Compose, "it's $100") {
		t.Fatalf("compose leaked secret value:\n%s", result.Compose)
	}

	parsed := parseComposeEnvironment(result.Env)
	if parsed["DB_PASSWORD"] != "p@ss$word" || parsed["BCRYPT_SECRET"] != "$2y$10$abcdef123456" || parsed["MIXED_TOKEN"] != "it's $100" {
		t.Fatalf("parseComposeEnvironment round-trip mismatch: %#v", parsed)
	}
}

func TestConvertDockerRunAnonymousReadOnlyMountOmitsInvalidRoSuffix(t *testing.T) {
	t.Parallel()
	result, err := ConvertDockerRun(`docker run -d --name vol-app --mount type=volume,target=/data,readonly nginx:1.27`)
	if err != nil {
		t.Fatalf("ConvertDockerRun error: %v", err)
	}
	if strings.Contains(result.Compose, "/data:ro") {
		t.Fatalf("anonymous readonly mount must not emit invalid /data:ro:\n%s", result.Compose)
	}
	if !strings.Contains(result.Compose, "- /data\n") {
		t.Fatalf("expected anonymous volume /data in compose:\n%s", result.Compose)
	}
	if len(result.Warnings) == 0 {
		t.Fatalf("expected warning when readonly is omitted on anonymous --mount")
	}
	if _, _, err := ParseComposeDocument(result.Compose, result.AppID, "gen-1", ""); err != nil {
		t.Fatalf("ParseComposeDocument failed: %v", err)
	}
}

func TestConvertDockerRunCommentApostropheAndEscapedQuoteWithTrailingSpaces(t *testing.T) {
	t.Parallel()
	cmd := strings.Join([]string{
		"# Don't expose port directly",
		"docker run -d \\   ",
		"  --name comment-ok \\   ",
		`  -e GREETING=it\'s-fine \   `,
		"  -p 8080:80 \\   ",
		"  nginx:1.27",
	}, "\n")

	result, err := ConvertDockerRun(cmd)
	if err != nil {
		t.Fatalf("ConvertDockerRun error: %v", err)
	}
	if result.AppID != "comment-ok" {
		t.Fatalf("AppID=%q want comment-ok", result.AppID)
	}
	if !strings.Contains(result.Compose, "image: nginx:1.27") || !strings.Contains(result.Compose, "GREETING=it's-fine") {
		t.Fatalf("unexpected compose:\n%s", result.Compose)
	}
}
