package internal

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	structpb "google.golang.org/protobuf/types/known/structpb"

	"github.com/tacplus-dev/opa/tacplus/chassis/logger"
	fsPb "github.com/tacplus-dev/opa/tacplus/types/sys/filesystem"
	opaPb "github.com/tacplus-dev/opa/tacplus/types/sys/opalib"
	proxypolicy_pb "github.com/tacplus-dev/opa/tacplus/types/vservices/proxypolicy"
	userentitlements_pb "github.com/tacplus-dev/opa/tacplus/types/vservices/userentitlements"
)

// EvalEntitlement is handed the caller's IDP claims -- sub, email, groups --
// and used to log the whole input map with zap.Any at INFO. The chassis logger
// this service runs on redacts CREDENTIALS at the sink (authorization, cookie,
// *-token, *-secret, Bearer) and nothing else, so identity claims were written
// to the log sink in the clear on every entitlement evaluation.
//
// The capture below is the production log path: the same JSON encoder, with the
// encoded bytes then passed through logger.RedactCredentials -- which is what
// the chassis's redactingWriter applies to every byte the encoder emits. Any
// claim value that survives that call is a value that reaches the real sink.
func TestEvalEntitlementDoesNotLogClaimValues(t *testing.T) {
	const (
		sub   = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
		email = "joeuser@drpepper.example.com"
		group = "drpepper-admins"
	)

	h := NewHandler()
	if err := h.loadPolicy(&opaPb.OpaPolicy{
		EntryPoint: EntitlementsEntryPoint,
		Bundle: &fsPb.Directory{
			Files: []*fsPb.File{{
				Name: "main.rego",
				Content: []byte(`package entitlements

eval := {"token_entitlements": {"grants": ["ECHO_RPCS_ANY"]}}
`),
			}},
		},
	}, EntitlementsEntryPoint); err != nil {
		t.Fatalf("loadPolicy: %v", err)
	}

	claims, err := structpb.NewStruct(map[string]any{
		"sub":    sub,
		"email":  email,
		"groups": []any{group},
	})
	if err != nil {
		t.Fatalf("structpb.NewStruct: %v", err)
	}

	var buf bytes.Buffer
	restore := zap.ReplaceGlobals(zap.New(zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.AddSync(&buf),
		zapcore.InfoLevel,
	)))

	_, err = h.EvalEntitlement(context.Background(), nil, &userentitlements_pb.EntitlementEvalInput{
		Claims:    claims,
		Namespace: "/tenants/drpepper",
	})
	restore()
	if err != nil {
		t.Fatalf("EvalEntitlement: %v", err)
	}

	out := logger.RedactCredentials(buf.String())

	for name, value := range map[string]string{"sub": sub, "email": email, "groups": group} {
		if strings.Contains(out, value) {
			t.Errorf("SECURITY: %s claim value %q reached the log sink:\n%s", name, value, out)
		}
	}

	// The log line has to stay useful: which claims the IDP sent, and the
	// tenant the policy ran for, are the diagnostics -- the values are not.
	for _, want := range []string{`"claim_keys":["email","groups","sub"]`, `"namespace":"/tenants/drpepper"`} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %s in log output:\n%s", want, out)
		}
	}
}

