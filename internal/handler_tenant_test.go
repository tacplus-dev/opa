package internal

import (
	"context"
	"strings"
	"sync"
	"testing"

	pb "github.com/tacplus-dev/opa/tacplus/types/services/opa"
	fsPb "github.com/tacplus-dev/opa/tacplus/types/sys/filesystem"
	opaPb "github.com/tacplus-dev/opa/tacplus/types/sys/opalib"
	userentitlements_pb "github.com/tacplus-dev/opa/tacplus/types/vservices/userentitlements"
)

// Config.tenant_entitlements_policies (opa#35) holds one entitlements policy per
// project namespace; EvalEntitlement dispatches on the caller's namespace and
// falls back to entitlements_policy (cluster root) when the namespace has none.
// The config callback used to ignore the list and evaluation always ran the
// root policy, so a tenant's policy was bypassed for root grants and namespace.

// entitlementsPolicyNamed is a policy whose result names itself in namespace,
// so a test can see which policy answered.
func entitlementsPolicyNamed(name string) *opaPb.OpaPolicy {
	return &opaPb.OpaPolicy{
		EntryPoint: EntitlementsEntryPoint,
		Bundle: &fsPb.Directory{
			Files: []*fsPb.File{{
				Name:    "main.rego",
				Content: []byte("package entitlements\n\neval := {\"namespace\": \"" + name + "\", \"token_entitlements\": {}}\n"),
			}},
		},
	}
}

func evalNamespace(t *testing.T, h *Handler, namespace string) string {
	t.Helper()
	resp, err := h.EvalEntitlement(context.Background(), nil, &userentitlements_pb.EntitlementEvalInput{Namespace: namespace})
	if err != nil {
		t.Fatalf("EvalEntitlement(%q): %v", namespace, err)
	}
	return resp.GetNamespace()
}

