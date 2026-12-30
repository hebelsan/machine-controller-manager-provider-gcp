// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package validation

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"

	api "github.com/gardener/machine-controller-manager-provider-gcp/pkg/api/v1alpha1"
)

// ValidateProviderSpec validates gcp provider spec
func ValidateProviderSpec(spec *api.GCPProviderSpec) []error {
	fldPath := field.NewPath("spec")
	var allErrs []error

	allErrs = append(allErrs, validateGCPDisks(spec.Disks, fldPath.Child("disks"))...)

	if spec.MachineType == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("machineType"), "machineType is required"))
	}
	if spec.Region == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("region"), "region is required"))
	}
	if spec.Zone == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("zone"), "zone is required"))
	}

	allErrs = append(allErrs, validateGCPNetworkInterfaces(spec.NetworkInterfaces, fldPath.Child("networkInterfaces"))...)
	allErrs = append(allErrs, validateGCPMetadata(spec.Metadata, fldPath.Child("metadata"))...)
	allErrs = append(allErrs, validateGCPGpu(spec.Gpu, fldPath.Child("gpu"))...)
	allErrs = append(allErrs, validateGCPScheduling(spec.Scheduling, spec.Gpu, fldPath.Child("scheduling"))...)
	allErrs = append(allErrs, validateResourcePolicies(spec.ResourcePolicies, spec.Region, fldPath.Child("resourcePolicies"))...)

	return allErrs
}

// ValidateZone validates the zone in the providerSpec
func ValidateZone(zone string) error {
	if zone == "" {
		return fmt.Errorf("zone cannot be empty")
	}
	return nil
}

// ValidateSecret validates the machine class secret
func ValidateSecret(secret *corev1.Secret) []error {
	var allErrs []error

	if secret == nil {
		allErrs = append(allErrs, fmt.Errorf("secret object that has been passed by the MCM is nil"))
	} else {
		_, serviceAccountJSONExists := secret.Data[api.GCPServiceAccountJSON]
		_, serviceAccountJSONAlternativeExists := secret.Data[api.GCPAlternativeServiceAccountJSON]
		_, credentialsConfigExists := secret.Data[api.GCPCredentialsConfig]
		_, userDataExists := secret.Data["userData"]

		if !serviceAccountJSONExists && !serviceAccountJSONAlternativeExists && !credentialsConfigExists {
			allErrs = append(allErrs, fmt.Errorf("secret %s, %s or %s is required field", api.GCPServiceAccountJSON, api.GCPAlternativeServiceAccountJSON, api.GCPCredentialsConfig))
		}
		if !userDataExists {
			allErrs = append(allErrs, fmt.Errorf("secret userData is required field"))
		}
	}

	return allErrs
}

func validateGCPDisks(disks []*api.GCPDisk, fldPath *field.Path) []error {
	var allErrs []error

	if len(disks) == 0 {
		allErrs = append(allErrs, field.Required(fldPath, "at least one disk is required"))
	}

	for i, disk := range disks {
		idxPath := fldPath.Index(i)
		if disk.Type == api.GCPDiskTypeScratch && (disk.Interface != api.GCPDiskInterfaceNVME && disk.Interface != api.GCPDiskInterfaceSCSI) {
			allErrs = append(allErrs, field.NotSupported(idxPath.Child("interface"), disk.Interface, []string{api.GCPDiskInterfaceNVME, api.GCPDiskInterfaceSCSI}))
		}
		if disk.Boot && disk.Image == "" {
			allErrs = append(allErrs, field.Required(idxPath.Child("image"), "image is required for boot disk"))
		}
		if disk.Encryption != nil {
			kmsKeyName := strings.TrimSpace(disk.Encryption.KmsKeyName)
			kmsKeyServiceAccount := strings.TrimSpace(disk.Encryption.KmsKeyServiceAccount)
			if kmsKeyName == "" {
				allErrs = append(allErrs, field.Required(idxPath.Child("kmsKeyName"), "kmsKeyName is required to be specified"))
			}
			// to deal with situation where  just spaces have been specified for `kmsKeyServiceAccount`
			if disk.Encryption.KmsKeyServiceAccount != "" && kmsKeyServiceAccount == "" {
				allErrs = append(allErrs, field.Required(idxPath.Child("kmsKeyServiceAccount"), "kmsKeyServiceAccount should either be explicitly specified without spaces or left un-specified to default to the Compute Service Agent"))
			}
		}
	}

	return allErrs
}

func validateGCPNetworkInterfaces(interfaces []*api.GCPNetworkInterface, fldPath *field.Path) []error {
	var allErrs []error

	if len(interfaces) == 0 {
		allErrs = append(allErrs, field.Required(fldPath.Child("networkInterfaces"), "at least one network interface is required"))
	}

	for i, nic := range interfaces {
		idxPath := fldPath.Index(i)

		// Validate network and subnetwork
		if nic.Network == "" && nic.Subnetwork == "" {
			allErrs = append(allErrs, field.Required(idxPath, "either network or subnetwork or both is required"))
		}

		switch nic.StackType {
		case "", "IPV4_IPV6", "IPV4_ONLY":
		default:
			allErrs = append(allErrs, field.Invalid(idxPath.Child("stackType"), nic.StackType, "must be either IPV4_IPV6 or IPV4_ONLY"))
		}

		switch nic.Ipv6AccessType {
		case "", "EXTERNAL", "INTERNAL":
		default:
			allErrs = append(allErrs, field.Invalid(idxPath.Child("ipv6AccessType"), nic.Ipv6AccessType, "must be either EXTERNAL or INTERNAL"))
		}

		// Validate IP CIDR RANGE
		if nic.IpCidrRange != "" {
			if err := validateIpCidrRange(nic.IpCidrRange); err != nil {
				allErrs = append(allErrs, field.Invalid(idxPath.Child("ipCidrRange"), nic.IpCidrRange, err.Error()))
			}
		}
	}

	return allErrs
}

