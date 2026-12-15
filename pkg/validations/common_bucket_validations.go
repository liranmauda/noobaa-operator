package validations

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"

	nbv1 "github.com/noobaa/noobaa-operator/v5/pkg/apis/noobaa/v1alpha1"
	"github.com/noobaa/noobaa-operator/v5/pkg/nb"
	"github.com/noobaa/noobaa-operator/v5/pkg/system"
	"github.com/noobaa/noobaa-operator/v5/pkg/util"
)

var linuxUsernameRegex = regexp.MustCompile(`^[^-:\s][^\s:]{0,30}[^-:\s]$`)

// ValidateNSFSAccountConfig validates that the provided NSFS config is valid
func ValidateNSFSAccountConfig(NSFSConfig string, bucketclass string) error {
	log := util.Logger()

	if NSFSConfig == "" {
		return nil
	}

	var configObj nbv1.AccountNsfsConfig

	err := json.Unmarshal([]byte(NSFSConfig), &configObj)
	if err != nil {
		return fmt.Errorf("failed to parse NSFS account config %q: %v", NSFSConfig, err)
	}

	log.Infof("Validating NSFS config: %+v", NSFSConfig)
	if bucketclass == "" {
		return fmt.Errorf("a bucketclass backed by an NSFS namespacestore is required for NSFS account config usage")
	}
	// Check if no UID, GID or distinguished name were provided
	if configObj.UID == nil && configObj.GID == nil && configObj.DistinguishedName == "" {
		return fmt.Errorf("UID and GID, or DistinguishedName must be provided")
	}
	// Check UID/GID cases only in case they're defined
	if configObj.UID != nil || configObj.GID != nil {
		// Check whether only UID or only GID were provided
		if *configObj.UID < 0 || *configObj.GID < 0 {
			return fmt.Errorf("UID and GID must be positive integers")
			// Check whether a distinguished name was provided alongside UID or GID
		} else if configObj.DistinguishedName != "" && (*configObj.GID > -1 || *configObj.UID > -1) {
			return fmt.Errorf(`NSFS account config cannot include both distinguished name and UID/GID`)
		}
		// Security: forbid root UID (0) and root GID (0) to prevent privilege escalation.
		// A tenant requesting root identity could bypass POSIX access controls on the
		// underlying filesystem exposed by the NamespaceStore.
		if *configObj.UID == 0 || *configObj.GID == 0 {
			return fmt.Errorf("NSFS account config must not use root UID or GID (0), " +
				"root identity is reserved for the system administrator")
		}
	} else if configObj.DistinguishedName != "" {
		// UID and GID were omitted, so this is the only identity check.
		// Reject "root" here. The UID and GID branch above does not run for this input.
		if configObj.DistinguishedName == "root" {
			return fmt.Errorf("NSFS account config must not use distinguished name %q, "+
				"root identity is reserved for the system administrator", configObj.DistinguishedName)
		}
		if !linuxUsernameRegex.MatchString(configObj.DistinguishedName) {
			return fmt.Errorf("DistinguishedName must be a valid username by Linux standards")
		}
	}

	return nil
}

// ValidateAdditionalConfigPath rejects additionalConfig path values that escape
// the NamespaceStore or NSFS root.
// An empty path is accepted and later defaults to the bucket name.
// Relative inner directories and absolute mount points are both accepted.
// ".." segments are rejected. A path that cleans to "/" is rejected.
// path.Clean uses slash semantics, which matches a Linux NamespaceStore path.
func ValidateAdditionalConfigPath(configPath string) error {
	if configPath == "" {
		return nil
	}
	// Reject ".." before cleaning. path.Clean rewrites an absolute path such as
	// "/data/../etc" to "/etc", which would otherwise look like a normal absolute path.
	for _, segment := range strings.Split(configPath, "/") {
		if segment == ".." {
			return fmt.Errorf("additionalConfig path %q must not contain '..' segments", configPath)
		}
	}
	// "/" is the filesystem root. Reject it so an NSFS bucket cannot cover the whole mount.
	// An existing ObjectBucket that already uses "/" fails Update until that path is changed.
	if path.Clean(configPath) == "/" {
		return fmt.Errorf("additionalConfig path %q must not be the filesystem root", configPath)
	}
	return nil
}

// ValidateReplicationPolicy validates and replication params and returns the replication policy object
func ValidateReplicationPolicy(bucketName string, replicationPolicy string, update bool, isCLI bool) error {
	log := util.Logger()
	if replicationPolicy == "" {
		return nil
	}

	var replicationRules nb.ReplicationPolicy
	err := json.Unmarshal([]byte(replicationPolicy), &replicationRules)
	if err != nil {
		return fmt.Errorf("Failed to parse replication json %q: %v", replicationRules, err)
	}
	log.Infof("ValidateReplicationPolicy: newReplication %+v", replicationRules)

	if len(replicationRules.Rules) == 0 {
		if update {
			return nil
		}
		return fmt.Errorf("replication rules array of bucket %q is empty %q", bucketName, replicationRules)
	}

	replicationParams := &nb.BucketReplicationParams{
		Name:              bucketName,
		ReplicationPolicy: replicationRules,
	}

	log.Infof("ValidateReplicationPolicy: validating replication: replicationParams: %+v", replicationParams)

	var sysClient *system.Client
	if isCLI {
		sysClient, err = system.ConnectAuto()
	} else {
		sysClient, err = system.Connect(util.IsTestEnv())
	}
	if err != nil {
		return fmt.Errorf("Provisioner Failed to validate replication of bucket %q with error: %v", bucketName, err)
	}

	err = sysClient.NBClient.ValidateReplicationAPI(*replicationParams)
	if err != nil {
		rpcErr, isRPCErr := err.(*nb.RPCError)
		if isRPCErr {
			if rpcErr.RPCCode == "INVALID_REPLICATION_POLICY" {
				return fmt.Errorf("Bucket replication configuration is invalid")
			}
			if rpcErr.RPCCode == "INVALID_LOG_REPLICATION_INFO" {
				return fmt.Errorf("Bucket log replication info configuration is invalid")
			}
		}
		return fmt.Errorf("Provisioner Failed to validate replication of bucket %q with error: %v", bucketName, err)
	}
	log.Infof("ValidateReplicationPolicy: validated replication successfully")
	return nil
}
