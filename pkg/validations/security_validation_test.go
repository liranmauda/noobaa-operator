package validations

import (
	"testing"

	nbv1 "github.com/noobaa/noobaa-operator/v5/pkg/apis/noobaa/v1alpha1"
	"k8s.io/apimachinery/pkg/util/validation"
)

// TestValidateNSFSAccountConfig_RootUID verifies that UID=0 is rejected.
func TestValidateNSFSAccountConfig_RootUID(t *testing.T) {
	cfg := `{"uid": 0, "gid": 1000}`
	err := ValidateNSFSAccountConfig(cfg, "my-bucketclass")
	if err == nil {
		t.Fatal("expected error for root UID 0, got nil")
	}
	if want := "root UID or GID (0)"; !containsStr(err.Error(), want) {
		t.Fatalf("expected error to contain %q, got: %s", want, err.Error())
	}
}

// TestValidateNSFSAccountConfig_RootGID verifies that GID=0 is rejected.
func TestValidateNSFSAccountConfig_RootGID(t *testing.T) {
	cfg := `{"uid": 1000, "gid": 0}`
	err := ValidateNSFSAccountConfig(cfg, "my-bucketclass")
	if err == nil {
		t.Fatal("expected error for root GID 0, got nil")
	}
	if want := "root UID or GID (0)"; !containsStr(err.Error(), want) {
		t.Fatalf("expected error to contain %q, got: %s", want, err.Error())
	}
}

// TestValidateNSFSAccountConfig_RootDistinguishedName verifies that distinguished name "root" is rejected.
func TestValidateNSFSAccountConfig_RootDistinguishedName(t *testing.T) {
	cfg := `{"distinguished_name": "root"}`
	err := ValidateNSFSAccountConfig(cfg, "my-bucketclass")
	if err == nil {
		t.Fatal("expected error for distinguished name root, got nil")
	}
	if want := "distinguished name"; !containsStr(err.Error(), want) {
		t.Fatalf("expected error to contain %q, got: %s", want, err.Error())
	}
}

// TestValidateNSFSAccountConfig_ValidDistinguishedName verifies that a non-root name passes.
func TestValidateNSFSAccountConfig_ValidDistinguishedName(t *testing.T) {
	cfg := `{"distinguished_name": "nsfsuser"}`
	err := ValidateNSFSAccountConfig(cfg, "my-bucketclass")
	if err != nil {
		t.Fatalf("unexpected error for non-root distinguished name: %v", err)
	}
}

// TestValidateNSFSAccountConfig_ValidNonRoot verifies that non-root UID/GID passes.
func TestValidateNSFSAccountConfig_ValidNonRoot(t *testing.T) {
	cfg := `{"uid": 1000, "gid": 1000}`
	err := ValidateNSFSAccountConfig(cfg, "my-bucketclass")
	if err != nil {
		t.Fatalf("unexpected error for valid non-root UID/GID: %v", err)
	}
}

// TestValidateNSFSAccountConfig_Empty verifies that an empty config passes.
func TestValidateNSFSAccountConfig_Empty(t *testing.T) {
	err := ValidateNSFSAccountConfig("", "my-bucketclass")
	if err != nil {
		t.Fatalf("unexpected error for empty config: %v", err)
	}
}

// TestValidateAdditionalConfigPath_Empty allows empty path.
func TestValidateAdditionalConfigPath_Empty(t *testing.T) {
	if err := ValidateAdditionalConfigPath(""); err != nil {
		t.Fatalf("unexpected error for empty path: %v", err)
	}
}

// TestValidateAdditionalConfigPath_ValidAbsolute allows a clean absolute path and a trailing slash.
func TestValidateAdditionalConfigPath_ValidAbsolute(t *testing.T) {
	for _, p := range []string{"/data/bucket", "/a/b/c", "/mnt/nsfs", "/mnt/nsfs/", "/nsfs/"} {
		if err := ValidateAdditionalConfigPath(p); err != nil {
			t.Fatalf("unexpected error for valid path %q: %v", p, err)
		}
	}
}