func TestTenantPolicyOverridesRoot(t *testing.T) {
	h := NewHandler()
	if err := h.UserentitlementsOpaEvalConfig(&pb.Config{
		EntitlementsPolicy: entitlementsPolicyNamed("/root"),
		TenantEntitlementsPolicies: []*pb.NamespaceEntitlementsPolicy{
			{Namespace: "/tenants/acme", Policy: entitlementsPolicyNamed("/tenant")},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if got := evalNamespace(t, h, "/tenants/acme"); got != "/tenant" {
		t.Fatalf("namespace = %q; want tenant policy result %q", got, "/tenant")
	}
}

// A tenant policy is evaluated even when no root policy is loaded: the root is
// the fallback, not a precondition.
func TestTenantPolicyWithoutRootPolicy(t *testing.T) {
	h := NewHandler()
	if err := h.UserentitlementsOpaEvalConfig(&pb.Config{
		TenantEntitlementsPolicies: []*pb.NamespaceEntitlementsPolicy{
			{Namespace: "/tenants/acme", Policy: entitlementsPolicyNamed("/tenant")},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if got := evalNamespace(t, h, "/tenants/acme"); got != "/tenant" {
		t.Fatalf("namespace = %q; want tenant policy result %q", got, "/tenant")
	}
	// Any other namespace has no policy at all: fail, never borrow the tenant's.
	if _, err := h.EvalEntitlement(context.Background(), nil, &userentitlements_pb.EntitlementEvalInput{Namespace: "/tenants/other"}); err == nil {
		t.Fatal("EvalEntitlement for a namespace with no tenant policy and no root policy succeeded; want an error")
	}
}

// The namespace match is exact, on the full path the contract names: a
// namespace with no entry of its own -- another tenant, the cluster root, a
// path below or a near-miss spelling of a configured tenant -- gets the root
// policy.
func TestUnmatchedNamespaceFallsBackToRoot(t *testing.T) {
	h := NewHandler()
	if err := h.UserentitlementsOpaEvalConfig(&pb.Config{
		EntitlementsPolicy: entitlementsPolicyNamed("/root"),
		TenantEntitlementsPolicies: []*pb.NamespaceEntitlementsPolicy{
			{Namespace: "/tenants/acme", Policy: entitlementsPolicyNamed("/tenant")},
		},
	}); err != nil {
		t.Fatal(err)
	}
	for _, ns := range []string{"", "/", "/tenants/other", "/tenants/acme/proj-a", "/tenants/acme/", "/tenants/acmecorp", "/tenants"} {
		if got := evalNamespace(t, h, ns); got != "/root" {
			t.Errorf("namespace %q evaluated to %q; want the root policy's %q", ns, got, "/root")
		}
	}
}

// Each push carries the whole list: a tenant dropped from it is dropped from
// the handler, and its callers go back to the root policy.
func TestTenantPolicyRemovedByLaterConfig(t *testing.T) {
	h := NewHandler()
	if err := h.UserentitlementsOpaEvalConfig(&pb.Config{
		EntitlementsPolicy: entitlementsPolicyNamed("/root"),
		TenantEntitlementsPolicies: []*pb.NamespaceEntitlementsPolicy{
			{Namespace: "/tenants/acme", Policy: entitlementsPolicyNamed("/tenant")},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.UserentitlementsOpaEvalConfig(&pb.Config{EntitlementsPolicy: entitlementsPolicyNamed("/root")}); err != nil {
		t.Fatal(err)
	}
	if got := evalNamespace(t, h, "/tenants/acme"); got != "/root" {
		t.Fatalf("namespace = %q after the tenant left the config; want %q", got, "/root")
	}
}

// A tenant policy that cannot be loaded is reported exactly as a bad root
// policy is -- the callback returns the error -- and the push is refused whole:
// the root and tenant policies loaded before it stay in force.
func TestTenantPolicyFailingToCompileIsReported(t *testing.T) {
	broken := &opaPb.OpaPolicy{
		EntryPoint: EntitlementsEntryPoint,
		Bundle: &fsPb.Directory{
			Files: []*fsPb.File{{Name: "main.rego", Content: []byte("package entitlements\n\neval := {\n")}},
		},
	}
	cases := []struct {
		name    string
		tenants []*pb.NamespaceEntitlementsPolicy
		want    []string
	}{{
		name:    "rego does not compile",
		tenants: []*pb.NamespaceEntitlementsPolicy{{Namespace: "/tenants/acme", Policy: broken}},
		want:    []string{"/tenants/acme"},
	}, {
		name: "wrong entry point",
		tenants: []*pb.NamespaceEntitlementsPolicy{
			{Namespace: "/tenants/acme", Policy: entitlementsPolicyReturning(ProxyPolicyEntryPoint, "KERNEL_ANY")},
		},
		want: []string{"/tenants/acme", ProxyPolicyEntryPoint},
	}, {
		name: "duplicate namespace",
		tenants: []*pb.NamespaceEntitlementsPolicy{
			{Namespace: "/tenants/acme", Policy: entitlementsPolicyNamed("/tenant-1")},
			{Namespace: "/tenants/acme", Policy: entitlementsPolicyNamed("/tenant-2")},
		},
		want: []string{"/tenants/acme", "more than once"},
	}, {
		name:    "empty namespace",
		tenants: []*pb.NamespaceEntitlementsPolicy{{Namespace: "", Policy: entitlementsPolicyNamed("/tenant")}},
		want:    []string{"namespace"},
	}}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler()
			if err := h.UserentitlementsOpaEvalConfig(&pb.Config{
				EntitlementsPolicy: entitlementsPolicyNamed("/root"),
				TenantEntitlementsPolicies: []*pb.NamespaceEntitlementsPolicy{
					{Namespace: "/tenants/acme", Policy: entitlementsPolicyNamed("/tenant")},
				},
			}); err != nil {
				t.Fatal(err)
			}

			err := h.UserentitlementsOpaEvalConfig(&pb.Config{
				EntitlementsPolicy:         entitlementsPolicyNamed("/root-2"),
				TenantEntitlementsPolicies: tc.tenants,
			})
			if err == nil {
				t.Fatal("config with a tenant policy that cannot be loaded was accepted; want an error")
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}

			// Nothing from the refused push took effect, the root included.
			if got := evalNamespace(t, h, "/tenants/acme"); got != "/tenant" {
				t.Errorf("tenant namespace = %q after a refused push; want %q (the policy before it)", got, "/tenant")
			}
			if got := evalNamespace(t, h, "/tenants/other"); got != "/root" {
				t.Errorf("root fallback = %q after a refused push; want %q (the policy before it)", got, "/root")
			}
		})
	}
}

// An entry with no policy is the contract's "absent": the namespace is served
// by the root policy, and the push is not refused for it.
func TestTenantEntryWithoutPolicyFallsBackToRoot(t *testing.T) {
	h := NewHandler()
	if err := h.UserentitlementsOpaEvalConfig(&pb.Config{
		EntitlementsPolicy: entitlementsPolicyNamed("/root"),
		TenantEntitlementsPolicies: []*pb.NamespaceEntitlementsPolicy{
			{Namespace: "/tenants/acme"},
			{Namespace: "/tenants/beta", Policy: entitlementsPolicyNamed("/beta")},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if got := evalNamespace(t, h, "/tenants/acme"); got != "/root" {
		t.Errorf("namespace = %q; want the root policy's %q", got, "/root")
	}
	if got := evalNamespace(t, h, "/tenants/beta"); got != "/beta" {
		t.Errorf("namespace = %q; want the tenant policy's %q", got, "/beta")
	}
}

// Config pushes replace the tenant map while evaluations read it; both go
// through the handler's mutex, as the root evaluator always has (run with -race).
func TestTenantPoliciesReplacedWhileEvaluating(t *testing.T) {
	h := NewHandler()
	cfg := &pb.Config{
		EntitlementsPolicy: entitlementsPolicyNamed("/root"),
		TenantEntitlementsPolicies: []*pb.NamespaceEntitlementsPolicy{
			{Namespace: "/tenants/acme", Policy: entitlementsPolicyNamed("/tenant")},
		},
	}
	if err := h.UserentitlementsOpaEvalConfig(cfg); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				resp, err := h.EvalEntitlement(context.Background(), nil, &userentitlements_pb.EntitlementEvalInput{Namespace: "/tenants/acme"})
				if err != nil {
					t.Errorf("EvalEntitlement: %v", err)
					return
				}
				if got := resp.GetNamespace(); got != "/tenant" {
					t.Errorf("namespace = %q during reloads; want %q", got, "/tenant")
					return
				}
			}
		}()
	}
	for j := 0; j < 10; j++ {
		if err := h.UserentitlementsOpaEvalConfig(cfg); err != nil {
			t.Errorf("reload: %v", err)
		}
	}
	wg.Wait()
}
