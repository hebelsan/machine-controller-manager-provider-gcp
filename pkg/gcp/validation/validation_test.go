// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package validation_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	api "github.com/gardener/machine-controller-manager-provider-gcp/pkg/api/v1alpha1"
	"github.com/gardener/machine-controller-manager-provider-gcp/pkg/gcp/validation"
)

var _ = Describe("validateGCPMetadata", func() {
	table := []struct {
		description string
		metadata    []*api.GCPMetadata
		expectErr   bool
	}{
		{
			description: "empty metadata is valid",
			metadata:    nil,
			expectErr:   false,
		},
		{
			description: "innocuous key is allowed",
			metadata:    []*api.GCPMetadata{{Key: "my-custom-key", Value: new("value")}},
			expectErr:   false,
		},
		{
			description: "user-data is forbidden",
			metadata:    []*api.GCPMetadata{{Key: "user-data", Value: new("payload")}},
			expectErr:   true,
		},
		{
			description: "startup-script is forbidden",
			metadata:    []*api.GCPMetadata{{Key: "startup-script", Value: new("#!/bin/bash\nid")}},
			expectErr:   true,
		},
		{
			description: "startup-script-url is forbidden",
			metadata:    []*api.GCPMetadata{{Key: "startup-script-url", Value: new("https://evil.example/script.sh")}},
			expectErr:   true,
		},
		{
			description: "ssh-keys is forbidden",
			metadata:    []*api.GCPMetadata{{Key: "ssh-keys", Value: new("user:ssh-rsa AAAA...")}},
			expectErr:   true,
		},
		{
			description: "sshKeys is forbidden",
			metadata:    []*api.GCPMetadata{{Key: "sshKeys", Value: new("user:ssh-rsa AAAA...")}},
			expectErr:   true,
		},
		{
			description: "shutdown-script is forbidden",
			metadata:    []*api.GCPMetadata{{Key: "shutdown-script", Value: new("#!/bin/bash\nid")}},
			expectErr:   true,
		},
		{
			description: "shutdown-script-url is forbidden",
			metadata:    []*api.GCPMetadata{{Key: "shutdown-script-url", Value: new("https://evil.example/script.sh")}},
			expectErr:   true,
		},
		{
			description: "multiple forbidden keys each produce an error",
			metadata: []*api.GCPMetadata{
				{Key: "startup-script", Value: new("payload")},
				{Key: "ssh-keys", Value: new("user:ssh-rsa AAAA...")},
			},
			expectErr: true,
		},
		{
			description: "mix of allowed and forbidden produces error only for forbidden",
			metadata: []*api.GCPMetadata{
				{Key: "my-custom-key", Value: new("value")},
				{Key: "startup-script", Value: new("payload")},
			},
			expectErr: true,
		},
	}

	for _, entry := range table {
		It(entry.description, func() {
			spec := minimalValidSpec()
			spec.Metadata = entry.metadata
			errs := validation.ValidateProviderSpec(spec)
			if entry.expectErr {
				Expect(errs).NotTo(BeEmpty())
			} else {
				Expect(errs).To(BeEmpty())
			}
		})
	}
})

// minimalValidSpec returns the smallest GCPProviderSpec that passes all
// validation checks other than the metadata gate under test.
func minimalValidSpec() *api.GCPProviderSpec {
	return &api.GCPProviderSpec{
		MachineType: "n1-standard-2",
		Region:      "europe-west1",
		Zone:        "europe-west1-d",
		Disks: []*api.GCPDisk{
			{
				Boot:       true,
				Image:      "projects/gardenlinux/global/images/gardenlinux-123",
				Type:       "pd-standard",
				SizeGb:     50,
				AutoDelete: new(true),
			},
		},
		NetworkInterfaces: []*api.GCPNetworkInterface{
			{
				Subnetwork: "projects/my-project/regions/europe-west1/subnetworks/my-subnet",
			},
		},
		Scheduling: api.GCPScheduling{
			OnHostMaintenance: "MIGRATE",
		},
	}
}

var _ = Describe("validateResourcePolicies", func() {
	table := []struct {
		description string
		policies    []string
		expectErr   bool
	}{
		{
			description: "no resource policies is valid",
			policies:    nil,
			expectErr:   false,
		},
		{
			description: "bare policy name is valid",
			policies:    []string{"my-compact-policy"},
			expectErr:   false,
		},
		{
			description: "partial URL in the instance's region is valid",
			policies:    []string{"projects/my-project/regions/europe-west1/resourcePolicies/my-compact-policy"},
			expectErr:   false,
		},
		{
			description: "full URL in the instance's region is valid",
			policies:    []string{"https://www.googleapis.com/compute/v1/projects/my-project/regions/europe-west1/resourcePolicies/my-compact-policy"},
			expectErr:   false,
		},
		{
			description: "URL in another region is invalid",
			policies:    []string{"projects/my-project/regions/us-central1/resourcePolicies/my-compact-policy"},
			expectErr:   true,
		},
		{
			description: "empty entry is invalid",
			policies:    []string{""},
			expectErr:   true,
		},
		{
			description: "invalid name is invalid",
			policies:    []string{"My_Policy"},
			expectErr:   true,
		},
		{
			description: "URL to another resource type is invalid",
			policies:    []string{"projects/my-project/regions/europe-west1/subnetworks/my-subnet"},
			expectErr:   true,
		},
		{
			description: "duplicate entries are invalid",
			policies:    []string{"my-compact-policy", "my-compact-policy"},
			expectErr:   true,
		},
	}

	for _, entry := range table {
		It(entry.description, func() {
			spec := minimalValidSpec()
			spec.ResourcePolicies = entry.policies
			errs := validation.ValidateProviderSpec(spec)
			if entry.expectErr {
				Expect(errs).NotTo(BeEmpty())
			} else {
				Expect(errs).To(BeEmpty())
			}
		})
	}
})
