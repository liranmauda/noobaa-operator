package obc

import (
	nbv1 "github.com/noobaa/noobaa-operator/v5/pkg/apis/noobaa/v1alpha1"
	"github.com/noobaa/noobaa-operator/v5/pkg/nb"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var _ = Describe("OBC referenced BucketClass", func() {
	Context("When a bucketclass exists in the system namespace (provisioner namespace)", func() {
		It("should return the BucketClass with namespace equal to that of the system", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			obc := &nbv1.ObjectBucketClaim{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: obcNS,
				},
				Spec: nbv1.ObjectBucketClaimSpec{
					AdditionalConfig: map[string]string{
						"bucketclass": "bc1",
					},
				},
			}

			bc, ok := getBucketClass(
				obc,
				nil,
				systemNS,
				func(o client.Object) bool {
					return o.GetNamespace() == systemNS
				},
			)

			Expect(ok).To(BeTrue())
			Expect(bc.GetNamespace()).To(Equal(systemNS))
		})
	})

	Context("When a bucketclass exists in both system namespace and OBC namespace", func() {
		It("should return the OBC-namespace BucketClass", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			obc := &nbv1.ObjectBucketClaim{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: obcNS,
				},
				Spec: nbv1.ObjectBucketClaimSpec{
					AdditionalConfig: map[string]string{
						"bucketclass": "bc1",
					},
				},
			}

			bc, ok := getBucketClass(
				obc,
				nil,
				systemNS,
				func(o client.Object) bool {
					return o.GetNamespace() == systemNS || o.GetNamespace() == obcNS
				},
			)

			Expect(ok).To(BeTrue())
			Expect(bc.GetNamespace()).To(Equal(obcNS))
		})
	})

	Context("When a bucketclass exists only in the OBC namespace", func() {
		It("should return that BucketClass", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			obc := &nbv1.ObjectBucketClaim{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: obcNS,
				},
				Spec: nbv1.ObjectBucketClaimSpec{
					AdditionalConfig: map[string]string{
						"bucketclass": "bc1",
					},
				},
			}

			bc, ok := getBucketClass(
				obc,
				nil,
				systemNS,
				func(o client.Object) bool {
					return o.GetNamespace() == obcNS
				},
			)

			Expect(ok).To(BeTrue())
			Expect(bc.GetNamespace()).To(Equal(obcNS))
		})
	})

	Context("When a bucketclass does not exists in system namespace or OBC namespace", func() {
		It("should return the BucketClass's namespace to be the same as that of system namespace with \"ok\" set to false", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			obc := &nbv1.ObjectBucketClaim{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: obcNS,
				},
				Spec: nbv1.ObjectBucketClaimSpec{
					AdditionalConfig: map[string]string{
						"bucketclass": "bc1",
					},
				},
			}

			bc, ok := getBucketClass(
				obc,
				nil,
				systemNS,
				func(o client.Object) bool {
					return false
				},
			)

			Expect(ok).To(BeFalse())
			Expect(bc.GetNamespace()).To(Equal(systemNS))
		})
	})

	Context("When a bucketclass is not specified in the OBC", func() {
		It("should return empty string for namespace and \"exists\" set to false", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			obc := &nbv1.ObjectBucketClaim{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: obcNS,
				},
				Spec: nbv1.ObjectBucketClaimSpec{
					AdditionalConfig: map[string]string{
						"bucketclass": "",
					},
				},
			}

			bc, ok := getBucketClass(
				obc,
				nil,
				systemNS,
				func(o client.Object) bool {
					return false
				},
			)

			Expect(ok).To(BeFalse())
			Expect(bc.GetNamespace()).To(Equal(""))
		})
	})
})