// TestValidateAdditionalConfigPath_RelativeAllowed allows a relative inner directory.
func TestValidateAdditionalConfigPath_RelativeAllowed(t *testing.T) {
	for _, p := range []string{"data/bucket", "relative", "my-data-path", "./relative"} {
		if err := ValidateAdditionalConfigPath(p); err != nil {
			t.Fatalf("unexpected error for relative path %q: %v", p, err)
		}
	}
}

// TestValidateAdditionalConfigPath_RootRejected rejects the filesystem root.
func TestValidateAdditionalConfigPath_RootRejected(t *testing.T) {
	for _, p := range []string{"/", "//", "/."} {
		err := ValidateAdditionalConfigPath(p)
		if err == nil {
			t.Fatalf("expected error for filesystem root %q, got nil", p)
		}
		if want := "filesystem root"; !containsStr(err.Error(), want) {
			t.Fatalf("path %q: expected %q in error, got: %s", p, want, err.Error())
		}
	}
}

// TestValidateAdditionalConfigPath_TraversalRejected rejects paths with ".." components.
func TestValidateAdditionalConfigPath_TraversalRejected(t *testing.T) {
	for _, p := range []string{
		"/data/../etc/passwd",
		"/../../root",
		"/valid/../../../secret",
		"../etc",
		"foo/../../secret",
		"..",
	} {
		err := ValidateAdditionalConfigPath(p)
		if err == nil {
			t.Fatalf("expected error for traversal path %q, got nil", p)
		}
		if want := ".."; !containsStr(err.Error(), want) {
			t.Fatalf("path %q: expected %q in error, got: %s", p, want, err.Error())
		}
	}
}

// TestValidateAdditionalConfigPath_BackslashAllowed accepts a backslash in a directory name.
func TestValidateAdditionalConfigPath_BackslashAllowed(t *testing.T) {
	if err := ValidateAdditionalConfigPath(`my\dir`); err != nil {
		t.Fatalf("unexpected error for backslash path: %v", err)
	}
}

// TestParseAllowlistStores keeps kind-qualified names and ignores a bare name.
func TestParseAllowlistStores(t *testing.T) {
	got := ParseAllowlistStores(" backingstore/backingstore-a, namespacestore/nss1 ,backingstore/backingstore-a, true, aws-east")
	if len(got) != 2 {
		t.Fatalf("got %d names, want 2: %#v", len(got), got)
	}
	if _, ok := got["backingstore/backingstore-a"]; !ok {
		t.Fatalf("missing backingstore/backingstore-a: %#v", got)
	}
	if _, ok := got["namespacestore/nss1"]; !ok {
		t.Fatalf("missing namespacestore/nss1: %#v", got)
	}
	literal := ParseAllowlistStores("backingstore/true")
	if _, ok := literal["backingstore/true"]; !ok || len(literal) != 1 {
		t.Fatalf("backingstore/true should be one store, got %#v", literal)
	}
}

// TestValidateReferencedStoresAllowlisted rejects a store the entry does not name.
func TestValidateReferencedStoresAllowlisted(t *testing.T) {
	bc := &nbv1.BucketClass{}
	bc.Name = "shared-bc"
	bc.Namespace = "tenant-a"
	bc.Spec.PlacementPolicy = &nbv1.PlacementPolicy{
		Tiers: []nbv1.Tier{{
			BackingStores: []string{"backingstore-a", "tenant-b-dedicated-store"},
		}},
	}
	allowed := ParseAllowlistStores("backingstore/backingstore-a")
	err := validateReferencedStoresAllowlisted(bc, allowed, "noobaa")
	if err == nil {
		t.Fatal("expected error for a store that is not allowlisted")
	}
	if want := "tenant-b-dedicated-store"; !containsStr(err.Error(), want) {
		t.Fatalf("expected %q in error, got: %s", want, err.Error())
	}
}

