package codesamples

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sumup/sumup-cli/internal/apicommands"
	"github.com/sumup/sumup-cli/internal/commands"
	"github.com/sumup/sumup-cli/internal/openapi"
)

func TestGenerate(t *testing.T) {
	t.Parallel()

	catalog, err := Generate("v1.2.3", "")

	require.NoError(t, err)
	assert.Equal(t, 1, catalog.SchemaVersion)
	assert.Equal(t, "bash", catalog.Language)
	assert.Equal(t, SDK{Module: "github.com/sumup/sumup-cli", Version: "v1.2.3"}, catalog.SDK)
	assert.Equal(t, apicommands.CatalogOpenAPIVersion, catalog.OpenAPIVersion)
	assert.Greater(t, len(catalog.Samples), len(apicommands.Operations))
	assert.True(t, slices.IsSortedFunc(catalog.Samples, func(a, b Sample) int {
		return strings.Compare(a.ID, b.ID)
	}))

	seen := make(map[string]struct{}, len(catalog.Samples))
	for _, sample := range catalog.Samples {
		wantID := sample.OperationID
		if sample.Example != "" {
			wantID += "." + sample.Example
		}
		assert.Equal(t, wantID, sample.ID)
		assert.NotEmpty(t, sample.HTTPMethod)
		assert.NotEmpty(t, sample.Path)
		assert.NotContains(t, sample.Source, "<")
		if _, ok := seen[sample.ID]; ok {
			t.Errorf("duplicate sample ID %q", sample.ID)
		}
		seen[sample.ID] = struct{}{}

	}

	createCheckout := sampleByID(t, catalog.Samples, "CreateCheckout.Checkout")
	assert.Equal(t, "Checkout", createCheckout.Example)
	assert.NotContains(t, createCheckout.Source, "--body")
	assert.Contains(t, createCheckout.Source, "--amount '10.1'")
	assert.Contains(t, createCheckout.Source, "--checkout-reference 'f00a8f74-b05d-4605-bd73-2a901bae5802'")
	assert.Contains(t, createCheckout.Source, "--merchant-code 'MH4H92C7'")
	assert.Contains(t, createCheckout.Source, "--valid-until '2030-12-31T23:59:59Z'")
	hosted := sampleByID(t, catalog.Samples, "CreateCheckout.HostedCheckout")
	assert.Contains(t, hosted.Source, "--body ")
	assert.Contains(t, hosted.Source, `"hosted_checkout":{"enabled":true}`)
	assert.NotContains(t, hosted.Source, "--amount")
	assert.Contains(t, sampleByID(t, catalog.Samples, "GetPerson").Source, "sumup merchants persons get 'pers_5AKFHN2KSK8D3TS79DJE3P3A2Z'")
	assert.Contains(t, sampleByID(t, catalog.Samples, "UpdateCheckout").Source, "--description 'Updated purchase'")
	assert.Contains(t, sampleByID(t, catalog.Samples, "CreateReaderCheckout").Source, "sumup readers checkout create")
	assert.Contains(t, sampleByID(t, catalog.Samples, "CreateGoReaderCheckout").Source, "sumup readers create-go-checkout")
	assert.Contains(t, sampleByID(t, catalog.Samples, "CreateMerchantMember").Source, "sumup members create")
	assert.NotContains(t, sampleByID(t, catalog.Samples, "CreateMerchantMember").Source, "members invite")
	assert.Contains(t, sampleByID(t, catalog.Samples, "UpdateMerchantMember").Source, "--roles 'role_manager'")
	assert.Equal(t, "# not supported", sampleByID(t, catalog.Samples, "ProcessCheckout.ProcessToken").Source)
	assert.Contains(t, sampleByID(t, catalog.Samples, "CreateMerchantToken").Source, "--actions 'checkout'")
	assert.Contains(t, sampleByID(t, catalog.Samples, "UpdateReaderSettings").Source, `"menu_lock":{"enabled":true`)
	assert.Contains(t, sampleByID(t, catalog.Samples, "GetTransactionV2.1").Source, "--id ")

	encodedSample, err := json.Marshal(sampleByID(t, catalog.Samples, "CreateCheckout.Checkout"))
	require.NoError(t, err)
	assert.Contains(t, string(encodedSample), `"sample":`)
	assert.NotContains(t, string(encodedSample), `"source":`)
}