var _ = Describe("getBucketClassByName", func() {
	// helper: returns a checkExists func that accepts objects in any of the listed namespaces.
	nsCheck := func(allowedNS ...string) func(client.Object) bool {
		return func(o client.Object) bool {
			for _, ns := range allowedNS {
				if o.GetNamespace() == ns {
					return true
				}
			}
			return false
		}
	}

	Context("OBC namespace takes priority on a name conflict", func() {
		It("returns the OBC-namespace BucketClass even when the provisioner namespace also has one", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			bc, ok := getBucketClassByName(
				"bc1",
				obcNS,
				systemNS,
				// both namespaces have the BucketClass
				nsCheck(obcNS, systemNS),
			)

			Expect(ok).To(BeTrue())
			Expect(bc.GetNamespace()).To(Equal(obcNS))
		})
	})

	Context("When a bucketclass exists only in the system namespace", func() {
		It("should return the BucketClass with namespace equal to the system namespace", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			bc, ok := getBucketClassByName(
				"bc1",
				obcNS,
				systemNS,
				nsCheck(systemNS),
			)

			Expect(ok).To(BeTrue())
			Expect(bc.GetNamespace()).To(Equal(systemNS))
		})
	})

	Context("When a BucketClass exists only in the OBC namespace", func() {
		It("returns that BucketClass, including a spec filled by the lookup", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			bc, ok := getBucketClassByName(
				"bc1",
				obcNS,
				systemNS,
				func(o client.Object) bool {
					if o.GetNamespace() != obcNS {
						return false
					}
					o.(*nbv1.BucketClass).Spec.PlacementPolicy = &nbv1.PlacementPolicy{}
					return true
				},
			)

			Expect(ok).To(BeTrue())
			Expect(bc.GetNamespace()).To(Equal(obcNS))
			Expect(bc.Spec.PlacementPolicy).NotTo(BeNil())
		})
	})

	Context("When obcNamespace equals provisionerNS (same namespace)", func() {
		It("should find the BucketClass in that namespace", func() {
			sameNS := "noobaa"

			bc, ok := getBucketClassByName(
				"bc1",
				sameNS,
				sameNS,
				nsCheck(sameNS),
			)

			Expect(ok).To(BeTrue())
			Expect(bc.GetNamespace()).To(Equal(sameNS))
		})
	})

	Context("When a bucketclass does not exist in either namespace", func() {
		It("should return the provisioner namespace as sentinel with exists=false", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			bc, ok := getBucketClassByName(
				"bc1",
				obcNS,
				systemNS,
				func(o client.Object) bool { return false },
			)

			Expect(ok).To(BeFalse())
			Expect(bc.GetNamespace()).To(Equal(systemNS))
		})
	})

	Context("When a bucketclass name is empty", func() {
		It("should return empty string for namespace and exists=false", func() {
			obcNS := "obc-ns"
			systemNS := "test"

			bc, ok := getBucketClassByName(
				"",
				obcNS,
				systemNS,
				func(o client.Object) bool { return false },
			)

			Expect(ok).To(BeFalse())
			Expect(bc.GetNamespace()).To(Equal(""))
		})
	})
})

var _ = Describe("checkGrantOwnership", func() {
	It("allows grant when no existing ObjectBuckets reference the same bucket name", func() {
		err := checkGrantOwnership(nil, "my-bucket", "tenant-a")
		Expect(err).NotTo(HaveOccurred())
	})

	It("allows grant when existing OB claimRef is in the same namespace as the OBC", func() {
		ob := buildOB("my-bucket", "tenant-a", "some-obc")
		err := checkGrantOwnership([]nbv1.ObjectBucket{*ob}, "my-bucket", "tenant-a")
		Expect(err).NotTo(HaveOccurred())
	})

	It("denies grant when existing OB claimRef is in a different namespace", func() {
		ob := buildOB("my-bucket", "tenant-a", "original-obc")
		err := checkGrantOwnership([]nbv1.ObjectBucket{*ob}, "my-bucket", "tenant-b")
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("cross-namespace grant not permitted"))
	})

	It("ignores OBs for different bucket names", func() {
		ob := buildOB("other-bucket", "tenant-a", "some-obc")
		err := checkGrantOwnership([]nbv1.ObjectBucket{*ob}, "my-bucket", "tenant-b")
		Expect(err).NotTo(HaveOccurred())
	})

	It("ignores OBs with no claimRef (unbound)", func() {
		ob := &nbv1.ObjectBucket{
			Spec: nbv1.ObjectBucketSpec{
				Connection: &nbv1.ObjectBucketConnection{
					Endpoint: &nbv1.ObjectBucketEndpoint{BucketName: "my-bucket"},
				},
			},
		}
		err := checkGrantOwnership([]nbv1.ObjectBucket{*ob}, "my-bucket", "tenant-b")
		Expect(err).NotTo(HaveOccurred())
	})

	It("ignores ObjectBuckets whose connection is nil", func() {
		ob := &nbv1.ObjectBucket{
			Spec: nbv1.ObjectBucketSpec{
				ClaimRef: &corev1.ObjectReference{Namespace: "tenant-a", Name: "other"},
			},
		}
		err := checkGrantOwnership([]nbv1.ObjectBucket{*ob}, "my-bucket", "tenant-b")
		Expect(err).NotTo(HaveOccurred())
	})

	It("ignores ObjectBuckets whose endpoint is nil", func() {
		ob := &nbv1.ObjectBucket{
			Spec: nbv1.ObjectBucketSpec{
				ClaimRef:   &corev1.ObjectReference{Namespace: "tenant-a", Name: "other"},
				Connection: &nbv1.ObjectBucketConnection{},
			},
		}
		err := checkGrantOwnership([]nbv1.ObjectBucket{*ob}, "my-bucket", "tenant-b")
		Expect(err).NotTo(HaveOccurred())
	})
})