// TestValidateReferencedStoresAllowlistedArchive includes deepArchiveResource.
func TestValidateReferencedStoresAllowlistedArchive(t *testing.T) {
	bc := &nbv1.BucketClass{}
	bc.Name = "shared-bc"
	bc.Namespace = "tenant-a"
	bc.Spec.ArchivePolicy = &nbv1.ArchivePolicy{DeepArchiveResource: "archive-store"}
	err := validateReferencedStoresAllowlisted(bc, ParseAllowlistStores("backingstore/backingstore-a"), "noobaa")
	if err == nil {
		t.Fatal("expected error for an archive store that is not allowlisted")
	}
	if want := "archive-store"; !containsStr(err.Error(), want) {
		t.Fatalf("expected %q in error, got: %s", want, err.Error())
	}
	if err := validateReferencedStoresAllowlisted(bc, ParseAllowlistStores("backingstore/archive-store"), "noobaa"); err == nil {
		t.Fatal("expected error when the archive store is allowlisted as a BackingStore")
	}
	if err := validateReferencedStoresAllowlisted(bc, ParseAllowlistStores("namespacestore/archive-store"), "noobaa"); err != nil {
		t.Fatal(err)
	}
}

// TestValidateReferencedStoresAllowlistedKind does not treat a NamespaceStore entry as a BackingStore.
func TestValidateReferencedStoresAllowlistedKind(t *testing.T) {
	bc := &nbv1.BucketClass{}
	bc.Name = "shared-bc"
	bc.Namespace = "tenant-a"
	bc.Spec.PlacementPolicy = &nbv1.PlacementPolicy{
		Tiers: []nbv1.Tier{{BackingStores: []string{"aws-east"}}},
	}
	err := validateReferencedStoresAllowlisted(bc, ParseAllowlistStores("namespacestore/aws-east"), "noobaa")
	if err == nil {
		t.Fatal("expected error when only a NamespaceStore of the same name is allowlisted")
	}
	if err := validateReferencedStoresAllowlisted(bc, ParseAllowlistStores("backingstore/aws-east"), "noobaa"); err != nil {
		t.Fatal(err)
	}
}

// TestAllowlistDataKeyIsConfigMapKey accepts an underscore key and rejects a slash key.
func TestAllowlistDataKeyIsConfigMapKey(t *testing.T) {
	key := allowlistDataKey("app-namespace", "bc")
	if errs := validation.IsConfigMapKey(key); len(errs) != 0 {
		t.Fatalf("key %q: %v", key, errs)
	}
	if errs := validation.IsConfigMapKey("app-namespace/bc"); len(errs) == 0 {
		t.Fatal("a slash key must be an invalid ConfigMap key")
	}
}

// TestAllowlistBucketClasses reads namespace and name from data keys.
func TestAllowlistBucketClasses(t *testing.T) {
	got := AllowlistBucketClasses(map[string]string{
		"tenant-a_shared-bc": "backingstore/backingstore-a",
		"not-a-key":          "x",
		"tenant-a/shared-bc": "x",
	})
	if len(got) != 1 || got[0].Namespace != "tenant-a" || got[0].Name != "shared-bc" {
		t.Fatalf("got %#v", got)
	}
}

// TestStoreNamespaceForBucketClassSameNamespace does not consult the allowlist.
func TestStoreNamespaceForBucketClassSameNamespace(t *testing.T) {
	bc := &nbv1.BucketClass{}
	bc.Name = "bc"
	bc.Namespace = "noobaa"
	got, err := StoreNamespaceForBucketClass(bc, "noobaa")
	if err != nil {
		t.Fatal(err)
	}
	if got != "noobaa" {
		t.Fatalf("got %q, want noobaa", got)
	}
}

// containsStr is a small helper to avoid importing "strings" in this test file.
func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		func() bool {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}())
}