// The policy RESULT is no safer to log than the claims (opa#36): a policy may
// copy a claim into it -- an email as the default project, a subject into the
// namespace or a grant -- and EvalEntitlement logged the whole result, and the
// normalized grants, at INFO. Only the result's shape (its keys, the grant
// count) and the request's namespace and trace id are logged at INFO.
func TestPolicyResultDoesNotLogClaimValues(t *testing.T) {
	const email = "private@example.com"

	h := NewHandler()
	if err := h.LoadBootstrapPolicy(&opaPb.OpaPolicy{
		EntryPoint: EntitlementsEntryPoint,
		Bundle: &fsPb.Directory{
			Files: []*fsPb.File{{
				Name: "main.rego",
				Content: []byte(`package entitlements

eval := {
	"namespace":           concat("/users/", [input.claims.email]),
	"authorized_projects": [input.claims.email],
	"default_project":     input.claims.email,
	"token_entitlements":  {"grants": ["ECHO_RPCS_ANY", input.claims.email], "data_grants": [input.claims.email], "azp": [input.claims.email]},
}
`),
			}},
		},
	}, EntitlementsEntryPoint); err != nil {
		t.Fatal(err)
	}
	claims, err := structpb.NewStruct(map[string]any{"email": email})
	if err != nil {
		t.Fatal(err)
	}

	capture := func(level zapcore.Level) string {
		var buf bytes.Buffer
		restore := zap.ReplaceGlobals(zap.New(zapcore.NewCore(
			zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
			zapcore.AddSync(&buf),
			level,
		)))
		defer restore()
		if _, err := h.EvalEntitlement(context.Background(), nil, &userentitlements_pb.EntitlementEvalInput{
			Claims:    claims,
			Namespace: "/tenants/drpepper",
			TraceId:   "trace-0123456789abcdefghij",
		}); err != nil {
			t.Fatal(err)
		}
		return logger.RedactCredentials(buf.String())
	}

	out := capture(zapcore.InfoLevel)
	if strings.Contains(out, email) {
		t.Fatalf("claim value reached the log sink: %s", out)
	}
	// What operations need is still there.
	for _, want := range []string{
		`"result_keys":["authorized_projects","default_project","namespace","token_entitlements"]`,
		`"grant_count":2`,
		`"namespace":"/tenants/drpepper"`,
		`"trace_id":"trace-0123456789abcdefghij"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %s in log output:\n%s", want, out)
		}
	}

	// The whole result is for DEBUG only.
	if out := capture(zapcore.DebugLevel); !strings.Contains(out, email) {
		t.Errorf("the full policy result is not logged at DEBUG:\n%s", out)
	}
}

// The proxy policy's result is the same kind of value (opa#36): url and reason
// are the policy's to write, and a policy that puts the caller's email into
// either -- a per-user upstream, a "denied for <email>" reason -- put it in the
// INFO line. INFO says whether each was set; the values are DEBUG only.
func TestProxyPolicyResultDoesNotLogClaimValues(t *testing.T) {
	const email = "private@example.com"

	h := loadProxyPolicy(t, `package proxypolicy

eval := {
	"allow":  false,
	"url":    concat("", ["https://upstream.example/", input.claims.email]),
	"reason": concat(" ", ["denied for", input.claims.email]),
}
`)
	claims, err := structpb.NewStruct(map[string]any{"email": email})
	if err != nil {
		t.Fatal(err)
	}

	capture := func(level zapcore.Level) string {
		var buf bytes.Buffer
		restore := zap.ReplaceGlobals(zap.New(zapcore.NewCore(
			zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
			zapcore.AddSync(&buf),
			level,
		)))
		defer restore()
		if _, err := h.EvalProxyPolicy(context.Background(), nil, &proxypolicy_pb.ProxyPolicyEvalInput{
			Claims:  claims,
			TraceId: "trace-0123456789abcdefghij",
		}); err != nil {
			t.Fatal(err)
		}
		return logger.RedactCredentials(buf.String())
	}

	out := capture(zapcore.InfoLevel)
	if strings.Contains(out, email) {
		t.Fatalf("claim value reached the log sink: %s", out)
	}
	for _, want := range []string{`"allow":false`, `"has_url":true`, `"has_reason":true`, `"trace_id":"trace-0123456789abcdefghij"`} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %s in log output:\n%s", want, out)
		}
	}

	if out := capture(zapcore.DebugLevel); !strings.Contains(out, email) {
		t.Errorf("the proxy policy's url and reason are not logged at DEBUG:\n%s", out)
	}
}