func TestGenerateWithSpecIncludesFullAndPartialRefunds(t *testing.T) {
	t.Parallel()

	raw, err := openapi.Read("")
	require.NoError(t, err)
	var spec map[string]any
	require.NoError(t, json.Unmarshal(raw, &spec))
	spec["info"].(map[string]any)["version"] = "examples-preview"
	media := spec["paths"].(map[string]any)["/v1.0/merchants/{merchant_code}/payments/{transaction_id}/refunds"].(map[string]any)["post"].(map[string]any)["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)
	delete(media, "example")
	media["examples"] = map[string]*namedExample{
		"FullRefund":    {Value: json.RawMessage(`{}`)},
		"PartialRefund": {Value: json.RawMessage(`{"amount":2442}`)},
	}
	encoded, err := json.Marshal(spec)
	require.NoError(t, err)
	filename := filepath.Join(t.TempDir(), "openapi.json")
	require.NoError(t, os.WriteFile(filename, encoded, 0o600))

	catalog, err := Generate("v1.2.3", filename)

	require.NoError(t, err)
	full := sampleByID(t, catalog.Samples, "RefundTransaction.FullRefund")
	partial := sampleByID(t, catalog.Samples, "RefundTransaction.PartialRefund")
	assert.NotContains(t, full.Source, "--body")
	assert.Contains(t, full.Source, "--force")
	assert.Contains(t, partial.Source, "--amount '2442'")
	assert.Contains(t, partial.Source, "--force")
	assert.Equal(t, "examples-preview", catalog.OpenAPIVersion)
	assert.Equal(t, "FullRefund", full.Example)
	assert.Equal(t, "PartialRefund", partial.Example)
}

func TestBodyFlags(t *testing.T) {
	t.Parallel()
	fields := []apicommands.Parameter{
		{Name: "enabled", Type: "boolean"},
		{Name: "roles", Type: "array", ItemType: "string"},
	}
	flags := bodyFlags(fields, map[string]any{"enabled": false, "roles": []any{"viewer", "editor"}})
	assert.Equal(t, []sampleFlag{{"--enabled=false"}, {"--roles", "viewer"}, {"--roles", "editor"}}, flags)

	// Omitting an explicit null or an empty list would change an update.
	assert.Nil(t, bodyFlags(fields, map[string]any{"enabled": nil, "roles": []any{"viewer"}}))
	assert.Nil(t, bodyFlags(fields, map[string]any{"enabled": false, "roles": []any{}}))
}

func TestGenerateDeterministic(t *testing.T) {
	t.Parallel()

	first, err := Generate("v1.2.3", "")
	require.NoError(t, err)
	second, err := Generate("v1.2.3", "")
	require.NoError(t, err)

	firstJSON, err := json.Marshal(first)
	require.NoError(t, err)
	secondJSON, err := json.Marshal(second)
	require.NoError(t, err)
	assert.True(t, bytes.Equal(firstJSON, secondJSON))
}

func TestGenerateRequiresVersion(t *testing.T) {
	t.Parallel()

	_, err := Generate("  ", "")

	require.EqualError(t, err, "cli version is required")
}

func TestGeneratedSamplesRunOffline(t *testing.T) {
	t.Parallel()

	catalog, err := Generate("v1.2.3", "")
	require.NoError(t, err)
	for _, sample := range catalog.Samples {
		if sample.Source == unsupportedSample {
			continue
		}
		t.Run(sample.ID, func(t *testing.T) {
			t.Parallel()

			// Parse the published shell source by substituting a function that reports its arguments.
			command := exec.CommandContext(t.Context(), "sh", "-c", `sumup() { printf '%s\000' "$@"; }`+"\n"+sample.Source)
			output, err := command.Output()
			require.NoError(t, err)

			args := []string{"sumup", "--base-url", "https://api.test"}
			args = append(args, strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00")...)
			args = append(args, "--dry-run")
			var stdout, stderr bytes.Buffer
			exitCode := commands.Run(t.Context(), args, strings.NewReader(""), &stdout, &stderr)
			require.Zero(t, exitCode, "%s\n%s", sample.Source, stderr.String())

			var preview struct {
				Method string `json:"method"`
				URL    string `json:"url"`
			}
			require.NoError(t, json.Unmarshal(stdout.Bytes(), &preview))
			assert.Equal(t, sample.HTTPMethod, preview.Method)
			assert.Contains(t, preview.URL, "https://api.test/")
			assert.NotContains(t, preview.URL, "{")
			assert.Empty(t, stderr.String())
		})
	}
}

func TestShellQuotePreservesLiteralPayload(t *testing.T) {
	t.Parallel()

	value := `{"text":"It's $(printf expanded) and $USER","enabled":false}`
	command := exec.CommandContext(t.Context(), "sh", "-c", "printf %s "+shellQuote(value))
	result, err := command.Output()
	require.NoError(t, err)
	assert.Equal(t, value, string(result))
}

func TestCommandForOperationRejectsDuplicates(t *testing.T) {
	t.Parallel()

	_, err := commandForOperation("ExampleOperation", []boundCommand{{path: "examples first"}, {path: "examples second"}})

	require.EqualError(t, err, `OpenAPI operation "ExampleOperation" has multiple CLI commands (examples first, examples second)`)
}

func sampleByID(t *testing.T, samples []Sample, id string) Sample {
	t.Helper()
	for _, sample := range samples {
		if sample.ID == id {
			return sample
		}
	}
	t.Fatalf("sample %q not found", id)
	return Sample{}
}