// buildOB constructs an ObjectBucket with the given bucket name, claimRef namespace and name.
func buildOB(bucketName, claimNS, claimName string) *nbv1.ObjectBucket {
	return &nbv1.ObjectBucket{
		Spec: nbv1.ObjectBucketSpec{
			ClaimRef: &corev1.ObjectReference{
				Namespace: claimNS,
				Name:      claimName,
			},
			Connection: &nbv1.ObjectBucketConnection{
				Endpoint: &nbv1.ObjectBucketEndpoint{BucketName: bucketName},
			},
		},
	}
}

var _ = Describe("getExternalDNSDetails", func() {
	noobaaWithExternalDNS := func(s3URLs, vectorsURLs []string) *nbv1.NooBaa {
		return &nbv1.NooBaa{
			Status: nbv1.NooBaaStatus{
				Services: &nbv1.ServicesStatus{
					ServiceS3:      nbv1.ServiceStatus{ExternalDNS: s3URLs},
					ServiceVectors: nbv1.ServiceStatus{ExternalDNS: vectorsURLs},
				},
			},
		}
	}

	It("returns host and port from the first S3 ExternalDNS entry", func() {
		host, port, err := getExternalDNSDetails(
			noobaaWithExternalDNS([]string{"https://s3.route.example.com:443"}, nil),
			externalDNSServiceS3,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(host).To(Equal("s3.route.example.com"))
		Expect(port).To(Equal(443))
	})

	It("returns host and port from the first Vectors ExternalDNS entry", func() {
		host, port, err := getExternalDNSDetails(
			noobaaWithExternalDNS(nil, []string{"https://vectors.apps.example.com:8443"}),
			externalDNSServiceVectors,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(host).To(Equal("vectors.apps.example.com"))
		Expect(port).To(Equal(8443))
	})

	It("uses the first URL when S3 ExternalDNS lists multiple entries", func() {
		host, port, err := getExternalDNSDetails(
			noobaaWithExternalDNS([]string{"https://first.route.test:443", "https://second.route.test:443"}, nil),
			externalDNSServiceS3,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(host).To(Equal("first.route.test"))
		Expect(port).To(Equal(443))
	})

	It("returns an error when the selected service has no ExternalDNS", func() {
		_, _, err := getExternalDNSDetails(
			noobaaWithExternalDNS(nil, []string{"https://vectors-only:443"}),
			externalDNSServiceS3,
		)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("no external"))
		Expect(err.Error()).To(ContainSubstring("s3"))
	})

	It("returns an error for an unknown externalDNSService value", func() {
		_, _, err := getExternalDNSDetails(
			noobaaWithExternalDNS([]string{"https://x:443"}, nil),
			externalDNSService("other"),
		)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("unknown external DNS service"))
	})

	It("returns a parse error when the primary URL is invalid", func() {
		_, _, err := getExternalDNSDetails(
			noobaaWithExternalDNS([]string{"not-a-valid-request-uri"}, nil),
			externalDNSServiceS3,
		)
		Expect(err).To(HaveOccurred())
	})

	It("returns an error when the URL omits a numeric port", func() {
		_, _, err := getExternalDNSDetails(
			noobaaWithExternalDNS([]string{"https://s3.example.com"}, nil),
			externalDNSServiceS3,
		)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("failed to parse external DNS"))
	})

	It("getExternalDNSDetails returns an error when NooBaa Status.Services is nil", func() {
		for _, nb := range []*nbv1.NooBaa{
			{},
			{Status: nbv1.NooBaaStatus{Services: nil}},
		} {
			_, _, err := getExternalDNSDetails(nb, externalDNSServiceS3)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("no services found"))
		}
	})
})

