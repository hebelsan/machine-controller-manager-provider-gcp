// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package gcp

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("resourcePolicyURLs", func() {
	It("should return nil for no policies", func() {
		Expect(resourcePolicyURLs("my-project", "europe-west1", nil)).To(BeNil())
	})

	It("should expand bare names and pass URLs through", func() {
		Expect(resourcePolicyURLs("my-project", "europe-west1", []string{
			"my-compact-policy",
			"projects/other-project/regions/europe-west1/resourcePolicies/other-policy",
			"https://www.googleapis.com/compute/v1/projects/my-project/regions/europe-west1/resourcePolicies/full-policy",
		})).To(Equal([]string{
			"projects/my-project/regions/europe-west1/resourcePolicies/my-compact-policy",
			"projects/other-project/regions/europe-west1/resourcePolicies/other-policy",
			"https://www.googleapis.com/compute/v1/projects/my-project/regions/europe-west1/resourcePolicies/full-policy",
		}))
	})
})