// Function to validate CIDR range (e.g., "/xx" where xx is between 0 and 32)
func validateIpCidrRange(cidrRange string) error {
	// Check if the string starts with "/"
	if !strings.HasPrefix(cidrRange, "/") {
		return fmt.Errorf("CIDR range must start with '/'")
	}

	// Extract the mask size
	maskStr := cidrRange[1:]
	maskSize, err := strconv.Atoi(maskStr)
	if err != nil {
		return fmt.Errorf("invalid CIDR mask size: %s", maskStr)
	}

	// Validate mask size (0 to 32 for IPv4)
	if maskSize < 0 || maskSize > 32 {
		return fmt.Errorf("CIDR mask size must be between 0 and 32")
	}

	return nil
}

// forbiddenMetadataKeys lists GCE metadata keys that grant privileged execution or login access.
// startup-script/startup-script-url run as root on every boot; ssh-keys/sshKeys grants persistent SSH login;
// user-data is reserved for use by MCM to pass data to components running on the nodes;
// shutdown-script/shutdown-script-url run as root on every shutdown and reboot.
// All must be blocked to prevent pool-wide node compromise.
var forbiddenMetadataKeys = map[string]struct{}{
	"user-data":           {},
	"startup-script":      {},
	"startup-script-url":  {},
	"ssh-keys":            {},
	"sshKeys":             {},
	"shutdown-script":     {},
	"shutdown-script-url": {},
}

func validateGCPMetadata(metadata []*api.GCPMetadata, fldPath *field.Path) []error {
	var allErrs []error

	for i, item := range metadata {
		idxPath := fldPath.Index(i)
		if _, forbidden := forbiddenMetadataKeys[item.Key]; forbidden {
			allErrs = append(allErrs, field.Forbidden(idxPath.Child("key"), fmt.Sprintf("%q is forbidden in metadata", item.Key)))
		}
	}

	return allErrs
}

func validateGCPScheduling(scheduling api.GCPScheduling, gpu *api.GCPGpu, fldPath *field.Path) []error {
	var allErrs []error

	if scheduling.OnHostMaintenance != "MIGRATE" && scheduling.OnHostMaintenance != "TERMINATE" {
		allErrs = append(allErrs, field.NotSupported(fldPath.Child("onHostMaintenance"), scheduling.OnHostMaintenance, []string{"MIGRATE", "TERMINATE"}))
	}

	if gpu != nil && scheduling.OnHostMaintenance != "TERMINATE" {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("onHostMaintenance"), "liveMigration is not allowed for VMs with gpu attached, use \"TERMINATE\" instead"))
	}

	return allErrs
}

func validateGCPGpu(gpu *api.GCPGpu, fldPath *field.Path) []error {
	var allErrs []error

	if gpu != nil {
		if gpu.AcceleratorType == "" {
			allErrs = append(allErrs, field.Required(fldPath.Child("acceleratorType"), "accelerator type needs to be provided"))
		}

		if gpu.Count == 0 {
			allErrs = append(allErrs, field.Forbidden(fldPath.Child("count"), "gpu count must be > 0"))
		}
	}

	return allErrs
}

var (
	// resourcePolicyNameRegex matches a GCE resource name (RFC 1035).
	resourcePolicyNameRegex = regexp.MustCompile(`^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`)
	// resourcePolicyURLRegex matches a full or partial resource policy URL and captures its region.
	resourcePolicyURLRegex = regexp.MustCompile(`^(https://www\.googleapis\.com/compute/v1/)?projects/[^/]+/regions/([^/]+)/resourcePolicies/[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`)
)

func validateResourcePolicies(policies []string, region string, fldPath *field.Path) []error {
	var allErrs []error

	seen := make(map[string]struct{}, len(policies))
	for i, policy := range policies {
		idxPath := fldPath.Index(i)

		if _, ok := seen[policy]; ok {
			allErrs = append(allErrs, field.Duplicate(idxPath, policy))
			continue
		}
		seen[policy] = struct{}{}

		if resourcePolicyNameRegex.MatchString(policy) {
			continue
		}

		matches := resourcePolicyURLRegex.FindStringSubmatch(policy)
		if matches == nil {
			allErrs = append(allErrs, field.Invalid(idxPath, policy, "must be a resource policy name or a URL of the form [https://www.googleapis.com/compute/v1/]projects/<project>/regions/<region>/resourcePolicies/<name>"))
			continue
		}
		if matches[2] != region {
			allErrs = append(allErrs, field.Invalid(idxPath, policy, fmt.Sprintf("resource policy must be in the instance's region %q", region)))
		}
	}

	return allErrs
}