var _ = Describe("GetQuotaConfig", func() {
	It("uses the minimum maxObjects when BucketClass and OBC both specify a limit", func() {
		bcSpec := &nbv1.BucketClassSpec{
			Quota: &nbv1.Quota{
				MaxObjects: "1000",
			},
		}
		obConfig := map[string]string{
			"maxObjects": "2000",
		}
		log := logrus.NewEntry(logrus.New())

		quota, err := GetQuotaConfig("test-bucket", bcSpec, obConfig, log)

		Expect(err).NotTo(HaveOccurred())
		Expect(quota.Quantity).NotTo(BeNil())
		Expect(quota.Quantity.Value).To(Equal(1000))
		Expect(quota.Mode).To(BeEmpty())
	})

	It("sets mode strict when the OBC mode is strict and a limit is set", func() {
		bcSpec := &nbv1.BucketClassSpec{}
		obConfig := map[string]string{
			"maxObjects": "1000",
			"mode":       nb.QuotaModeStrict,
		}
		log := logrus.NewEntry(logrus.New())

		quota, err := GetQuotaConfig("test-bucket", bcSpec, obConfig, log)

		Expect(err).NotTo(HaveOccurred())
		Expect(quota.Mode).To(Equal(nb.QuotaModeStrict))
		Expect(quota.Quantity.Value).To(Equal(1000))
	})

	It("sets mode strict when the BucketClass mode is strict", func() {
		bcSpec := &nbv1.BucketClassSpec{
			Quota: &nbv1.Quota{
				MaxSize: "1Gi",
				Mode:    nb.QuotaModeStrict,
			},
		}
		log := logrus.NewEntry(logrus.New())

		quota, err := GetQuotaConfig("test-bucket", bcSpec, nil, log)

		Expect(err).NotTo(HaveOccurred())
		Expect(quota.Mode).To(Equal(nb.QuotaModeStrict))
		Expect(quota.Size).NotTo(BeNil())
	})

	It("keeps BucketClass strict mode when the OBC does not set a mode", func() {
		bcSpec := &nbv1.BucketClassSpec{
			Quota: &nbv1.Quota{
				MaxObjects: "10",
				Mode:       nb.QuotaModeStrict,
			},
		}
		log := logrus.NewEntry(logrus.New())

		quota, err := GetQuotaConfig("test-bucket", bcSpec, map[string]string{}, log)

		Expect(err).NotTo(HaveOccurred())
		Expect(quota.Mode).To(Equal(nb.QuotaModeStrict))
	})

	It("clears BucketClass strict mode when the OBC mode is async", func() {
		bcSpec := &nbv1.BucketClassSpec{
			Quota: &nbv1.Quota{
				MaxObjects: "10",
				Mode:       nb.QuotaModeStrict,
			},
		}
		obConfig := map[string]string{
			"mode": nb.QuotaModeAsync,
		}
		log := logrus.NewEntry(logrus.New())

		quota, err := GetQuotaConfig("test-bucket", bcSpec, obConfig, log)

		Expect(err).NotTo(HaveOccurred())
		Expect(quota.Mode).To(Equal(nb.QuotaModeAsync))
	})

	It("returns an error when strict quota is set without a positive limit", func() {
		bcSpec := &nbv1.BucketClassSpec{}
		obConfig := map[string]string{
			"mode": nb.QuotaModeStrict,
		}
		log := logrus.NewEntry(logrus.New())

		quota, err := GetQuotaConfig("test-bucket", bcSpec, obConfig, log)

		Expect(quota).To(BeNil())
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("strict quota requires maxSize and/or maxObjects"))
	})
})

var _ = Describe("bucketClassHasStrictQuotaLimit", func() {
	It("is false when the class has no strict quota limit", func() {
		Expect(bucketClassHasStrictQuotaLimit(nil)).To(BeFalse())
		Expect(bucketClassHasStrictQuotaLimit(&nbv1.BucketClass{})).To(BeFalse())
		Expect(bucketClassHasStrictQuotaLimit(&nbv1.BucketClass{
			Spec: nbv1.BucketClassSpec{Quota: &nbv1.Quota{MaxObjects: "5"}},
		})).To(BeFalse())
	})

	It("is true when the class is strict and has a size or object limit", func() {
		Expect(bucketClassHasStrictQuotaLimit(&nbv1.BucketClass{
			Spec: nbv1.BucketClassSpec{Quota: &nbv1.Quota{Mode: nb.QuotaModeStrict, MaxObjects: "5"}},
		})).To(BeTrue())
	})
})
